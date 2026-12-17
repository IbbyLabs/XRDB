import { test, expect, chromium, type Page } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { SECTION_IDS, fieldsOnPage, mockRenders, openSection } from './v4-helpers';

// Every v3 option must have a v4 control carrying data-field="<v3 id>". The two
// exceptions live in the allowlist: pending (must stay empty) and apiOnly, the
// request-level inputs an app sets, which must each be documented on Install
// under Set by Apps with data-api="<v3 id>" instead.

interface Option { id: string; kind: string }
const contract = (name: string) => join(__dirname, '..', 'v4', 'contract', name);
const OPTIONS = (JSON.parse(readFileSync(contract('v3-options.json'), 'utf8')) as { options: Option[] }).options;
const ALLOW = JSON.parse(readFileSync(join(__dirname, '..', 'v4', 'parity-allowlist.json'), 'utf8')) as {
  pending: Record<string, string>; apiOnly: Record<string, string>;
};

/** A signed-in profile restored from the session, with the server's copy mocked. */
async function seedProfile(page: Page, profile: Record<string, unknown>, extras: Record<string, string> = {}) {
  await page.addInitScript(({ p, extra }) => {
    sessionStorage.setItem('xrdb-loaded-profile', JSON.stringify(p));
    for (const [k, v] of Object.entries(extra)) localStorage.setItem(k, v);
  }, { p: profile, extra: extras });
  await page.route(new RegExp(`/profile/${profile.id}(\\?.*)?$`), route => route.fulfill({
    status: 200, contentType: 'application/json',
    body: JSON.stringify({ id: profile.id, alias: profile.alias, config: { v: 2, surfaces: {} }, hasPassword: profile.hasPassword, versionToken: 't2' }),
  }));
  await page.route(new RegExp(`/profile/${profile.id}/trakt`), route => route.fulfill({
    status: 200, contentType: 'application/json', body: JSON.stringify({ available: true, linked: false, pending: false, needsRelink: false }),
  }));
}

