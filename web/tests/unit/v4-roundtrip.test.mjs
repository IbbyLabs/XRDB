import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fromStoredConfig, toStoredConfig, encodeShare, decodeShare } from '../../components/configurator-types.ts';
import { v3Surfaces } from '../v4/v3-saved-config.ts';

// v4 reads and writes configs through the same functions as v3, so a config v3
// saved must come back out with every key it had, unchanged.

const SURFACES = ['poster', 'backdrop', 'thumbnail', 'logo'];

function assertEveryKeyKept(saved, written) {
  for (const s of SURFACES) {
    for (const [key, value] of Object.entries(saved.surfaces[s])) {
      assert.deepEqual(written.surfaces[s][key], value, `${s}.${key} changed`);
    }
  }
}

test('a v3-saved profile config re-serialises with every key unchanged', () => {
  const saved = JSON.parse(JSON.stringify(toStoredConfig(v3Surfaces())));
  const written = JSON.parse(JSON.stringify(toStoredConfig(fromStoredConfig(saved))));
  assert.equal(written.v, saved.v);
  assertEveryKeyKept(saved, written);
});

test('a v3 share link round-trips every key', () => {
  const cfgs = v3Surfaces();
  const back = decodeShare(encodeShare({ t: 'backdrop', id: 'tt0468569', title: 'The Dark Knight (2008)', cfgs }));
  assert.ok(back);
  assert.equal(back.t, 'backdrop');
  assertEveryKeyKept({ surfaces: cfgs }, { surfaces: back.cfgs });
});

test('a legacy flat v3 config applies to every surface without losing keys', () => {
  const flat = v3Surfaces().poster;
  const out = fromStoredConfig(JSON.parse(JSON.stringify(flat)));
  for (const s of SURFACES) for (const [k, v] of Object.entries(flat)) assert.deepEqual(out[s][k], v, `${s}.${k}`);
});
