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

test('every allowlisted option sits in an unbuilt section or is a request-level input', () => {
  const allow = JSON.parse(readFileSync(new URL('../v4/parity-allowlist.json', import.meta.url), 'utf8'));
  const unbuilt = new Set(['ratings', 'scores', 'streaming', 'info', 'output', 'profile']);
  for (const [id, section] of Object.entries(allow.pending)) {
    assert.equal(OPTION_SECTIONS[id], section, `${id} is filed under ${section}`);
    assert.ok(unbuilt.has(section), `${id} sits in ${section}, which is built`);
  }
  for (const id of Object.keys(allow.requestLevel)) assert.equal(OPTION_SECTIONS[id], 'api', id);
});
