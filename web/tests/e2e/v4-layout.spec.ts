import { test, expect, type Page } from '@playwright/test';
import { mkdirSync } from 'node:fs';
import { join } from 'node:path';
import { mockRenders, openSection } from './v4-helpers';
import { signInAsAdmin } from './admin-session';

// Layout checks for the v4 configurator at 320, 390 and 1280, filled with the
// longest values the data allows. Ported from the uptime-status layout test.
// V4_SHOTS_DIR, when set, saves a full-page screenshot of every case.

const WIDTHS = [320, 390, 1280];
const SECTIONS = ['start', 'artwork', 'ratings', 'scores', 'badges', 'streaming', 'info', 'output', 'profile', 'install', 'sections'];
const SHOTS = process.env.V4_SHOTS_DIR;

// Elements poking past the viewport, ignoring sideways scrollers that are meant to.
const OVERFLOW = `(() => {
  const vw = document.documentElement.clientWidth;
  const out = [];
  if (document.documentElement.scrollWidth > vw) out.push("document " + document.documentElement.scrollWidth + " > " + vw);
  for (const el of document.querySelectorAll("body *")) {
    if (el.closest(".scroll-row, .sr, [hidden], svg[width='0']")) continue;
    const r = el.getBoundingClientRect();
    if (r.width > 0 && r.height > 0 && (r.right > vw + 0.5 || r.left < -0.5)) out.push(el.tagName.toLowerCase() + "." + String(el.className).split(" ")[0] + " right=" + Math.round(r.right));
  }
  for (const el of document.querySelectorAll(".sheet")) {
    if (el.scrollWidth > el.clientWidth + 0.5) out.push(String(el.className).split(" ")[0] + " scrolls " + el.scrollWidth + " > " + el.clientWidth);
  }
  return out.slice(0, 10);
})()`;

// Controls under 44px, or with no accessible name. A hidden input is measured by its label.
const TARGETS = `(() => {
  const visible = (el) => { const r = el.getBoundingClientRect(); const cs = getComputedStyle(el); return r.width > 0 && r.height > 0 && cs.visibility !== "hidden" && !el.closest("[hidden],[aria-hidden=true],[inert]"); };
  const label = (el) => (el.getAttribute("aria-label") || (el.getAttribute("aria-labelledby") || "").split(" ").map((id) => document.getElementById(id)?.textContent || "").join(" ") || (el.labels && [...el.labels].map((l) => l.textContent).join(" ")) || el.textContent || el.getAttribute("title") || [...el.querySelectorAll("img[alt]")].map((i) => i.alt).join(" ") || el.getAttribute("placeholder") || "").trim();
  const name = (el) => el.tagName.toLowerCase() + "." + String(el.className).split(" ")[0] + " '" + label(el).slice(0, 30) + "'";
  const out = [];
  for (const el of document.querySelectorAll("a[href], button, input:not([type=hidden]), select, textarea, summary, [role=button], [role=slider], [role=tab]")) {
    const tiny = el.tagName === "INPUT" && el.labels && el.labels[0] && el.getBoundingClientRect().width <= 1;
    const host = tiny ? el.labels[0] : el;
    if (!visible(host)) continue;
    if (!label(el)) out.push("unnamed " + name(el));
    const after = getComputedStyle(el, "::after");
    const hit = after.content !== "none" && after.position === "absolute" && el.offsetParent ? el.offsetParent : host;
    const r = hit.getBoundingClientRect();
    const inText = el.tagName === "A" && getComputedStyle(el).display === "inline";
    if (!inText && (r.width < 43.5 || r.height < 43.5)) out.push(name(el) + " " + Math.round(r.width) + "x" + Math.round(r.height));
  }
  return out.slice(0, 12);
})()`;

// Content cut off by a box that hides overflow: text set in a clipping box wider than it, or a
// text, control or image sticking out past its nearest clipping ancestor. Ellipsis
// truncation, scrollers and anything marked data-scroll are left alone.
const CLIP = `(() => {
  const clips = (cs) => /hidden|clip/.test(cs.overflowX);
  const skip = (el) => el.closest("[aria-hidden=true], [hidden], [inert], .sr, .sr-only, [data-scroll], .scroll-row");
  const ellipsis = (cs) => cs.textOverflow === "ellipsis";
  const hasText = (el) => [...el.childNodes].some((n) => n.nodeType === 3 && n.textContent.trim());
  const meaningful = (el) => hasText(el) || el.matches("a[href], button, input, select, textarea, img, [role=button], [role=slider]");
  const name = (el) => el.tagName.toLowerCase() + (el.id ? "#" + el.id : "") + (typeof el.className === "string" && el.className ? "." + el.className.trim().split(/\\s+/)[0] : "") + " '" + (el.getAttribute("aria-label") || el.textContent || "").trim().replace(/\\s+/g, " ").slice(0, 28) + "'";
  const out = [];
  for (const el of document.querySelectorAll("body *")) {
    if (skip(el)) continue;
    const cs = getComputedStyle(el);
    if (cs.display === "none" || cs.visibility === "hidden" || cs.display === "contents") continue;
    const r = el.getBoundingClientRect();
    if (r.width < 1 || r.height < 1) continue;
    if (clips(cs) && !ellipsis(cs) && hasText(el) && el.scrollWidth > el.clientWidth + 1) {
      out.push(\`\${name(el)} hides \${el.scrollWidth - el.clientWidth}px\`);
      continue;
    }
    if (!meaningful(el)) continue;
    let a = el.parentElement;
    while (a && a !== document.documentElement && !clips(getComputedStyle(a))) a = a.parentElement;
    if (a && a !== document.documentElement && !ellipsis(getComputedStyle(a))) {
      const ar = a.getBoundingClientRect();
      const right = clips(cs) || ellipsis(cs) ? r.right : Math.max(r.right, r.left + el.scrollWidth);
      if (right > ar.right + 1 || r.left < ar.left - 1) out.push(\`\${name(el)} cut off by \${name(a)}\`);
    }
  }
  return [...new Set(out)].slice(0, 15);
})()`;

