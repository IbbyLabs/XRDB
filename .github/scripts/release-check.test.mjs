import assert from 'node:assert/strict';
import { test } from 'node:test';
import { approvalText, highestTag, isApproved, releaseVersion } from './release-check.mjs';

const LINK = 'https://discord.com/channels/123456789012345678/123456789012345678/123456789012345678';
const bot = (body) => ({ author: { login: 'github-actions' }, body });

test('an approval covers its own version only, and only from this workflow', () => {
  const comments = [bot(approvalText('4.3.0', LINK))];
  assert.ok(isApproved(comments, '4.3.0'));
  assert.ok(!isApproved(comments, '4.4.0'));
  assert.ok(!isApproved([{ author: { login: 'someone' }, body: approvalText('4.3.0', LINK) }], '4.3.0'));
  assert.ok(!isApproved([bot(approvalText('4.3.0', 'yes'))], '4.3.0'));
  assert.ok(!isApproved([], '4.3.0'));
});

test('the version is read from the pull request title', () => {
  assert.equal(releaseVersion('chore(main): release 4.3.0'), '4.3.0');
  assert.equal(releaseVersion('chore(fix-release/v4.2.1): release 4.2.1'), '4.2.1');
  assert.equal(releaseVersion('feat: release 4.3.0'), null);
});

test('the highest version wins, by number', () => {
  assert.equal(highestTag(['v4.9.0', 'v4.10.0', 'v4.2.1', 'v5.0.0-rc.1', '']), 'v4.10.0');
  assert.equal(highestTag([]), null);
});
