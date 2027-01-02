import {Page} from 'puppeteer';
import {newTest, MonitaTest} from './setup';
import {clearField, count, innerText, waitForExists, waitToDisappear} from './utils';
import {afterAll, beforeAll, describe, expect, it} from 'vitest';
import * as auth from './authentication';
import * as selector from './selector';

let page: Page;
let monita: MonitaTest;

beforeAll(async () => {
    monita = await newTest();
    page = monita.page;
});

afterAll(async () => await monita.close());

const $dialog = selector.form('#app-dialog');
const $tokenDialog = selector.form('#token-dialog');

const createdChannelTokens = new Map<string, string>();

const card = (id: number) => `.channel-card[data-channel-id="${id}"]`;

const clickWhenReady = async (target: string): Promise<void> => {
    await page.waitForSelector(target, {visible: true});

    await page.$eval(target, (element) => {
        element.scrollIntoView({
            block: 'nearest',
            inline: 'nearest',
        });
    });

    await page.waitForFunction(
        async (selector) => {
            const candidate = document.querySelector<HTMLElement>(selector);

            if (!candidate || !candidate.isConnected) return false;

            if (candidate.matches(':disabled') || candidate.closest('[aria-disabled="true"]')) {
                return false;
            }

            const first = candidate.getBoundingClientRect();

            if (first.width <= 0 || first.height <= 0) return false;

            await new Promise<void>((resolve) => requestAnimationFrame(() => resolve()));

            if (!candidate.isConnected) return false;

            const second = candidate.getBoundingClientRect();

            if (
                Math.abs(first.x - second.x) > 0.5 ||
                Math.abs(first.y - second.y) > 0.5 ||
                Math.abs(first.width - second.width) > 0.5 ||
                Math.abs(first.height - second.height) > 0.5
            ) {
                return false;
            }

            const x = second.left + second.width / 2;
            const y = second.top + second.height / 2;

            if (x < 0 || y < 0 || x >= window.innerWidth || y >= window.innerHeight) {
                return false;
            }

            const hit = document.elementFromPoint(x, y);

            return hit !== null && (hit === candidate || candidate.contains(hit));
        },
        {timeout: 30000},
        target
    );

    // Use a real browser mouse interaction, not a synthetic DOM click.
    await page.click(target);
};

const waitForChannel =
    (id: number, name: string, description: string): (() => Promise<void>) =>
    async () => {
        await waitForExists(page, `${card(id)} .channel-name`, name);
        expect(await innerText(page, `${card(id)} .channel-description`)).toBe(description);
    };

const updateChannel =
    (id: number, data: {name?: string; description?: string}): (() => Promise<void>) =>
    async () => {
        await clickWhenReady(`${card(id)} .channel-actions`);
        await page.waitForSelector('[role="menu"] .edit', {visible: true});
        await clickWhenReady('[role="menu"] .edit');
        await waitToDisappear(page, '[role="menu"]');
        await page.waitForSelector($dialog.selector(), {visible: true});

        if (data.name) {
            const nameSelector = $dialog.input('.name');
            await clearField(page, nameSelector);
            await page.type(nameSelector, data.name);
        }
        if (data.description) {
            const descSelector = $dialog.textarea('.description');
            await clearField(page, descSelector);
            await page.type(descSelector, data.description);
        }

        await clickWhenReady($dialog.button('.update'));
        await waitToDisappear(page, $dialog.selector());
    };

const createChannel =
    (name: string, description: string): (() => Promise<void>) =>
    async () => {
        await clickWhenReady('#create-app');
        await page.waitForSelector($dialog.selector());
        await page.type($dialog.input('.name'), name);
        await page.type($dialog.textarea('.description'), description);
        await clickWhenReady($dialog.button('.create'));
        await waitToDisappear(page, $dialog.selector());

        await page.waitForSelector($tokenDialog.p('.token'));
        const token = await innerText(page, $tokenDialog.p('.token'));
        expect(token.startsWith('gtfya.')).toBeTruthy();
        createdChannelTokens.set(name, token);
        await clickWhenReady($tokenDialog.button('.finish'));
        await waitToDisappear(page, $tokenDialog.selector());
    };

