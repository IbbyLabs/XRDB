import { test, expect, type Page } from '@playwright/test';
import { mockRenders, openSection } from './v4-helpers';

// Holding Undo, right-clicking it or Shift-clicking it puts every setting back
// to how the loaded profile was opened, and the toast that confirms it undoes that.

const genreOn = (page: Page) => page.locator('section:has(> .card-head h2:text-is("Genre")) [data-field="genre"] button:has-text("On")');
const posterGenre = (page: Page) => page.evaluate(() => JSON.parse(sessionStorage.getItem('xrdb-configs') ?? '{}').poster?.genre);

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await mockRenders(page);
  await page.addInitScript(() => {
    if (sessionStorage.getItem('rv-seeded')) return;
    sessionStorage.setItem('rv-seeded', '1');
    sessionStorage.setItem('xrdb-configs', JSON.stringify({ poster: { genre: true }, backdrop: {}, thumbnail: {}, logo: {} }));
    sessionStorage.setItem('xrdb-loaded-profile', JSON.stringify({
      id: 'p-revert', alias: 'revert', name: 'revert', hasPassword: false, password: '', versionToken: 't1',
    }));
  });
  // The stored profile is the defaults, so the session's Genre badge is a change since it was opened.
  await page.route(/\/profile\/p-revert(\?.*)?$/, route => route.fulfill({
    status: 200, contentType: 'application/json',
    body: JSON.stringify({ id: 'p-revert', alias: 'revert', config: { v: 2, surfaces: {} }, hasPassword: false, versionToken: 't2' }),
  }));
  await openSection(page, 'badges');
  await expect(genreOn(page)).toHaveAttribute('aria-pressed', 'true');
  await expect(page.locator('.dock p')).toContainText('Saved', { timeout: 15_000 });
});

test('the profile card has no revert button of its own', async ({ page }) => {
  await openSection(page, 'profile');
  await expect(page.locator('section.panel [data-field="action:revert"]')).toHaveCount(0);
  await expect(page.locator('.pv [data-field="action:revert"]')).toHaveCount(1);
});

test('holding Undo puts the profile back as it was opened, and the toast undoes it', async ({ page }) => {
  const undo = page.locator('.pv [data-field="action:undo"]');
  const box = (await undo.boundingBox())!;
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  await page.waitForTimeout(900);
  await page.mouse.up();
  const toast = page.locator('[data-field="notice"]');
  await expect(toast).toContainText('put back');
  await expect(genreOn(page)).toHaveAttribute('aria-pressed', 'false');
  expect(await posterGenre(page)).toBe(false);

  await toast.locator('[data-field="action:noticeUndo"]').click();
  await expect(genreOn(page)).toHaveAttribute('aria-pressed', 'true');
  expect(await posterGenre(page)).toBe(true);
});

test('right-clicking Undo does the same', async ({ page }) => {
  await page.locator('.pv [data-field="action:undo"]').click({ button: 'right' });
  await expect(page.locator('[data-field="notice"]')).toContainText('put back');
  await expect(genreOn(page)).toHaveAttribute('aria-pressed', 'false');
});

test('a plain click still undoes one step', async ({ page }) => {
  await page.locator('section:has(> .card-head h2:text-is("Genre")) [data-field="genre"] button:has-text("Off")').click();
  await expect(genreOn(page)).toHaveAttribute('aria-pressed', 'false');
  await page.locator('.pv [data-field="action:undo"]').click();
  await expect(genreOn(page)).toHaveAttribute('aria-pressed', 'true');
  await expect(page.locator('[data-field="notice"]')).toHaveCount(0);
});
