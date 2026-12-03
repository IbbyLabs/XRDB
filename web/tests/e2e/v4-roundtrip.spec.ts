import { test, expect, type Page } from '@playwright/test';
import { encodeShare, toStoredConfig, type SurfaceConfigs } from '../../components/configurator-types';
import { v3Surfaces } from '../v4/v3-saved-config';
import { mockRenders, openSection } from './v4-helpers';

// A config v3 saved has to come back out of v4 with every key unchanged, after
// v4 has drawn every built section's controls over it on every surface. A
// control that writes on mount, clamps, or drops a key it does not know fails.

const SURFACES = ['Poster', 'Backdrop', 'Thumbnail', 'Logo'];
const BUILT = ['start', 'artwork', 'ratings', 'scores', 'badges', 'streaming', 'info', 'output', 'profile', 'install'];

function expectEveryKeyKept(saved: SurfaceConfigs, written: Record<string, Record<string, unknown>>) {
  for (const [surface, cfg] of Object.entries(saved)) {
    for (const [key, value] of Object.entries(cfg)) {
      expect(written[surface]?.[key], `${surface}.${key}`).toEqual(value);
    }
  }
}

async function visitEverything(page: Page) {
  for (const section of BUILT) {
    await openSection(page, section);
    for (const surface of SURFACES) {
      await page.locator('[data-field="mediaType"] button', { hasText: surface }).click();
      await expect(page.locator('[data-field="mediaType"] button[aria-pressed="true"]')).toHaveText(surface);
    }
  }
}

test.beforeEach(async ({ page }) => {
  test.setTimeout(120_000);
  await page.setViewportSize({ width: 1280, height: 900 });
  await mockRenders(page);
  await page.addInitScript(() => { try { localStorage.setItem('xrdb-fine-tuning', '1'); } catch { /* blocked */ } });
});

test('a v3 session config survives v4 and saves back with every key unchanged', async ({ page }) => {
  const saved = v3Surfaces();
  await page.addInitScript(({ configs }) => {
    if (sessionStorage.getItem('rt-seeded')) return;
    sessionStorage.setItem('rt-seeded', '1');
    sessionStorage.setItem('xrdb-configs', JSON.stringify(configs));
    sessionStorage.setItem('xrdb-loaded-profile', JSON.stringify({
      id: 'p-roundtrip', alias: 'roundtrip', name: 'roundtrip', hasPassword: false, password: '', versionToken: 't1',
    }));
  }, { configs: saved });
  // The server's copy is the defaults, so the profile autosaves what the session holds.
  const bodies: { config: { v: number; surfaces: Record<string, Record<string, unknown>> } }[] = [];
  await page.route(/\/profile\/p-roundtrip(\?.*)?$/, async route => {
    if (route.request().method() === 'PUT') bodies.push(route.request().postDataJSON());
    await route.fulfill({
      status: 200, contentType: 'application/json',
      body: JSON.stringify({ id: 'p-roundtrip', alias: 'roundtrip', config: { v: 2, surfaces: {} }, hasPassword: false, versionToken: 't2' }),
    });
  });

  await visitEverything(page);
  const session = await page.evaluate(() => JSON.parse(sessionStorage.getItem('xrdb-configs') ?? '{}'));
  expectEveryKeyKept(saved, session);

  await expect(page.locator('.dock p')).toContainText('Saved', { timeout: 15_000 });
  expect(bodies.length).toBeGreaterThan(0);
  const config = bodies[bodies.length - 1].config;
  expect(config.v).toBe((toStoredConfig(saved) as { v: number }).v);
  expectEveryKeyKept(saved, config.surfaces);
});

test('a v3 share link opens in v4 with every key unchanged', async ({ page }) => {
  const saved = v3Surfaces();
  const fragment = encodeShare({ t: 'logo', id: 'tt0816692', title: 'Interstellar (2014)', cfgs: saved });
  await page.goto(`/configurator#c=${fragment}`);
  await expect(page.locator('[data-field="preview:currentTitle"]')).toHaveText('Interstellar (2014)');
  await expect(page.locator('[data-field="mediaType"] button[aria-pressed="true"]')).toHaveText('Logo');
  await visitEverything(page);
  const session = await page.evaluate(() => JSON.parse(sessionStorage.getItem('xrdb-configs') ?? '{}'));
  expectEveryKeyKept(saved, session);
});
