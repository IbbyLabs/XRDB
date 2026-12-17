import { test, expect } from '@playwright/test';

// Loading a v4 page must not request anything from this origin that answers 404
// or a server error. The admin gate's 401 probe is how /admin learns it is
// locked, so 401 is allowed. Render endpoints need provider keys this server
// lacks and have their own tests.

const PAGES = ['/', '/configurator', '/configurator?s=profile', '/help', '/privacy', '/integrations', '/admin'];
const RENDER = /^\/(poster|backdrop|thumbnail|logo)\//;
const broken = (status: number) => status === 404 || status >= 500;

for (const path of PAGES) {
  test(`loading ${path} requests nothing that 404s`, async ({ page, baseURL }) => {
    const origin = new URL(baseURL ?? 'http://127.0.0.1:3002').origin;
    const failed: string[] = [];
    page.on('response', res => {
      const u = new URL(res.url());
      if (u.origin === origin && !RENDER.test(u.pathname) && broken(res.status())) failed.push(`${res.status()} ${u.pathname}`);
    });
    const res = await page.goto(path);
    expect(res?.status()).toBeLessThan(400);
    await page.waitForLoadState('networkidle');

    // Headless Chromium skips the tab icon, so fetch what a browser would.
    const icons = await page.evaluate(() => [...document.querySelectorAll<HTMLLinkElement>('link[rel~="icon"], link[rel="apple-touch-icon"]')].map(l => l.href));
    expect(icons.length, 'the page declares a tab icon').toBeGreaterThan(0);
    for (const href of [...icons, `${origin}/favicon.ico`]) {
      const r = await page.request.get(href);
      if (broken(r.status())) failed.push(`${r.status()} ${new URL(href).pathname}`);
    }
    expect(failed).toEqual([]);
  });
}
