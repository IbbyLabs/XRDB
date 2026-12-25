import assert from 'node:assert/strict';
import { test } from 'node:test';
import { addEntry, fixEntry, newestEntry, nextPatch, pickedFrom, withoutReleased } from './release-notes.mjs';

const A = 'a'.repeat(40);
const B = 'b'.repeat(40);
const repo = 'IbbyLabs/XRDB';
const bullet = (sha) => `* **web:** a change ([${sha.slice(0, 7)}](https://github.com/${repo}/commit/${sha}))`;
const entry = (version, added, fixed) => `## [${version}](https://x) (2027-01-02)\n\n${added.length ? `\n### Added\n\n${added.map(bullet).join('\n')}\n\n` : ''}${fixed.length ? `\n### Fixed\n\n${fixed.map(bullet).join('\n')}\n` : ''}`;

test('a fix release raises the last number only', () => {
  assert.equal(nextPatch('v4.2.9'), '4.2.10');
  assert.throws(() => nextPatch('v4.2'));
});

test('the entry lists each fix by its commit on main, in the usual layout', () => {
  const text = fixEntry({ version: '4.2.1', previous: '4.2.0', day: '2026-12-21', repo, commits: [{ sha: A, subject: 'fix(web): stop the menu closing (BUG-9)' }, { sha: B, subject: 'perf: draw faster' }] });
  assert.equal(text, `## [4.2.1](https://github.com/${repo}/compare/v4.2.0...v4.2.1) (2026-12-21)\n\n\n### Fixed\n\n* **web:** stop the menu closing (BUG-9) ([aaaaaaa](https://github.com/${repo}/commit/${A}))\n\n\n### Performance\n\n* draw faster ([bbbbbbb](https://github.com/${repo}/commit/${B}))`);
  assert.throws(() => fixEntry({ version: '4.2.1', previous: '4.2.0', day: '', repo, commits: [{ sha: A, subject: 'feat: new' }] }), /not a fix/);
});

test('a plain line can go under the heading', () => {
  const text = fixEntry({ version: '4.2.1', previous: '4.2.0', day: '2026-12-21', repo, commits: [{ sha: A, subject: 'fix: one' }], intro: 'Please update.' });
  assert.match(text, /\(2026-12-21\)\n\nPlease update\.\n\n\n### Fixed\n\n\* one /);
  assert.match(newestEntry(addEntry('# Changelog\n\n## [4.2.0](x) (d)\n', text)), /Please update\./);
});

test('a new entry goes above the older ones', () => {
  assert.equal(addEntry('# Changelog\n\n## [4.2.0](x) (d)\n', '## [4.2.1](x) (d)'), '# Changelog\n\n## [4.2.1](x) (d)\n\n## [4.2.0](x) (d)\n');
});

test('original commits are read from the release branch', () => {
  assert.deepEqual(pickedFrom(`fix: one\n\n(cherry picked from commit ${A})\n\nfix: two\n\n(cherry picked from commit ${B})`), [A, B]);
});

test('a released fix leaves the next entry and stays in its own', () => {
  const changelog = `# Changelog\n\n${entry('4.3.0', [B], [A])}\n${entry('4.2.1', [], [A])}`;
  const { text, empty } = withoutReleased(changelog, [A]);
  assert.equal(empty, false);
  assert.equal(text.split(`/commit/${A}`).length, 2);
  assert.ok(text.indexOf('## [4.2.1]') < text.indexOf(`/commit/${A}`));
  assert.equal(text.split('### Fixed').length, 2);
  assert.ok(text.includes(`/commit/${B}`));
});

test('an entry with only released fixes is empty, and the description keeps its footer', () => {
  const { text, empty } = withoutReleased(`:robot: made\n---\n\n\n${entry('4.2.2', [], [A])}\n---\nThis PR was generated`, [A]);
  assert.ok(empty);
  assert.ok(text.endsWith('---\nThis PR was generated'));
  assert.ok(!text.includes('### Fixed'));
});

test('nothing changes when nothing in it was released', () => {
  const body = entry('4.3.0', [B], []);
  assert.deepEqual(withoutReleased(body, [A]), { text: body, empty: false });
});