describe('Channels', () => {
    it('does login', async () => await auth.login(page));

    it('navigates to Channels', async () => {
        await clickWhenReady('#navigate-apps');
        await waitForExists(page, selector.heading(), 'Channels');
    });

    it('has changed url', async () => {
        expect(page.url()).toContain('/channels');
    });

    it('does not have any Channels', async () => {
        expect(await count(page, '.channel-card')).toBe(0);
    });

    it('shows Channel image controls when creating a Channel', async () => {
        await clickWhenReady('#create-app');
        await page.waitForSelector($dialog.selector(), {visible: true});

        expect(await page.$('.channel-image-upload')).not.toBeNull();
        expect(await page.$('.channel-image-remove')).not.toBeNull();

        await page.keyboard.press('Escape');
        await waitToDisappear(page, $dialog.selector());
    });

    describe('create Channels', () => {
        it('server', createChannel('server', '#1'));
        it('desktop', createChannel('desktop', '#2'));
        it('raspberry', createChannel('raspberry', '#3'));
    });

    describe('has created Channels', () => {
        it('has three Channels', async () => {
            await page.waitForSelector(card(3));
            expect(await count(page, '.channel-card')).toBe(3);
        });
        it('has server Channel', waitForChannel(1, 'server', '#1'));
        it('has desktop Channel', waitForChannel(2, 'desktop', '#2'));
        it('has raspberry Channel', waitForChannel(3, 'raspberry', '#3'));
    });

    it('shows Channel image controls in the editor', async () => {
        await clickWhenReady(`${card(1)} .channel-actions`);
        await page.waitForSelector('[role="menu"] .edit', {visible: true});
        await clickWhenReady('[role="menu"] .edit');
        await waitToDisappear(page, '[role="menu"]');
        await page.waitForSelector($dialog.selector(), {visible: true});

        expect(await page.$('.channel-image-upload')).not.toBeNull();
        expect(await page.$('.channel-image-remove')).not.toBeNull();

        await page.keyboard.press('Escape');
        await waitToDisappear(page, $dialog.selector());
    });

    it('reopens and hides the existing Channel token', async () => {
        await clickWhenReady(`${card(1)} .channel-actions`);
        await page.waitForSelector('[role="menu"] .edit', {visible: true});
        await clickWhenReady('[role="menu"] .edit');
        await waitToDisappear(page, '[role="menu"]');

        const input = '.channel-token-value input';
        const toggle = '.channel-token-toggle';

        await page.waitForSelector(input, {visible: true});

        expect(await page.$eval(input, (element) => (element as HTMLInputElement).type)).toBe(
            'password'
        );

        await clickWhenReady(toggle);

        await page.waitForFunction(
            (selector) => document.querySelector<HTMLInputElement>(selector)?.type === 'text',
            {},
            input
        );

        const originalToken = createdChannelTokens.get('server');

        expect(
            (await page.$eval(input, (element) => (element as HTMLInputElement).value)) ===
                originalToken
        ).toBeTruthy();

        await clickWhenReady(toggle);

        await page.waitForFunction(
            (selector) => document.querySelector<HTMLInputElement>(selector)?.type === 'password',
            {},
            input
        );

        expect(await page.$eval(input, (element) => (element as HTMLInputElement).type)).toBe(
            'password'
        );

        await page.keyboard.press('Escape');
        await waitToDisappear(page, $dialog.selector());

        await clickWhenReady(`${card(1)} .channel-actions`);
        await page.waitForSelector('[role="menu"] .edit', {visible: true});
        await clickWhenReady('[role="menu"] .edit');
        await waitToDisappear(page, '[role="menu"]');

        await page.waitForSelector(input, {visible: true});

        expect(await page.$eval(input, (element) => (element as HTMLInputElement).type)).toBe(
            'password'
        );

        await clickWhenReady(toggle);

        await page.waitForFunction(
            (selector) => document.querySelector<HTMLInputElement>(selector)?.type === 'text',
            {},
            input
        );

        expect(
            (await page.$eval(input, (element) => (element as HTMLInputElement).value)) ===
                originalToken
        ).toBeTruthy();

        await page.keyboard.press('Escape');
        await waitToDisappear(page, $dialog.selector());
    });

    it('updates Channels', async () => {
        await updateChannel(1, {name: 'server_linux'})();
        await updateChannel(2, {description: 'kitchen_computer'})();
        await updateChannel(3, {name: 'raspberry_pi', description: 'home_pi'})();
    });

    it('has updated Channels', async () => {
        await waitForChannel(1, 'server_linux', '#1')();
        await waitForChannel(2, 'desktop', 'kitchen_computer')();
        await waitForChannel(3, 'raspberry_pi', 'home_pi')();
    });

    it('regenerates Channel token', async () => {
        await clickWhenReady(`${card(1)} .channel-actions`);
        await page.waitForSelector('[role="menu"] .regenerate-token', {visible: true});
        await clickWhenReady('[role="menu"] .regenerate-token');
        await waitToDisappear(page, '[role="menu"]');
        await page.waitForSelector(selector.$confirmDialog.selector());
        const elevationPassword = '.confirm-dialog .elevation-password input';
        if (await page.$(elevationPassword)) {
            await page.type(elevationPassword, 'admin');
            await clickWhenReady('.confirm-dialog .elevation-submit');
        }
        await page.waitForSelector(selector.$confirmDialog.button('.confirm'));
        await clickWhenReady(selector.$confirmDialog.button('.confirm'));
        await waitToDisappear(page, selector.$confirmDialog.selector());

        await page.waitForSelector($tokenDialog.p('.token'));
        const token = await innerText(page, $tokenDialog.p('.token'));
        expect(token.startsWith('gtfya.')).toBeTruthy();
        await clickWhenReady($tokenDialog.button('.finish'));
        await waitToDisappear(page, $tokenDialog.selector());
    });

    it('deletes Channel', async () => {
        await clickWhenReady(`${card(2)} .channel-actions`);
        await page.waitForSelector('[role="menu"] .delete', {visible: true});
        await clickWhenReady('[role="menu"] .delete');
        await waitToDisappear(page, '[role="menu"]');
        await page.waitForSelector(selector.$confirmDialog.selector());
        await clickWhenReady(selector.$confirmDialog.button('.confirm'));
    });

    it('has deleted Channel', async () => {
        await waitToDisappear(page, card(2));
        expect(await count(page, '.channel-card')).toBe(2);
    });

    it('does logout', async () => {
        await clickWhenReady('#user-menu-button');
        await clickWhenReady('#logout');
        await waitForExists(page, selector.heading(), 'Sign in');
        expect(page.url()).toContain('/login');
    });
});
