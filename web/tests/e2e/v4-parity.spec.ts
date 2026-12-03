import { test, expect, chromium } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { SECTION_IDS, fieldsOnPage, mockRenders, openSection } from './v4-helpers';

// Every v3 option must have a v4 control carrying data-field="<v3 id>", or an
// entry in the allowlist saying why not yet. The allowlist has to shrink to
// zero by the end of v4; an entry for an option that now has a control fails.

interface Option { id: string; kind: string }
const contract = (name: string) => join(__dirname, '..', 'v4', 'contract', name);
const OPTIONS = (JSON.parse(readFileSync(contract('v3-options.json'), 'utf8')) as { options: Option[] }).options;
const ALLOW = JSON.parse(readFileSync(join(__dirname, '..', 'v4', 'parity-allowlist.json'), 'utf8')) as Record<string, Record<string, string>>;
const BUCKETS = ['pending', 'awaitingDecision', 'requestLevel'] as const;

test('every v3 option has a v4 control or an allowlist entry', async ({ page, baseURL }) => {
  test.setTimeout(180_000);
  const found = new Set<string>();
  const collect = async () => { for (const f of await fieldsOnPage(page)) found.add(f); };

  await page.addInitScript(() => { try { localStorage.setItem('xrdb-fine-tuning', '1'); } catch { /* blocked */ } });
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

  // The public-instance note only shows on the canonical host.
  const port = new URL(baseURL ?? 'http://127.0.0.1:3002').port;
  const browser = await chromium.launch({ args: ['--host-resolver-rules=MAP extendedratings.com 127.0.0.1'] });
  try {
    const canonical = await browser.newPage();
    await canonical.goto(`http://extendedratings.com:${port}/configurator?s=install`);
    await expect(canonical.locator('[data-field="info:publicInstance"]')).toBeVisible();
    for (const f of await fieldsOnPage(canonical)) found.add(f);
  } finally {
    await browser.close();
  }

  const ids = new Set(OPTIONS.map(o => o.id));
  const typos = [...found].filter(f => !ids.has(f) && !f.includes('.'));
  expect(typos, 'data-field values that name no v3 option').toEqual([]);

  const allowed = new Map<string, string>();
  for (const b of BUCKETS) for (const id of Object.keys(ALLOW[b] ?? {})) {
    expect(allowed.has(id), `${id} is in two allowlist buckets`).toBe(false);
    allowed.set(id, b);
  }
  const unknown = [...allowed.keys()].filter(id => !ids.has(id));
  expect(unknown, 'allowlist entries that name no v3 option').toEqual([]);

  const missing = OPTIONS.filter(o => !found.has(o.id) && !allowed.has(o.id)).map(o => o.id);
  expect(missing, 'v3 options with no v4 control and no allowlist entry').toEqual([]);
  const stale = [...allowed.keys()].filter(id => found.has(id));
  expect(stale, 'allowlisted options that now have a control; remove them from the allowlist').toEqual([]);

  const sizes = Object.fromEntries(BUCKETS.map(b => [b, Object.keys(ALLOW[b] ?? {}).length]));
  test.info().annotations.push({
    type: 'parity',
    description: `${OPTIONS.length - allowed.size} of ${OPTIONS.length} options have a v4 control; allowlist ${allowed.size} (${JSON.stringify(sizes)})`,
  });
  console.log(`v4 parity: ${OPTIONS.length - allowed.size}/${OPTIONS.length} built, allowlist ${allowed.size} ${JSON.stringify(sizes)}`);
});