test('every v3 option has a v4 control, and every app-set input is documented', async ({ page, browser, baseURL }) => {
  test.setTimeout(240_000);
  const found = new Set<string>();
  const collectFrom = async (p: Page) => { for (const f of await fieldsOnPage(p)) found.add(f); };
  const collect = () => collectFrom(page);

  await page.addInitScript(() => {
    localStorage.setItem('xrdb-fine-tuning', '1');
    localStorage.setItem('xrdb-recent-profiles', JSON.stringify([{ key: 'myposters', name: 'myposters' }]));
  });
  await page.setViewportSize({ width: 1280, height: 900 });
  await mockRenders(page);

  for (const id of SECTION_IDS) {
    await openSection(page, id);
    await collect();
  }

  // States: a template's notice and its Undo, a pinned title, the episode
  // picker on Thumbnail, and the phone's way back to the preview.
  await openSection(page, 'start');
  await page.locator('.tpl > button').first().click();
  await expect(page.locator('[data-field="action:noticeUndo"]')).toBeVisible();
  await collect();
  await page.locator('[data-field="action:pinTitle"]').click();
  await expect(page.locator('[data-field="action:pinnedChips"]')).toBeVisible();
  await page.locator('[data-field="mediaType"] button', { hasText: 'Thumbnail' }).click();
  await expect(page.locator('[data-field="previewEpisode"]')).toBeVisible();
  await collect();
  await page.setViewportSize({ width: 390, height: 844 });
  await collect();
  await page.setViewportSize({ width: 1280, height: 900 });

  // The two preview failures: a keyed instance (401) and anything else.
  await page.unrouteAll({ behavior: 'ignoreErrors' });
  await mockRenders(page, 401);
  await openSection(page, 'start');
  await expect(page.locator('[data-field="preview:errorNeedsKey"]')).toBeVisible();
  await collect();
  await page.unrouteAll({ behavior: 'ignoreErrors' });
  await mockRenders(page, 500);
  await openSection(page, 'start');
  await expect(page.locator('[data-field="preview:errorGeneric"]')).toBeVisible();
  await collect();

  // What a reload keeps is described in Help.
  await page.goto('/help');
  await expect(page.locator('[data-field="persist:session"]')).toBeVisible();
  await collect();

  // Signed in, with no username and no password, while this browser knows a
  // username: the warning, Set a Password and Revert all show.
  const open = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const signedIn = await open.newPage();
  await mockRenders(signedIn);
  await signedIn.addInitScript(() => {
    sessionStorage.setItem('xrdb-configs', JSON.stringify({ poster: { genre: true }, backdrop: {}, thumbnail: {}, logo: {} }));
  });
  await seedProfile(signedIn, { id: 'pnoalias', alias: '', name: '', hasPassword: false, password: '', versionToken: 't1' },
    { 'xrdb-recent-profiles': JSON.stringify([{ key: 'myposters', name: 'myposters' }]) });
  await openSection(signedIn, 'profile');
  await expect(signedIn.locator('[data-field="warn:otherUsernames"]')).toBeVisible();
  await expect(signedIn.locator('[data-field="action:revert"]')).toBeVisible();
  await collectFrom(signedIn);
  await open.close();

  // A password-protected profile restored without its password is locked.
  const lockedCtx = await browser.newContext({ viewport: { width: 1280, height: 900 } });
  const locked = await lockedCtx.newPage();
  await mockRenders(locked);
  await seedProfile(locked, { id: 'plocked', alias: 'locked', name: 'locked', hasPassword: true, password: '', versionToken: 't1' });
  await openSection(locked, 'profile');
  await expect(locked.locator('[data-field="input:unlockPassword"]')).toBeVisible();
  await collectFrom(locked);
  await lockedCtx.close();

  // The public-instance note only shows on the canonical host.
  const port = new URL(baseURL ?? 'http://127.0.0.1:3002').port;
  const canonicalBrowser = await chromium.launch({ args: ['--host-resolver-rules=MAP extendedratings.com 127.0.0.1'] });
  let documented: string[] = [];
  try {
    const canonical = await canonicalBrowser.newPage();
    await canonical.goto(`http://extendedratings.com:${port}/configurator?s=install`);
    await expect(canonical.locator('[data-field="info:publicInstance"]')).toBeVisible();
    await collectFrom(canonical);
    documented = await canonical.evaluate(() => [...document.querySelectorAll('[data-api]')].map(e => e.getAttribute('data-api') ?? ''));
  } finally {
    await canonicalBrowser.close();
  }

  const ids = new Set(OPTIONS.map(o => o.id));
  const typos = [...found].filter(f => !ids.has(f) && !f.includes('.'));
  expect(typos, 'data-field values that name no v3 option').toEqual([]);

  const pending = Object.keys(ALLOW.pending);
  const apiOnly = Object.keys(ALLOW.apiOnly);
  expect(pending, 'the pending allowlist must stay empty').toEqual([]);
  expect(apiOnly.filter(id => !ids.has(id)), 'apiOnly entries that name no v3 option').toEqual([]);
  expect(apiOnly.filter(id => OPTIONS.find(o => o.id === id)?.kind !== 'api'), 'apiOnly entries that are not request-level inputs').toEqual([]);
  expect(apiOnly.filter(id => !documented.includes(id)), 'apiOnly entries missing from Set by Apps').toEqual([]);
  expect(apiOnly.filter(id => found.has(id)), 'apiOnly entries that also have a control').toEqual([]);

  const missing = OPTIONS.filter(o => !found.has(o.id) && !apiOnly.includes(o.id)).map(o => o.id);
  expect(missing, 'v3 options with no v4 control').toEqual([]);

  const summary = `${OPTIONS.length - apiOnly.length} of ${OPTIONS.length} options have a v4 control; ${apiOnly.length} app-set inputs documented; pending ${pending.length}`;
  test.info().annotations.push({ type: 'parity', description: summary });
  console.log(`v4 parity: ${summary}`);
});
