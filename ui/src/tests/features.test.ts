import {Page} from 'puppeteer';
import {newTest, MonitaTest} from './setup';
import {afterAll, beforeAll, describe, expect, it} from 'vitest';
import * as auth from './authentication';

let page: Page;
let monita: MonitaTest;
beforeAll(async () => {
    monita = await newTest();
    page = monita.page;
});

afterAll(async () => await monita.close());

const texts = (selector: string) =>
    page.$$eval(selector, (elements) =>
        elements.map((element) => (element as HTMLElement).innerText.trim())
    );

// A cleaner layout may move these. It must not lose them.
describe('Every feature stays reachable', () => {
    it('offers the appearance choices before signing in', async () => {
        await page.waitForSelector('[aria-label="Appearance"]');
        expect(await texts('[aria-label="Appearance"] button')).toEqual([
            'Light',
            'Dark',
            'System',
        ]);
    });
    it('does login', async () => await auth.login(page));
    it('links every page from the navigation', async () => {
        const links = await page.$$eval('#message-navigation a', (elements) =>
            elements.map((element) => element.getAttribute('href'))
        );
        for (const path of [
            '/',
            '/messages',
            '/automation',
            '/connections',
            '/channels',
            '/users',
            '/groups',
            '/integrations',
            '/clients',
            '/plugins',
            '/system',
            '/audit',
            '/settings',
        ]) {
            expect(links).toContain('#' + path);
        }
    });
    it('shows the server status and totals', async () => {
        await page.waitForSelector('#server-overview');
        expect(await texts('#server-overview dt')).toEqual([
            'Status',
            'Version',
            'Signed in as',
            'Sign-in',
            'Channels',
            'People',
            'Groups',
            'Signed-in apps',
            'Plugins',
            'Audit log',
        ]);
    });
    it('shows the role, version and appearance in the account menu', async () => {
        await page.click('#user-menu-button');
        await page.waitForSelector('#user-menu [aria-label="Appearance"]', {visible: true});
        const menu = (await texts('#user-menu'))[0];
        expect(menu).toContain('Administrator');
        expect(menu).toContain('Monita');
        expect(menu).toContain('Settings');
        expect(menu).toContain('Sign out');
    });
});
