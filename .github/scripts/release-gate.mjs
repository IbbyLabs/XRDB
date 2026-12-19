#!/usr/bin/env node
// Decides whether a version may be released now. Fixes go out any day; features only on a release Saturday, or with Ibby's written yes.
//   node release-gate.mjs VERSION PREVIOUS [--approved]     exits 1 when the release has to wait
import { pathToFileURL } from 'node:url';

export const FIRST_RELEASE_DAY = '2027-01-02';
const EVERY_DAYS = 14;
const DAY_MS = 86_400_000;
const APPROVAL = /^https:\/\/(?:\w+\.)?discord\.com\/channels\/\d{17,20}\/\d{17,20}\/\d{17,20}$/;

export const londonDay = (nowMs) => new Date(nowMs).toLocaleDateString('en-CA', { timeZone: 'Europe/London' });

const daysFromFirst = (day) => Math.round((Date.parse(`${day}T00:00:00Z`) - Date.parse(`${FIRST_RELEASE_DAY}T00:00:00Z`)) / DAY_MS);

export function isReleaseDay(nowMs) {
  const days = daysFromFirst(londonDay(nowMs));
  return days >= 0 && days % EVERY_DAYS === 0;
}

export function nextReleaseDay(nowMs) {
  const days = daysFromFirst(londonDay(nowMs));
  const ahead = days <= 0 ? 0 : Math.ceil(days / EVERY_DAYS) * EVERY_DAYS;
  return new Date(Date.parse(`${FIRST_RELEASE_DAY}T00:00:00Z`) + ahead * DAY_MS).toISOString().slice(0, 10);
}

export const isApprovalLink = (link) => APPROVAL.test(String(link || '').trim());

const parts = (version) => {
  const found = /^v?(\d+)\.(\d+)\.(\d+)$/.exec(String(version || '').trim());
  if (!found) throw new Error(`not a version: ${version}`);
  return found.slice(1).map(Number);
};

export function isFeatureRelease(version, previous) {
  const [major, minor] = parts(version);
  const [oldMajor, oldMinor] = parts(previous);
  return major !== oldMajor || minor !== oldMinor;
}

// { allowed, why }
export function releaseGate({ version, previous, approved = false, nowMs = Date.now() }) {
  if (!isFeatureRelease(version, previous)) return { allowed: true, why: `${version} is a fix release` };
  if (isReleaseDay(nowMs)) return { allowed: true, why: 'today is a release Saturday' };
  if (approved) return { allowed: true, why: 'Ibby approved this release early' };
  return { allowed: false, why: `${version} has new features, so it waits for Saturday ${nextReleaseDay(nowMs)}, unless Ibby approves it in words` };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [version, previous, flag] = process.argv.slice(2);
  const { allowed, why } = releaseGate({ version, previous, approved: flag === '--approved' });
  console.log(why);
  process.exitCode = allowed ? 0 : 1;
}
