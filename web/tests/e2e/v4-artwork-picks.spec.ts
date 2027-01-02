import { test, expect, type Page } from '@playwright/test';
import { mockRenders, openSection } from './v4-helpers';

const ID = '7f3a2c9e41b84d0c9d1e5a6b7c8d9e0f';
const pick = (n: number) => ({ kind: 'movie', tmdbId: String(n), surface: 'poster', source: 'tmdb', url: `https://image.tmdb.org/t/p/original/${n}.jpg`, title: `Film ${n}` });
const CHOICES = {
  kind: 'movie', tmdbId: '603', imdbId: 'tt0133093', title: 'The Matrix', year: 1999, originalLanguage: 'en',
  choices: [{ surface: 'poster', source: 'tmdb', url: 'https://image.tmdb.org/t/p/original/new.jpg', thumb: '', language: 'en' }],
};
const profile = { id: ID, alias: 'myposters', name: '', config: { v: 2, surfaces: {} }, hasPassword: false, versionToken: 't2', keysSet: [] };

async function open(page: Page, stored: () => { status: number; picks?: unknown[] }) {
  const saves: { set?: unknown[]; remove?: unknown[] }[] = [];
  await page.addInitScript(p => {
    sessionStorage.setItem('xrdb-loaded-profile', JSON.stringify(p));
  }, { ...profile, password: '' });
  await mockRenders(page);
  await page.route(/image\.tmdb\.org/, route => route.abort());
  await page.route(/\/api\/artwork-choices/, route => route.fulfill({ json: CHOICES }));
  await page.route(new RegExp(`/profile/${ID}(\\?.*)?$`), route => {
    const { status, picks } = stored();
    return status === 200 ? route.fulfill({ json: { ...profile, artworkPicks: picks } }) : route.fulfill({ status, body: 'down' });
  });
  await page.route(new RegExp(`/profile/${ID}/artwork-picks$`), route => {
    expect(route.request().method()).toBe('PATCH');
    const change = route.request().postDataJSON();
    saves.push(change);
    const gone = (p: { tmdbId?: string }) => (change.remove ?? []).some((k: { tmdbId: string }) => k.tmdbId === p.tmdbId);
    const kept = (stored().picks ?? []).filter(p => !gone(p as { tmdbId?: string }));
    return route.fulfill({ json: { artworkPicks: [...kept, ...(change.set ?? [])], versionToken: 't3' } });
  });
  await openSection(page, 'artwork');
  return saves;
}

async function chooseFirst(page: Page) {
  await page.locator('[data-field="action:artworkForTitle"]').first().click();
  const sheet = page.locator('[data-field="artworkPicker"]');
  await sheet.locator('.pk-it').first().click();
  await sheet.locator('[data-field="action:useArtwork"]').click();
}

test('only the new choice is sent, and choices made in another tab stay', async ({ page }) => {
  let stored = [pick(1)];
  const saves = await open(page, () => ({ status: 200, picks: stored }));
  const list = page.locator('[data-field="artworkPicks"]');
  await expect(list).toContainText('Film 1');
  stored = [pick(1), pick(2)];
  await chooseFirst(page);
  await expect.poll(() => saves.length).toBe(1);
  expect(saves[0]).toEqual({ set: [expect.objectContaining({ tmdbId: '603', surface: 'poster' })] });
  await expect(list).toContainText('Film 2');
  await expect(list).toContainText('The Matrix');
});

test('putting a title back to automatic removes that one choice', async ({ page }) => {
  const saves = await open(page, () => ({ status: 200, picks: [pick(1), pick(2)] }));
  const list = page.locator('[data-field="artworkPicks"]');
  await list.getByRole('button', { name: /Film 1/ }).last().click();
  await expect.poll(() => saves.length).toBe(1);
  expect(saves[0]).toEqual({ remove: [{ kind: 'movie', tmdbId: '1', surface: 'poster' }] });
  await expect(list).toContainText('Film 2');
  await expect(list).not.toContainText('Film 1');
});

