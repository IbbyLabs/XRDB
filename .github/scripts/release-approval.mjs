#!/usr/bin/env node
// Records Ibby's approval to release early on the release pull request. It covers that one version.
//   node release-approval.mjs BRANCH LINK
import { execFileSync } from 'node:child_process';
import { approvalText, releasePr, releaseVersion, tags } from './release-check.mjs';
import { isApprovalLink } from './release-gate.mjs';

const [branch, link] = process.argv.slice(2);
if (!isApprovalLink(link)) throw new Error('the approval has to be a link to one Discord message');
const open = releasePr(branch, 'open');
const last = open || releasePr(branch, 'merged');
const version = releaseVersion(last?.title);
if (!version || tags().includes(`v${version}`)) throw new Error('no release is waiting for an approval');
execFileSync('gh', ['pr', 'comment', String(last.number), '--body', approvalText(version, link.trim())], { stdio: 'inherit' });
console.log(`Recorded the approval for ${version}`);
