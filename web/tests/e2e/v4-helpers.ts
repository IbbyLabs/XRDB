import { expect, type Page, type Route } from '@playwright/test';

export const SECTION_IDS = [
  'start', 'artwork', 'ratings', 'scores', 'badges', 'streaming', 'info', 'output', 'profile', 'install',
] as const;

const ART = (w: number, h: number) => `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}">
<defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#3a2a33"/><stop offset="1" stop-color="#14121a"/></linearGradient></defs>
<rect width="${w}" height="${h}" fill="url(#g)"/>
<rect x="${w * 0.06}" y="${h * 0.04}" width="${w * 0.2}" height="${h * 0.05}" rx="6" fill="#f3f1ec" opacity=".9"/>
<text x="50%" y="82%" fill="#f3f1ec" opacity=".5" font-family="sans-serif" font-size="${Math.round(w / 12)}" text-anchor="middle" letter-spacing="4">MOCK RENDER</text>
</svg>`;

/** Answers every render with a stand-in image, so the preview is deterministic offline. */
export async function mockRenders(page: Page, status = 200) {
  const handler = (route: Route) => {
    const path = new URL(route.request().url()).pathname;
    if (status !== 200) return route.fulfill({ status, body: 'refused' });
    const wide = /^\/(backdrop|thumbnail)\//.test(path);
    const logo = path.startsWith('/logo/');
    return route.fulfill({
      status: 200,
      contentType: 'image/svg+xml',
      body: logo ? ART(800, 200) : wide ? ART(1280, 720) : ART(580, 870),
    });
  };
  await page.route(/\/(poster|backdrop|thumbnail|logo)\/[^?]+(\?.*)?$/, handler);
}

/** The v4 page is a static export; controls are live once the section body has rendered. */
export async function openSection(page: Page, section: string) {
  await page.goto(section === 'start' ? '/configurator' : `/configurator?s=${section}`);
  await expect(page.locator('.sec-body h1')).toBeVisible();
  await expect(page.locator('.sec-sk')).toHaveCount(0);
}

export const fieldsOnPage = (page: Page) =>
  page.evaluate(() => [...document.querySelectorAll('[data-field]')].map(e => e.getAttribute('data-field') ?? ''));
