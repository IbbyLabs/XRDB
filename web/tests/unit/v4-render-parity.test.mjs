import { test } from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import * as types from '../../components/configurator-types.ts';
import { buildPreviewSrc } from '../../components/configurator-state.ts';

// Render parity (the v4 plan's gate b): the preview URL v4 builds must be
// byte-identical to the one v3 built, from origin/main's own code, for the
// built-in templates, the migration fixtures and 20 varied configs.

const web = fileURLToPath(new URL('../../', import.meta.url));
const repo = join(web, '..');
const git = (...args) => execFileSync('git', args, { cwd: repo, encoding: 'utf8', maxBuffer: 32 * 1024 * 1024 });
const BASE = process.env.V4_PARITY_BASE ?? 'origin/main';

function hasBase() {
  try { git('rev-parse', '--verify', `${BASE}^{commit}`); return true; } catch { return false; }
}

/** v3's builder, lifted verbatim from origin/main's configurator client. */
async function loadV3Builder() {
  // The URL helpers v3 called must be the ones loaded here, byte for byte.
  for (const f of ['web/lib/api.ts', 'web/components/configurator-types.ts', 'web/lib/render-key.ts', 'web/lib/admin-key.ts']) {
    assert.equal(readFileSync(join(repo, f), 'utf8'), git('show', `${BASE}:${f}`), `${f} differs from ${BASE}; load its copy instead`);
  }
  const src = git('show', `${BASE}:web/components/configurator-client.tsx`);
  const same = src.match(/function sameConfigValue\([\s\S]*?\n}\n/)?.[0];
  const body = src.match(/const buildSrc = useCallback\(\(type: MediaType, id: string, cfg: ConfigState\) => \{\n([\s\S]*?)\n {2}\}, \[renderKey, loadedProfile\]\);/)?.[1];
  assert.ok(same && body, `could not find v3's buildSrc in ${BASE}`);
  const dir = mkdtempSync(join(tmpdir(), 'xrdb-v3-builder-'));
  const file = join(dir, 'v3-builder.ts');
  writeFileSync(file, [
    `import { renderUrl } from ${JSON.stringify(pathToFileURL(join(web, 'lib/api.ts')).href)};`,
    `import { DEFAULT_CONFIG, ALWAYS_SEND, DEFAULT_MEDIA_ID } from ${JSON.stringify(pathToFileURL(join(web, 'components/configurator-types.ts')).href)};`,
    same,
    'export function v3BuildSrc(type, id, cfg, renderKey, loadedProfile) {',
    body,
    '}',
  ].join('\n'));
  return (await import(pathToFileURL(file).href)).v3BuildSrc;
}

/** The built-in templates, from the Go source they ship in, each on top of a fresh surface. */
function templateConfigs() {
  const go = readFileSync(join(repo, 'internal/templates/templates.go'), 'utf8');
  return [...go.matchAll(/ID:\s+"([^"]+)"[\s\S]*?Config:\s+cfg\(`([\s\S]*?)`\)/g)]
    .map(([, id, raw]) => ({ name: `template ${id}`, cfg: { ...types.DEFAULT_CONFIG, ...JSON.parse(raw) } }));
}

/** The legacy profiles in fixtures/migration, read as v3 reads a flat config. */
function fixtureConfigs() {
  const { profiles } = JSON.parse(readFileSync(join(repo, 'fixtures/migration/sample-legacy-profiles.json'), 'utf8'));
  return profiles.map(p => ({ name: `fixture ${p.name}`, cfg: types.fromStoredConfig(p.config).poster }));
}

// A small seeded generator, so the varied set is the same on every run.
function rng(seed) {
  return () => { seed = (seed * 1664525 + 1013904223) >>> 0; return seed / 2 ** 32; };
}

/** Every option id the configurator offers anywhere, as candidate string values. */
function optionIds() {
  const ids = new Set();
  for (const v of Object.values(types)) {
    if (Array.isArray(v)) for (const o of v) if (o && typeof o.id === 'string') ids.add(o.id);
  }
  return [...ids];
}

