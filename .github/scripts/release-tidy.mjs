#!/usr/bin/env node
// Takes fixes that already went out in a fix release out of the waiting release pull request.
//   node release-tidy.mjs BRANCH
import { execFileSync } from 'node:child_process';
import { readFileSync, writeFileSync } from 'node:fs';
import { highestTag, releasePr, tags } from './release-check.mjs';
import { pickedFrom, withoutReleased } from './release-notes.mjs';

const CONFIG = 'release-please-config.json';
const CHANGELOG = 'CHANGELOG.md';
const run = (command, args, options = {}) => execFileSync(command, args, { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024, ...options }).trim();
const git = (...args) => run('git', args);

const [branch] = process.argv.slice(2);
if (!branch) throw new Error('usage: release-tidy.mjs BRANCH');
const pr = releasePr(branch, 'open');
const since = JSON.parse(git('show', `origin/${branch}:${CONFIG}`))['last-release-sha'];
if (!pr || !since) {
  console.log('No fix release to take out of a waiting release');
} else {
  const released = pickedFrom(git('log', '--format=%B', `${since}..${highestTag(tags())}`));
  const head = `release-please--branches--${branch}`;
  git('fetch', 'origin', head);
  git('switch', '--detach', 'FETCH_HEAD');
  const { 'last-release-sha': _, ...config } = JSON.parse(readFileSync(CONFIG, 'utf8'));
  writeFileSync(CONFIG, `${JSON.stringify(config, null, 2)}\n`);
  writeFileSync(CHANGELOG, withoutReleased(readFileSync(CHANGELOG, 'utf8'), released).text);
  if (git('status', '--porcelain', '--', CONFIG, CHANGELOG)) {
    git('-c', 'user.name=github-actions[bot]', '-c', 'user.email=41898282+github-actions[bot]@users.noreply.github.com', 'commit', '--quiet', '-m', 'chore: leave out fixes that are already released', '--', CONFIG, CHANGELOG);
    git('push', 'origin', `HEAD:${head}`);
  }
  const { text } = withoutReleased(pr.body, released);
  if (text !== pr.body) run('gh', ['pr', 'edit', String(pr.number), '--body-file', '-'], { input: text });
  console.log(`Left out ${released.length} fixes that are already released`);
}
