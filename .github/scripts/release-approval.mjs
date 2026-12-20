#!/usr/bin/env node
// Records Ibby's approval to release early on the release pull request. It covers that one version.
//   node release-approval.mjs BRANCH MESSAGE_NUMBER
import { execFileSync } from 'node:child_process';
import { approvalText, releasePr, releaseVersion, tags } from './release-check.mjs';
import { isMessageNumber } from './release-gate.mjs';

const [branch, message] = process.argv.slice(2);
if (!isMessageNumber(message)) throw new Error('the approval has to be the number of one Discord message');
const open = releasePr(branch, 'open');
const last = open || releasePr(branch, 'merged');
const version = releaseVersion(last?.title);
if (!version || tags().includes(`v${version}`)) throw new Error('no release is waiting for an approval');
execFileSync('gh', ['pr', 'comment', String(last.number), '--body', approvalText(version, message.trim())], { stdio: 'inherit' });
console.log(`Recorded the approval for ${version}`);
