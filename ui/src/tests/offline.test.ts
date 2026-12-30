import fs from 'fs';
import os from 'os';
import path from 'path';
import {Page} from 'puppeteer';
import {newTest, MonitaTest} from './setup';
import {afterAll, beforeAll, describe, expect, it} from 'vitest';
import * as auth from './authentication';
import {waitForExists} from './utils';

let page: Page;
let monita: MonitaTest;
let directory: string;
beforeAll(async () => {
    // Kept on disk, so the session survives a restart of the server.
    directory = fs.mkdtempSync(path.join(os.tmpdir(), 'monita-offline-'));
    monita = await newTest('', {
        env: {MONITA_DATABASE_CONNECTION: path.join(directory, 'monita.db')},
    });
    page = monita.page;
});

afterAll(async () => {
    await monita.close();
    fs.rmSync(directory, {recursive: true, force: true});
});

const kept = () =>
    page.evaluate(async () => {
        const urls: string[] = [];
        for (const name of await caches.keys()) {
            const cache = await caches.open(name);
            urls.push(...(await cache.keys()).map((request) => new URL(request.url).pathname));
        }
        return urls;
    });

describe('Opening Monita without a connection', () => {
    it('does login', async () => await auth.login(page));
    it('keeps the app when it is opened', async () => {
        await page.evaluate(async () => {
            const registration = await navigator.serviceWorker.ready;
            return registration.active?.scriptURL;
        });
        const files = await kept();
        expect(files).toContain('/');
        expect(files.some((file) => /^\/static\/index-.*\.js$/.test(file))).toBe(true);
        expect(files.some((file) => /^\/static\/index-.*\.css$/.test(file))).toBe(true);
        expect(files.some((file) => file.endsWith('.woff2'))).toBe(true);
    });
    it('never keeps anything private', async () => {
        await page.reload();
        await page.waitForSelector('#message-navigation');
        expect(await page.evaluate(() => Boolean(navigator.serviceWorker.controller))).toBe(true);
        await page.evaluate(async () => {
            // Pictures are what the browser asks for in the same way as the files of the app.
            const picture = new Image();
            await new Promise((done) => {
                picture.onload = picture.onerror = done;
                picture.src = './image/private.png';
            });
            await Promise.all([fetch('./message'), fetch('./current/user')]);
        });
        const files = await kept();
        expect(files.filter((file) => file !== '/' && !file.startsWith('/static/'))).toEqual([]);
    });
    it('opens and says that the server is away', async () => {
        await page.evaluate(() => (window.location.hash = '#/channels'));
        await waitForExists(page, 'h1', 'Channels');
        await monita.stopServer();
        await page.reload();
        await waitForExists(page, '#server-away h1', 'Monita can’t reach your server');
        expect(await page.$('input')).toBeNull();
    });
    it('goes on where you were, still signed in', async () => {
        await monita.startServer();
        await page.click('#server-away button');
        await waitForExists(page, 'h1', 'Channels');
        await page.waitForSelector('#message-navigation');
    });
});
