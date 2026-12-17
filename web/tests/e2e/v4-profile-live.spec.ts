import { test, expect } from '@playwright/test';
import { mockRenders, openSection } from './v4-helpers';

// Creates, edits, signs out of, signs back into and deletes a real profile on
// the e2e server: the real XRDB binary on a throwaway database.

// Under E2E_DEV the page is served by next dev and the API by the binary on 3002.
const API = process.env.E2E_DEV === '1' ? 'http://127.0.0.1:3002' : '';
const letters = (n: number) => Array.from({ length: n }, () => 'abcdefghijklmnopqrstuvwxyz'[Math.floor(Math.random() * 26)]).join('');

test('a profile can be created, autosaved, signed out of, signed back into and deleted', async ({ page, request }) => {
  test.setTimeout(120_000);
  const alias = `vfour${letters(8)}`;
  const password = `pw-${letters(12)}`;
  await page.setViewportSize({ width: 1280, height: 900 });
  await mockRenders(page);

  // Create.
  await openSection(page, 'profile');
  await page.locator('[data-field="input:registerUsername"]').fill(alias);
  await page.locator('[data-field="input:registerPassword"]').fill(password);
  await page.locator('[data-field="action:createProfile"]').click();
  await expect(page.locator('[data-field="status:profileBanner"] h2')).toHaveText(alias);
  await expect(page.locator('[data-field="notice"]')).toContainText(alias);
  await expect(page.locator('.dock p')).toContainText('Saved');
  const created = await request.get(`${API}/profile/${alias}`, { headers: { 'X-Profile-Password': password } });
  expect(created.status()).toBe(200);

  // Edit: the change autosaves to the server.
  await page.locator('.cfg-nav a', { hasText: 'Badges' }).click();
  const genre = page.locator('section:has(> .card-head h2:text-is("Genre")) [data-field="genre"]');
  await genre.locator('button', { hasText: 'On' }).click();
  await expect(page.locator('.dock p')).toContainText('Saving');
  await expect(page.locator('.dock p')).toContainText('Saved', { timeout: 15_000 });
  const stored = await (await request.get(`${API}/profile/${alias}`, { headers: { 'X-Profile-Password': password } })).json();
  expect(stored.config.surfaces.poster.genre).toBe(true);

  // Sign out, then a wrong password is refused and the right one signs in.
  await page.locator('.cfg-nav a', { hasText: 'Profile' }).click();
  await page.locator('[data-field="action:closeProfile"]').click();
  await expect(page.locator('[data-field="action:signIn"]')).toBeVisible();
  await page.locator('[data-field="input:loadKey"]').fill(alias);
  await page.locator('[data-field="input:loadPassword"]').fill('not-the-password');
  await page.locator('[data-field="action:signInButton"]').click();
  await expect(page.locator('[data-field="notice"]')).toBeVisible();
  await expect(page.locator('[data-field="status:profileBanner"]')).toHaveCount(0);
  await page.locator('[data-field="input:loadPassword"]').fill(password);
  await page.locator('[data-field="action:signInButton"]').click();
  await expect(page.locator('[data-field="status:profileBanner"] h2')).toHaveText(alias);
  await page.locator('.cfg-nav a', { hasText: 'Badges' }).click();
  await expect(genre.locator('button', { hasText: 'On' })).toHaveAttribute('aria-pressed', 'true');

  // Delete takes a second press.
  await page.locator('.cfg-nav a', { hasText: 'Profile' }).click();
  await page.locator('[data-field="action:deleteProfile"]').click();
  await expect(page.locator('[data-field="action:deleteProfile"]')).toHaveText('Press Again to Delete');
  await page.locator('[data-field="action:deleteProfile"]').click();
  await expect(page.locator('[data-field="action:signIn"]')).toBeVisible();
  const gone = await request.get(`${API}/profile/${alias}`, { headers: { 'X-Profile-Password': password } });
  expect(gone.status()).toBe(404);
});