test('two quick removals end with neither choice on the page', async ({ page }) => {
  let list = [pick(1), pick(2), pick(3)];
  await open(page, () => ({ status: 200, picks: list }));
  let first = true;
  await page.route(new RegExp(`/profile/${ID}/artwork-picks$`), async route => {
    const gone = route.request().postDataJSON().remove[0].tmdbId;
    list = list.filter(p => p.tmdbId !== gone);
    const answer = { artworkPicks: list, versionToken: `t-${gone}` };
    if (first) { first = false; await new Promise(r => setTimeout(r, 800)); }
    return route.fulfill({ json: answer });
  });
  const shown = page.locator('[data-field="artworkPicks"]');
  await shown.getByRole('button', { name: /Film 1/ }).last().click();
  await shown.getByRole('button', { name: /Film 2/ }).last().click();
  await page.waitForTimeout(1800);
  await expect(shown).toContainText('Film 3');
  await expect(shown).not.toContainText('Film 1');
  await expect(shown).not.toContainText('Film 2');
});

test('a waiting save goes to the profile it was made on', async ({ page }) => {
  const OTHER = '1b2c3d4e5f60718293a4b5c6d7e8f901';
  await page.addInitScript(() => localStorage.setItem('xrdb-recent-profiles', JSON.stringify([{ key: 'second', name: 'Second' }])));
  await open(page, () => ({ status: 200, picks: [pick(1), pick(2)] }));
  await page.route(new RegExp(`/profile/(second|${OTHER})(\\?.*)?$`), route =>
    route.fulfill({ json: { ...profile, id: OTHER, alias: 'second', artworkPicks: [pick(1), pick(2), pick(9)] } }));
  const saved: string[] = [];
  let release = () => {};
  const held = new Promise<void>(r => { release = r; });
  await page.route(/\/profile\/[^/]+\/artwork-picks$/, async route => {
    saved.push(`${new URL(route.request().url()).pathname.split('/')[2]} ${route.request().postDataJSON().remove[0].tmdbId}`);
    if (saved.length === 1) await held;
    return route.fulfill({ json: { artworkPicks: [], versionToken: 't4' } });
  });
  const shown = page.locator('[data-field="artworkPicks"]');
  await shown.getByRole('button', { name: /Film 1/ }).last().click();
  await shown.getByRole('button', { name: /Film 2/ }).last().click();
  await page.locator('a[href*="s=profile"], button[data-section="profile"]').first().click();
  await page.locator('[data-field="action:closeProfile"]').click();
  await page.locator('[data-field="action:recentProfiles"] button', { hasText: 'Second' }).click();
  await expect(page.locator('[data-field="action:closeProfile"]')).toBeVisible();
  release();
  await expect.poll(() => saved).toEqual([`${ID} 1`, `${ID} 2`]);
  await page.locator('a[href*="s=artwork"], button[data-section="artwork"]').first().click();
  await expect(shown).toContainText('Film 9');
  await expect(shown).toContainText('Film 1');
});

test('a save that gets no answer gives up, lets the next one through and keeps its message', async ({ page }) => {
  await page.addInitScript(() => {
    const real = AbortSignal.timeout.bind(AbortSignal);
    AbortSignal.timeout = ms => real(ms === 30_000 ? 700 : ms);
  });
  await open(page, () => ({ status: 200, picks: [pick(1), pick(2)] }));
  let calls = 0;
  await page.route(new RegExp(`/profile/${ID}/artwork-picks$`), route => {
    calls += 1;
    if (calls > 1) return route.fulfill({ json: { artworkPicks: [pick(1)], versionToken: 't4' } });
  });
  const shown = page.locator('[data-field="artworkPicks"]');
  await shown.getByRole('button', { name: /Film 1/ }).last().click();
  await shown.getByRole('button', { name: /Film 2/ }).last().click();
  await expect(shown).not.toContainText('Film 2');
  await expect(shown).toContainText('Film 1');
  await expect(page.getByText('Film 1: Could not save your artwork choice')).toBeVisible();
});

test('failed saves are named until they save or the message is dismissed', async ({ page }) => {
  const down = new Set(['1', '2']);
  let list = [1, 2, 3, 4].map(pick);
  await open(page, () => ({ status: 200, picks: list }));
  await page.route(new RegExp(`/profile/${ID}/artwork-picks$`), route => {
    const { tmdbId } = route.request().postDataJSON().remove[0];
    if (down.has(tmdbId)) return route.fulfill({ status: 500, body: 'The server could not save it' });
    list = list.filter(p => p.tmdbId !== tmdbId);
    return route.fulfill({ json: { artworkPicks: list, versionToken: 't4' } });
  });
  const shown = page.locator('[data-field="artworkPicks"]');
  const notice = page.locator('[data-field="notice"]');
  const remove = (n: number) => shown.getByRole('button', { name: new RegExp(`Film ${n}`) }).last().click();
  await remove(1);
  await expect(notice).toContainText('Film 1: ');
  await remove(2);
  await expect(notice).toContainText('Film 1, Film 2: ');
  await remove(3);
  await expect(shown).not.toContainText('Film 3');
  await expect(notice).toContainText('Film 1, Film 2: ');
  down.delete('1');
  await remove(1);
  await expect(shown).not.toContainText('Film 1');
  await expect(notice).toContainText('Film 2: ');
  await expect(notice).not.toContainText('Film 1');
  await notice.getByRole('button', { name: 'Dismiss' }).click();
  await remove(4);
  await expect(notice).toContainText('Film 4 is back to automatic artwork');
});