// A "·" separator that starts a line.
const STRAY_DOTS = `(() => {
  const out = [];
  const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
  let prev = null;
  const range = document.createRange();
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    const host = node.parentElement;
    if (!host || host.closest("[hidden], [aria-hidden=true], .sr, .sr-only, script, style, option")) continue;
    const text = node.textContent;
    for (let i = 0; i < text.length; i++) {
      if (/\\s/.test(text[i])) continue;
      range.setStart(node, i);
      range.setEnd(node, i + 1);
      const r = range.getClientRects()[0];
      if (!r || r.width === 0) continue;
      if (text[i] === "·" && prev && r.top > prev.bottom - 2) out.push((host.textContent || "").trim().slice(0, 50));
      prev = r;
    }
  }
  return [...new Set(out)].slice(0, 8);
})()`;

// The longest values the data holds: the longest title, option labels and a saved profile.
const LONG_TITLE = 'Dr. Strangelove or: How I Learned to Stop Worrying and Love the Bomb (1964)';
async function seedLongest(page: Page) {
  await page.addInitScript(({ title }) => {
    try {
      const surface = {
        placeholderStyle: 'marker', trendingStyle: 'flame-word', language: 'pt-BR', fallbackLanguage: 'uk',
        artworkSource: 'random', episodeArtworkMode: 'streaming', textPreference: 'alternative',
        genreBadgeAnimeGrouping: 'animation', genreBadgeLabel: 'family', genreBadgeAccent: 'left',
        releaseStatusFont: 'display', releaseStatusPos: 'bc', ageRatingPos: 'br', genrePos: 'bc',
        ageRatingTileColor: '#ffcc34', genreFamilyColors: { scifi: '#38bdf8', horror: '#ff6b6b' },
        releaseStatusBorderWidth: 4, genreBadgeBorderWidth: 3, ageRatingBorderWidth: 2,
        ageRating: true, genre: true, releaseStatus: true, trendingRank: true, trending: true,
        logoShadowOffsetX: -200, logoScrimSize: 200, randomPosterMinVoteCount: 12000,
        ratings: ['metacriticuser', 'allocinepress', 'rogerebert', 'rtaudience', 'imdb', 'mal'],
        ratingsMovie: ['metacriticuser', 'allocinepress'], ratingProviderIconUrl: { metacriticuser: 'https://example.com/a-very-long-path/to/an/icon-for-metacritic-user.png' },
        aggregateDynamicStops: '0:#c0392b,39:#c0392b,40:#e67e22,69:#e67e22,70:#27ae60,100:#27ae60',
        ratingPresentation: 'dual-minimal', ringShape: 'fillpill', ringValueSource: 'priority-audience',
        providers: true, providersAllow: ['Amazon Prime Video', 'Paramount Plus', 'Discovery Plus'],
        badges: ['4k', 'hdr10plus', 'hdr10', 'dv', 'bdremux', 'atmos'], qualityBadgesMode: 'best', qualityBadgesStyle: 'community-badge',
        metaLine: true, ratingRing: true, aggregateBar: true, size: '4k', watchedProgress: true,
      };
      sessionStorage.setItem('xrdb-media-title', JSON.stringify(title));
      sessionStorage.setItem('xrdb-media-id', JSON.stringify('tt0057012'));
      sessionStorage.setItem('xrdb-media-picked', 'true');
      sessionStorage.setItem('xrdb-configs', JSON.stringify({ poster: surface, backdrop: surface, thumbnail: surface, logo: surface }));
      sessionStorage.setItem('xrdb-loaded-profile', JSON.stringify({
        id: '7f3a2c9e41b84d0c9d1e5a6b7c8d9e0f', alias: 'theverylongestaliasanyonecouldpick',
        name: 'theverylongestaliasanyonecouldpick', hasPassword: false, password: '', versionToken: 'r2fm9c0q',
      }));
      localStorage.setItem('xrdb-fine-tuning', '1');
      localStorage.setItem('xrdb-pins', JSON.stringify([
        { id: 'tt0057012', title },
        { id: 'tt15239678', title: 'Dune: Part Two (2024)' },
        { id: 'tmdb:series:94605', title: 'Arcane (2021)' },
      ]));
    } catch { /* storage blocked */ }
  }, { title: LONG_TITLE });
}

