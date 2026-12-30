/*
 * Lets Monita open without a connection.
 *
 * Only the app itself is kept: the start page and the files in static/, which
 * are the same for everybody, signed in or not. Messages, pictures, attachments
 * and every other answer of the server always come from the network and are
 * never stored here.
 */
const PREFIX = 'monita-shell-';
const CACHE = PREFIX + 'v9';
const HOME = new URL('./', self.registration.scope).href;
const STATIC = new URL('static/', HOME).href;

const isHome = (url) => {
    const page = url.origin + url.pathname;
    return page === HOME || page === HOME + 'index.html';
};
const isStatic = (url) => (url.origin + url.pathname).startsWith(STATIC);
/** Names like index-DSC0LHZy.js change with their content, so they never get old. */
const isVersioned = (url) => /-[\w-]{8}\.(js|css|woff2)$/.test(url.pathname);

/** A sign-in page of a proxy in front of Monita must not become the start page. */
const isMonita = (html) => html.includes('id="root"') && html.includes('window.config');
const filesOf = (text, base) =>
    [...text.matchAll(/(?:\.\/)?(?:static\/)?[\w./-]+-[\w-]{8}\.(?:js|css|woff2)/g)]
        .map(([file]) => new URL(file, base))
        .filter(isStatic);

const isGood = (response) => response.status === 200 && !response.redirected;

/** Keeps the start page and what it needs, and drops files of earlier versions. */
const keepApp = async (response) => {
    if (!isGood(response)) return;
    const html = await response.clone().text();
    if (!isMonita(html)) return;
    const cache = await caches.open(CACHE);
    const before = await cache.match(HOME);
    if (before && (await before.text()) === html) return;

    const needed = new Set(filesOf(html, HOME).map((url) => url.href));
    // Files found in a stylesheet join the list while it is read.
    for (const href of needed) {
        const known = await cache.match(href);
        const file = known || (await fetch(href));
        if (!isGood(file)) return;
        if (!known) await cache.put(href, file.clone());
        if (href.endsWith('.css')) {
            for (const url of filesOf(await file.text(), href)) needed.add(url.href);
        }
    }
    for (const request of await cache.keys()) {
        const url = new URL(request.url);
        if (isVersioned(url) && !needed.has(url.href)) await cache.delete(request);
    }
    // Last, so a start page is only kept together with its files.
    await cache.put(HOME, response);
};

self.addEventListener('install', (event) => {
    event.waitUntil(
        fetch(HOME, {cache: 'no-store'})
            .then(keepApp)
            .then(() => self.skipWaiting())
    );
});

self.addEventListener('activate', (event) => {
    event.waitUntil(
        caches
            .keys()
            .then((keys) =>
                Promise.all(
                    keys
                        .filter((key) => key.startsWith(PREFIX) && key !== CACHE)
                        .map((key) => caches.delete(key))
                )
            )
            .then(() => self.clients.claim())
    );
});

const openHome = async (event) => {
    try {
        const response = await fetch(event.request);
        if (isGood(response)) {
            const copy = response.clone();
            event.waitUntil(keepApp(copy).catch(() => undefined));
        }
        return response;
    } catch (error) {
        const kept = await (await caches.open(CACHE)).match(HOME);
        if (kept) return kept;
        throw error;
    }
};

const openStatic = async (event, url) => {
    const cache = await caches.open(CACHE);
    const kept = await cache.match(event.request);
    if (kept && isVersioned(url)) return kept;
    try {
        const response = await fetch(event.request);
        if (isGood(response)) {
            const copy = response.clone();
            event.waitUntil(cache.put(event.request, copy).catch(() => undefined));
        }
        return response;
    } catch (error) {
        if (kept) return kept;
        throw error;
    }
};

self.addEventListener('fetch', (event) => {
    const {request} = event;
    if (request.method !== 'GET' || request.headers.has('range')) return;
    const url = new URL(request.url);
    // Anything not handled here goes to the network as if this file did not exist.
    if (request.mode === 'navigate') {
        if (isHome(url)) event.respondWith(openHome(event));
    } else if (isStatic(url)) {
        event.respondWith(openStatic(event, url));
    }
});
