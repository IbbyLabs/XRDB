#!/usr/bin/env node
// Applies the release gate to the release pull request of a branch.
//   node release-check.mjs merged BRANCH     fails when a merged release has to wait
//   node release-check.mjs waiting BRANCH    makes the open pull request a draft, or ready on its day
import { execFileSync } from 'node:child_process';
import { pathToFileURL } from 'node:url';
import { isMessageNumber, releaseGate } from './release-gate.mjs';
import { hasChanges } from './release-notes.mjs';

const BOT = 'github-actions';
const run = (command, args) => execFileSync(command, args, { encoding: 'utf8' }).trim();
const gh = (...args) => run('gh', args);

export const approvalText = (version, number) => `Ibby approved releasing ${version} early, in message ${number}`;

// comments are GitHub's, as { author: { login }, body }. Only this workflow's own comment for this exact version counts.
export function isApproved(comments, version) {
  const start = approvalText(version, '');
  return comments.some(({ author, body }) => author?.login === BOT && body.startsWith(start) && isMessageNumber(body.slice(start.length)));
}

// "4.3.0" from "chore(main): release 4.3.0", or null.
export const releaseVersion = (title) => /^chore(?:\([^)]*\))?: release (\d+\.\d+\.\d+)$/.exec(String(title || '').trim())?.[1] || null;

export const highestTag = (tags) => tags.filter((tag) => /^v\d+\.\d+\.\d+$/.test(tag)).sort((a, b) => a.localeCompare(b, 'en', { numeric: true })).at(-1) || null;

export const tags = () => run('git', ['tag', '--list', 'v*']).split('\n');

/** The newest pull request from this repository; a fork can use the same branch name. */
export const ownPr = (found) => found.find((pr) => !pr.isCrossRepository) || null;

export function releasePr(branch, state) {
  const found = JSON.parse(gh('pr', 'list', '--head', `release-please--branches--${branch}`, '--base', branch, '--state', state, '--limit', '100', '--json', 'number,title,body,isDraft,comments,isCrossRepository'));
  return ownPr(found);
}

function merged(branch) {
  const manifest = JSON.parse(run('git', ['show', `origin/${branch}:.release-please-manifest.json`]));
  const version = manifest['.'];
  if (tags().includes(`v${version}`)) return console.log(`v${version} is already released`);
  const approved = isApproved(releasePr(branch, 'merged')?.comments || [], version);
  const { allowed, why } = releaseGate({ version, previous: highestTag(tags()), approved });
  console.log(allowed ? why : `::error::${why}`);
  if (!allowed) process.exitCode = 1;
}

function waiting(branch) {
  const pr = releasePr(branch, 'open');
  if (!pr) return console.log('No release is waiting');
  const version = releaseVersion(pr.title);
  if (!version) throw new Error(`cannot read a version from "${pr.title}"`);
  if (tags().includes(`v${version}`)) throw new Error(`v${version} is already released; run fix-release.mjs --record v${version} to record it on ${branch}`);
  const { allowed, why } = hasChanges(pr.body)
    ? releaseGate({ version, previous: highestTag(tags()), approved: isApproved(pr.comments, version) })
    : { allowed: false, why: 'every change here is already released' };
  console.log(why);
  if (allowed && pr.isDraft) gh('pr', 'ready', String(pr.number));
  if (!allowed && !pr.isDraft) gh('pr', 'ready', String(pr.number), '--undo');
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [mode, branch] = process.argv.slice(2);
  if (!branch || !['merged', 'waiting'].includes(mode)) throw new Error('usage: release-check.mjs merged|waiting BRANCH');
  (mode === 'merged' ? merged : waiting)(branch);
}
