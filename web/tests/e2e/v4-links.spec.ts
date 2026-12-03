import { test, expect } from '@playwright/test';
import { existsSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { mockRenders } from './v4-helpers';

// Crawls every internal link reachable from the home page and fails on one that
// lands nowhere. The server answers an unknown path with the home page rather
// than a 404, so a path has to be a page the export actually built, and a
// #fragment has to name an element on the page it points at.

const DIST = join(__dirname, '..', '..', '..', 'internal', 'ui', 'dist');

function builtRoutes(): Set<string> {
  const routes = new Set<string>(['/']);
  for (const f of readdirSync(DIST)) {
    if (f.endsWith('.html') && f !== 'index.html' && f !== '404.html') routes.add(`/${f.slice(0, -5)}`);
  }
  return routes;
}

test('every internal link from the home page reaches a real page', async ({ page, baseURL }) => {
  test.setTimeout(180_000);
  test.skip(!existsSync(join(DIST, 'index.html')), 'needs the built export');
  const origin = new URL(baseURL ?? 'http://127.0.0.1:3002').origin;
  const routes = builtRoutes();
  await mockRenders(page);

  const queue = ['/'];
  const seen = new Set<string>(queue);
  const broken: string[] = [];
  const checkedHashes = new Set<string>();
  let pages = 0;

  while (queue.length > 0) {
    const target = queue.shift()!;
    const url = new URL(target, origin);
    const response = await page.goto(url.href);
    pages++;
    const status = response?.status() ?? 0;
    const path = url.pathname.replace(/\/$/, '') || '/';
    if (status >= 400) broken.push(`${target} answered ${status}`);
    else if (!routes.has(path) && !/\.[a-z0-9]+$/i.test(path)) broken.push(`${target} is not a built page (the server fell back to home)`);
    await page.waitForLoadState('networkidle').catch(() => {});

    const links = await page.evaluate(() => [...document.querySelectorAll('a[href]')]
      .map(a => (a as HTMLAnchorElement).href)
      .filter(Boolean));
    for (const href of links) {
      const u = new URL(href);
      if (u.origin !== origin) continue;
      if (u.hash && u.pathname === url.pathname && u.search === url.search) {
        const key = `${u.pathname}${u.search}${u.hash}`;
        if (checkedHashes.has(key)) continue;
        checkedHashes.add(key);
        const id = decodeURIComponent(u.hash.slice(1));
        if (id.startsWith('c=')) continue;
        const exists = await page.evaluate(i => document.getElementById(i) !== null, id);
        if (!exists) broken.push(`${key} names no element on ${u.pathname}`);
        continue;
      }
      // Render endpoints are images the preview links to, not pages.
      if (/^\/(poster|backdrop|thumbnail|logo)\//.test(u.pathname)) continue;
      const next = `${u.pathname}${u.search}`;
      if (!seen.has(next)) { seen.add(next); queue.push(next); }
    }
  }

  test.info().annotations.push({ type: 'crawl', description: `${pages} pages, ${seen.size} links followed, ${checkedHashes.size} fragments checked` });
  console.log(`link crawl: ${pages} pages, ${checkedHashes.size} fragments checked`);
  expect(broken).toEqual([]);
  expect(pages).toBeGreaterThan(10);
});
