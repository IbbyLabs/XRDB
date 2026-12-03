import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

// Things kept only for the v4 test week. The list has to stay true, and a
// release run (XRDB_SHIP_CHECK=1) fails until it is empty.

const repo = fileURLToPath(new URL('../../../', import.meta.url));
const { items } = JSON.parse(readFileSync(new URL('../v4/remove-before-ship.json', import.meta.url), 'utf8'));

test('every to-remove-before-ship entry still exists, so the list stays true', () => {
  for (const item of items) {
    for (const p of item.paths) assert.ok(existsSync(repo + p), `${p} is gone; drop "${item.what}" from remove-before-ship.json`);
  }
});

test('nothing is left to remove before ship', { skip: process.env.XRDB_SHIP_CHECK !== '1' && 'set XRDB_SHIP_CHECK=1 for a release run' }, () => {
  assert.deepEqual(items.map(i => i.what), [], 'remove these before v4 ships');
});