/** The seeded profile's stored copy, as the server would return it. */
async function mockProfile(page: Page) {
  await page.route(/\/profile\/7f3a2c9e41b84d0c9d1e5a6b7c8d9e0f(\?.*)?$/, route => route.fulfill({
    status: 200, contentType: 'application/json',
    body: JSON.stringify({ id: '7f3a2c9e41b84d0c9d1e5a6b7c8d9e0f', alias: 'theverylongestaliasanyonecouldpick', config: { v: 2, surfaces: {} }, hasPassword: false, versionToken: 'r2fm9c0q' }),
  }));
}

async function check(page: Page, label: string) {
  expect(await page.evaluate(OVERFLOW), `${label}: horizontal overflow`).toEqual([]);
  expect(await page.evaluate(TARGETS), `${label}: targets under 44px or unnamed`).toEqual([]);
  expect(await page.evaluate(CLIP), `${label}: clipped content`).toEqual([]);
  expect(await page.evaluate(STRAY_DOTS), `${label}: a line starts with ·`).toEqual([]);
}

async function shot(page: Page, name: string) {
  if (!SHOTS) return;
  mkdirSync(SHOTS, { recursive: true });
  await page.screenshot({ path: join(SHOTS, `${name}.png`), fullPage: true, animations: 'disabled' });
}

async function settle(page: Page) {
  await page.locator('.pv-art img:not(.is-loading), .dock-thumb img').first().waitFor({ state: 'attached', timeout: 10_000 }).catch(() => {});
  await page.evaluate(() => document.fonts.ready);
  await page.waitForTimeout(300);
}

for (const width of WIDTHS) {
  test.describe(`v4 configurator at ${width}px`, () => {
    test.beforeEach(async ({ page }) => {
      await page.setViewportSize({ width, height: width < 760 ? 844 : 900 });
      await mockRenders(page);
      await mockProfile(page);
      await seedLongest(page);
    });

    test('profile signed out fits, names its controls and clips nothing', async ({ page }) => {
      await page.addInitScript(() => {
        sessionStorage.removeItem('xrdb-loaded-profile');
        localStorage.setItem('xrdb-recent-profiles', JSON.stringify([
          { key: 'theverylongestaliasanyonecouldpick', name: 'theverylongestaliasanyonecouldpick' },
          { key: 'myposters', name: 'myposters' },
        ]));
      });
      await openSection(page, 'profile');
      await expect(page.locator('[data-field="action:signIn"]')).toBeVisible();
      await settle(page);
      await check(page, `profile signed out at ${width}px`);
      await shot(page, `profile-signed-out-${width}`);
    });

    for (const section of SECTIONS) {
      test(`${section} fits, names its controls and clips nothing`, async ({ page }) => {
        await openSection(page, section);
        if (section === 'start') await page.locator('.tpl > button').first().waitFor();
        await settle(page);
        await check(page, `${section} at ${width}px`);
        await shot(page, `${section}-${width}`);
      });
    }

    if (width < 1024) {
      test('the preview sheet fits and closes on Escape', async ({ page }) => {
        await openSection(page, 'artwork');
        await page.locator('[data-field="action:backToPreview"]').click();
        const sheet = page.getByRole('dialog', { name: 'Preview' });
        await expect(sheet).toBeVisible();
        await settle(page);
        await check(page, `preview sheet at ${width}px`);
        if (SHOTS) await page.screenshot({ path: join(SHOTS, `sheet-${width}.png`), animations: 'disabled' });
        await page.keyboard.press('Escape');
        await expect(sheet).toHaveCount(0);
        await expect(page.locator('[data-field="action:backToPreview"]')).toBeFocused();
      });
    }
  });
}

// The rest of the site, on the same kit layout.
const PAGES: { name: string; path: string; ready: string; admin?: boolean }[] = [
  { name: 'home', path: '/', ready: '.home-hero h1' },
  { name: 'help', path: '/help', ready: '.prose h2' },
  { name: 'privacy', path: '/privacy', ready: '.prose h2' },
  { name: 'api-keys', path: '/integrations', ready: '.pg-head h1' },
  { name: 'admin-locked', path: '/admin', ready: '.admin-lock-title' },
  { name: 'admin', path: '/admin', ready: '[role="tablist"]', admin: true },
  { name: 'not-found', path: '/no-such-page', ready: '.nf h1' },
];

for (const width of WIDTHS) {
  test.describe(`site pages at ${width}px`, () => {
    for (const p of PAGES) {
      test(`${p.name} fits, names its controls and clips nothing`, async ({ page }) => {
        await page.setViewportSize({ width, height: width < 760 ? 844 : 900 });
        await mockRenders(page);
        if (p.admin) await signInAsAdmin(page);
        await page.goto(p.path);
        await expect(page.locator(p.ready).first()).toBeVisible();
        await settle(page);
        await check(page, `${p.name} at ${width}px`);
        await shot(page, `page-${p.name}-${width}`);
      });
    }
  });
}
