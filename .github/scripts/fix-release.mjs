#!/usr/bin/env node
// Releases chosen fixes on their own, with your own GitHub login. Features waiting on main stay there.
// It runs every test: on a shared machine, put `systemd-run --user --scope -p MemoryMax=4G nice -n 10` in front.
//   node .github/scripts/fix-release.mjs SHA...                 tries the fixes on the last release and runs every test
//   node .github/scripts/fix-release.mjs SHA... --publish       does the same, then releases it and records it on main
//   add --intro 'WORDS' to either for a plain line above the list
//   node .github/scripts/fix-release.mjs --record vX.Y.Z        records a fix release on main, if that step failed
import { execFileSync } from 'node:child_process';
import { mkdtempSync, readFileSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { highestTag, tags } from './release-check.mjs';
import { londonDay } from './release-gate.mjs';
import { addEntry, fixEntry, newestEntry, nextPatch, parseFix } from './release-notes.mjs';

const REPO = 'IbbyLabs/XRDB';
const CHANGELOG = 'CHANGELOG.md';
const MANIFEST = '.release-please-manifest.json';
const CONFIG = 'release-please-config.json';
const VERSION_TAGS = 'refs/tags/v*:refs/tags/v*';

const run = (command, args, options = {}) => execFileSync(command, args, { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024, ...options });
const git = (dir, ...args) => run('git', ['-C', dir, ...args]).trim();

function inWorktree(ref, work) {
  const dir = join(mkdtempSync(join(tmpdir(), 'xrdb-release-')), 'tree');
  git('.', 'worktree', 'add', '--quiet', '--detach', dir, ref);
  try {
    return work(dir);
  } finally {
    git('.', 'worktree', 'remove', '--force', dir);
  }
}

function edit(dir, file, change) {
  const path = join(dir, file);
  writeFileSync(path, change(readFileSync(path, 'utf8')));
}

const asJson = (change) => (text) => `${JSON.stringify(change(JSON.parse(text)), null, 2)}\n`;

function writeVersion(dir, version, entry) {
  edit(dir, CHANGELOG, (text) => addEntry(text, entry));
  edit(dir, MANIFEST, (text) => text.replace(/"\.":\s*"[^"]+"/, `".":"${version}"`));
  run('go', ['run', './cmd/product-context', '-root', '.'], { cwd: dir });
}

function chosen(shas, last) {
  return shas.map((given) => {
    const sha = git('.', 'rev-parse', '--verify', `${given}^{commit}`);
    git('.', 'merge-base', '--is-ancestor', sha, 'origin/main');
    const fix = { sha, subject: git('.', 'log', '-1', '--format=%s', sha) };
    parseFix(fix);
    if (git('.', 'log', '--format=%B', last).includes(`(cherry picked from commit ${sha})`)) throw new Error(`${given} is already released`);
    return fix;
  });
}

// main keeps `last-release-sha` until its next release, because a fix release's own tag is not on main.
function record(tag) {
  const version = tag.slice(1);
  git('.', 'fetch', '--quiet', 'origin', 'main', VERSION_TAGS);
  inWorktree('origin/main', (dir) => {
    if (JSON.parse(readFileSync(join(dir, MANIFEST), 'utf8'))['.'] === version) return console.log(`main already has ${tag}`);
    writeVersion(dir, version, newestEntry(git('.', 'show', `${tag}:${CHANGELOG}`)));
    const onMain = git('.', 'merge-base', 'origin/main', tag);
    edit(dir, CONFIG, asJson((config) => ({ ...config, 'last-release-sha': onMain })));
    git(dir, 'commit', '--quiet', '-am', `chore: record ${version} on main`);
    git(dir, 'push', 'origin', 'HEAD:main');
    console.log(`Recorded ${tag} on main`);
  });
}

function release(shas, publish, intro) {
  git('.', 'fetch', '--quiet', 'origin', 'main', VERSION_TAGS);
  const last = highestTag(tags());
  const version = nextPatch(last);
  const tag = `v${version}`;
  const fixes = chosen(shas, last);
  inWorktree(last, (dir) => {
    for (const { sha } of fixes) git(dir, 'cherry-pick', '-x', sha);
    const entry = fixEntry({ version, previous: last.slice(1), day: londonDay(Date.now()), repo: REPO, commits: fixes, intro });
    writeVersion(dir, version, entry);
    git(dir, 'commit', '--quiet', '-am', `chore: release ${version}`);
    console.log(`${entry}\n\nRunning every test on ${last} with these fixes`);
    run('go', ['test', './...'], { cwd: dir, stdio: 'inherit' });
    if (!publish) return console.log(`\nAll tests pass. Add --publish to release ${tag}`);
    git(dir, 'tag', '--no-sign', tag);
    git(dir, 'push', 'origin', tag);
    run('gh', ['release', 'create', tag, '--repo', REPO, '--verify-tag', '--title', tag, '--notes-file', '-'], { input: entry });
    console.log(`Released ${tag}. The tag starts the image build`);
  });
  if (publish) record(tag);
}

const args = process.argv.slice(2);
const introAt = args.indexOf('--intro');
const intro = introAt < 0 ? '' : args.splice(introAt, 2)[1]?.trim();
if (introAt >= 0 && !intro) throw new Error('--intro needs words');
const publish = args.includes('--publish');
const rest = args.filter((arg) => arg !== '--publish');
if (rest[0] === '--record' && /^v\d+\.\d+\.\d+$/.test(rest[1] || '')) record(rest[1]);
else if (rest.length && rest.every((arg) => /^[0-9a-f]{7,40}$/.test(arg))) release(rest, publish, intro);
else throw new Error('give the fix commits on main, oldest first');