/** 20 configs that between them move as many v3 options off their defaults as possible. */
function variedConfigs() {
  const contract = JSON.parse(readFileSync(join(web, 'tests/v4/contract/v3-options.json'), 'utf8'));
  const keys = [...new Set(contract.options.filter(o => o.kind === 'config' && o.key in types.DEFAULT_CONFIG).map(o => o.key))];
  const strings = optionIds();
  const ratings = types.RATING_OPTIONS.map(o => o.id);
  const badges = types.QUALITY_BADGE_OPTIONS.map(o => o.id);
  const next = rng(20261203);
  const pick = list => list[Math.floor(next() * list.length)];
  const some = (list, n) => [...list].sort(() => next() - 0.5).slice(0, n);
  const value = (key, def) => {
    if (typeof def === 'boolean') return !def;
    if (typeof def === 'number') return pick([-40, -1, 0, 1, 2, 5, 25, 50, 75, 100, 150, 300, 1200]);
    if (typeof def === 'string') return /color$/i.test(key) ? pick(['#ff6600', '#123abc', '#ffffff']) : pick(['', ...strings]);
    if (Array.isArray(def)) return key === 'badges' ? some(badges, 3) : key === 'providersAllow' ? ['Netflix', 'Max'] : some(ratings, 1 + Math.floor(next() * 5));
    return key.endsWith('IconUrl') || key === 'ratingProviderOverrides' || key === 'genreFamilyColors'
      ? { [pick(ratings)]: key.endsWith('IconUrl') ? 'https://example.com/i.png' : '#00ff88' }
      : { [pick(ratings)]: pick([0, 2, 50, 120]) };
  };
  const pool = Array.from({ length: 400 }, () => {
    const cfg = { ...types.DEFAULT_CONFIG };
    const moved = some(keys, 10 + Math.floor(next() * 60));
    for (const k of moved) cfg[k] = value(k, types.DEFAULT_CONFIG[k]);
    return { cfg, moved: new Set(moved) };
  });
  const covered = new Set();
  const out = [];
  while (out.length < 20) {
    let best = 0;
    let bestGain = -1;
    pool.forEach((c, i) => {
      const gain = [...c.moved].filter(k => !covered.has(k)).length * 1000 + c.moved.size;
      if (gain > bestGain) { best = i; bestGain = gain; }
    });
    const [chosen] = pool.splice(best, 1);
    chosen.moved.forEach(k => covered.add(k));
    out.push({ name: `varied ${out.length + 1} (${chosen.moved.size} options moved)`, cfg: chosen.cfg });
  }
  return { configs: out, covered: covered.size, of: keys.length };
}

const SURFACES = ['poster', 'backdrop', 'thumbnail', 'logo'];
const CONTEXTS = [
  { id: 'tt0468569', key: '', token: undefined },
  { id: 'tt0944947:2:3', key: 'k3y&x=1', token: 'pkt.signed+token/=' },
  { id: '', key: '', token: 'tok' },
];

test('v4 builds the same render URL as v3, byte for byte', { skip: !hasBase() && `${BASE} is not available` }, async () => {
  const v3 = await loadV3Builder();
  const varied = variedConfigs();
  const all = [...templateConfigs(), ...fixtureConfigs(), ...varied.configs];
  assert.ok(all.length >= 33, `expected the templates, fixtures and 20 varied configs, got ${all.length}`);
  let compared = 0;
  const diffs = [];
  for (const { name, cfg } of all) {
    for (const type of SURFACES) {
      for (const ctx of CONTEXTS) {
        const a = v3(type, ctx.id, cfg, ctx.key, ctx.token ? { previewToken: ctx.token } : null);
        const b = buildPreviewSrc(type, ctx.id, cfg, ctx.key, ctx.token);
        compared++;
        if (a !== b) diffs.push(`${name} ${type} ${ctx.id || '(default id)'}:\n  v3 ${a}\n  v4 ${b}`);
      }
    }
  }
  console.log(`render parity: ${all.length} configs, ${compared} URLs compared, ${diffs.length} differences; varied set moves ${varied.covered} of ${varied.of} config keys`);
  assert.deepEqual(diffs, []);
});
