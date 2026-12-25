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
  const saves: unknown[][] = [];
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
    const { artworkPicks } = route.request().postDataJSON();
    saves.push(artworkPicks);
    return route.fulfill({ json: { artworkPicks, versionToken: 't3' } });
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

test('a new choice is added to the saved ones', async ({ page }) => {
  const saves = await open(page, () => ({ status: 200, picks: [pick(1), pick(2)] }));
  await expect(page.locator('[data-field="artworkPicks"]')).toContainText('Film 2');
  await chooseFirst(page);
  await expect.poll(() => saves.length).toBe(1);
  expect(saves[0]).toHaveLength(3);
});

test('saved choices that did not load are never overwritten', async ({ page }) => {
  const saves = await open(page, () => ({ status: 503 }));
  await chooseFirst(page);
  await expect(page.getByText('Your artwork choices have not loaded yet')).toBeVisible();
  expect(saves).toHaveLength(0);
});
