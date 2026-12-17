import { test, expect, type Page } from '@playwright/test';
import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { mockRenders, openSection } from './v4-helpers';

// The phone dock is one row: preview, Save, Install. Reset lives behind the ⋯
// menu and is only offered once the surface differs from its defaults.

const genreOn = (page: Page) => page.locator('section:has(> .card-head h2:text-is("Genre")) [data-field="genre"] button:has-text("On")');
const reset = (page: Page) => page.locator('.dock [data-field="action:resetSurface"]');
const more = (page: Page) => page.locator('.dock button[aria-label="More Actions"]');

const SHOTS = process.env.V4_SHOTS_DIR;

async function shot(page: Page, name: string) {
  if (!SHOTS) return;
  mkdirSync(SHOTS, { recursive: true });
  await page.screenshot({ path: join(SHOTS, `${name}.png`), animations: 'disabled' });
}

test.beforeEach(async ({ page }) => {
  await mockRenders(page);
});

for (const width of [320, 390]) {
  test(`the phone dock is a single row at ${width}px`, async ({ page }) => {
    await page.setViewportSize({ width, height: 800 });
    await openSection(page, 'badges');
    const rows = await page.locator('.dock').evaluate(dock => {
      const visible = [...dock.querySelectorAll<HTMLElement>('.dock-thumb, .dock-btns > *')]
        .filter(el => el.getBoundingClientRect().height > 0);
      return new Set(visible.map(el => { const r = el.getBoundingClientRect(); return Math.round(r.top + r.height / 2); })).size;
    });
    expect(rows).toBe(1);
    const height = await page.locator('.dock').evaluate(el => el.getBoundingClientRect().height);
    expect(height).toBeLessThan(80);
    await expect(page.locator('.dock a.btn:has-text("Install")')).toBeVisible();
    await expect(page.locator('.dock button:has-text("Save")')).toBeVisible();
    await expect(page.locator('.dock > .dock-btns > .btn:has-text("Reset")')).toHaveCount(0);
    await shot(page, `dock-${width}`);
  });
}

test('reset is offered only once the surface differs from its defaults', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 800 });
  await openSection(page, 'badges');
  await more(page).click();
  await expect(reset(page)).toBeVisible();
  await expect(reset(page)).toBeDisabled();
  await shot(page, 'dock-menu-defaults-390');
  await page.keyboard.press('Escape');
  await expect(reset(page)).toBeHidden();

  await genreOn(page).click();
  await expect(genreOn(page)).toHaveAttribute('aria-pressed', 'true');
  await more(page).click();
  await expect(reset(page)).toBeEnabled();
  await shot(page, 'dock-menu-390');
  await reset(page).click();
  await expect(reset(page)).toBeHidden();
  await expect(genreOn(page)).toHaveAttribute('aria-pressed', 'false');
  await expect(page.locator('.dock p')).toContainText('Default settings on Poster');
});
