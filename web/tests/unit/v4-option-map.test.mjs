import { test } from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { OPTION_SECTIONS } from '../../components/v4/option-map.ts';

const web = fileURLToPath(new URL('../../', import.meta.url));

test('the v4 option map matches the v3-to-v4 contract', () => {
  execFileSync(process.execPath, ['scripts/gen-v4-option-map.mjs', '--check'], { cwd: web, stdio: 'pipe' });
});

test('nothing is pending, and every apiOnly entry is a request-level input', () => {
  const allow = JSON.parse(readFileSync(new URL('../v4/parity-allowlist.json', import.meta.url), 'utf8'));
  assert.deepEqual(Object.keys(allow.pending), []);
  for (const id of Object.keys(allow.apiOnly)) assert.equal(OPTION_SECTIONS[id], 'api', id);
});

test('Set by Apps lists exactly the apiOnly entries', async () => {
  const allow = JSON.parse(readFileSync(new URL('../v4/parity-allowlist.json', import.meta.url), 'utf8'));
  const src = readFileSync(new URL('../../components/v4/set-by-apps.tsx', import.meta.url), 'utf8');
  const listed = [...src.matchAll(/id: '(api:[^']+)'/g)].map(m => m[1]).sort();
  assert.deepEqual(listed, Object.keys(allow.apiOnly).sort());
});