test('saved choices that did not load are never overwritten', async ({ page }) => {
  const saves = await open(page, () => ({ status: 503 }));
  await chooseFirst(page);
  await expect(page.getByText('Your artwork choices have not loaded yet')).toBeVisible();
  expect(saves).toHaveLength(0);
});

/** True when the message is drawn on top, inside the screen and not switched off. */
const messageOnTop = (page: Page) => page.evaluate(() => {
  const all = [...document.querySelectorAll('[data-field="notice"]')];
  if (all.length !== 1 || all[0].closest('[inert]')) return false;
  const r = all[0].getBoundingClientRect();
  const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
  return r.top >= 0 && r.bottom <= innerHeight && !!hit && all[0].contains(hit);
});

for (const [name, size] of [['phone', { width: 390, height: 844 }], ['desktop', { width: 1280, height: 900 }]] as const) {
  test(`a failed save says so on top of the picker on a ${name}`, async ({ page }) => {
    await page.setViewportSize(size);
    await open(page, () => ({ status: 200, picks: [] }));
    let down = true;
    await page.route(new RegExp(`/profile/${ID}/artwork-picks$`), route => down
      ? route.fulfill({ status: 503, body: 'The server is busy' })
      : route.fulfill({ json: { artworkPicks: [], versionToken: 't4' } }));
    if (name === 'phone') await page.getByRole('button', { name: 'Show the preview' }).click();
    await chooseFirst(page);
    const notice = page.locator('[data-field="notice"]');
    await expect(notice).toContainText('The Matrix (1999): The server is busy');
    await expect.poll(() => messageOnTop(page)).toBe(true);
    down = false;
    await page.locator('[data-field="action:useArtwork"]').click();
    await expect(page.locator('[data-field="artworkPicker"]')).toHaveCount(0);
    await expect(notice).toContainText('now uses the poster you chose');
    await expect.poll(() => messageOnTop(page)).toBe(true);
  });
}

test('Escape closes the picker and leaves the preview sheet under it open', async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await open(page, () => ({ status: 200, picks: [] }));
  await page.getByRole('button', { name: 'Show the preview' }).click();
  await page.locator('[data-field="action:artworkForTitle"]').first().click();
  const picker = page.locator('[data-field="artworkPicker"]');
  await expect(picker.locator('.pk-it').first()).toBeVisible();
  await expect(picker).toBeFocused();
  await page.keyboard.press('Escape');
  await expect(picker).toHaveCount(0);
  await expect(page.getByRole('dialog', { name: 'Preview' })).toBeVisible();
  expect(await page.evaluate(() => document.querySelector<HTMLElement>('.cfg')?.inert)).toBe(true);
  await page.keyboard.press('Escape');
  await expect(page.getByRole('dialog', { name: 'Preview' })).toHaveCount(0);
  expect(await page.evaluate(() => document.querySelector<HTMLElement>('.cfg')?.inert)).toBe(false);
});

test('languages outside the poster list are shown by name', async ({ page }) => {
  await open(page, () => ({ status: 200, picks: [] }));
  await page.route(/\/api\/artwork-choices/, route => route.fulfill({ json: {
    ...CHOICES, choices: ['en', 'hr', 'cz', 'cs'].map(language => ({ ...CHOICES.choices[0], language, url: `https://image.tmdb.org/t/p/original/${language}.jpg` })),
  } }));
  await page.locator('[data-field="action:artworkForTitle"]').first().click();
  const options = page.locator('[data-field="artworkLanguageFilter"] option');
  await expect(options.filter({ hasText: 'Croatian (1)' })).toHaveCount(1);
  await expect(options.filter({ hasText: 'Czech (2)' })).toHaveCount(1);
});
