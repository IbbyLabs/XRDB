// The newest entry of a changelog, or of a release pull request's description, which has only one.

const SECTIONS = { fix: 'Fixed', perf: 'Performance' };
const FIX = /^(fix|perf)(?:\(([^)]*)\))?: (.+)$/;

export function nextPatch(version) {
  const [, major, minor, patch] = /^v?(\d+)\.(\d+)\.(\d+)$/.exec(version) || [];
  if (patch === undefined) throw new Error(`not a version: ${version}`);
  return `${major}.${minor}.${Number(patch) + 1}`;
}

export function parseFix({ sha, subject }) {
  const [, type, scope, text] = FIX.exec(subject) || [];
  if (!type) throw new Error(`not a fix: ${subject}`);
  return { sha, type, scope, text };
}

// commits are { sha, subject }, in the order they were made. intro is an optional line under the heading.
export function fixEntry({ version, previous, day, repo, commits, intro = '' }) {
  const url = `https://github.com/${repo}`;
  const fixes = commits.map(parseFix);
  const line = ({ sha, scope, text }) => `* ${scope ? `**${scope}:** ` : ''}${text} ([${sha.slice(0, 7)}](${url}/commit/${sha}))`;
  const sections = Object.entries(SECTIONS).map(([type, heading]) => [heading, fixes.filter((fix) => fix.type === type)]).filter(([, found]) => found.length);
  return [`## [${version}](${url}/compare/v${previous}...v${version}) (${day})`, ...(intro ? [intro] : []), ...sections.map(([heading, found]) => `\n### ${heading}\n\n${found.map(line).join('\n')}`)].join('\n\n').replace(/\n{4,}/g, '\n\n\n');
}

const entryStart = (text) => text.search(/^## \[/m);

function entryRange(text) {
  const start = entryStart(text);
  if (start < 0) throw new Error('no release entry found');
  const next = text.slice(start + 1).search(/^(?:## \[|---$)/m);
  return [start, next < 0 ? text.length : start + 1 + next];
}

export function addEntry(changelog, entry) {
  const at = entryStart(changelog);
  if (at < 0) throw new Error('the changelog has no entries');
  return `${changelog.slice(0, at)}${entry}\n\n${changelog.slice(at)}`;
}

export function newestEntry(changelog) {
  const [start, end] = entryRange(changelog);
  return changelog.slice(start, end).trim();
}

// The original commits a release branch was made from, read from its commit messages.
export const pickedFrom = (messages) => [...messages.matchAll(/\(cherry picked from commit ([0-9a-f]{40})\)/g)].map(([, sha]) => sha);

const CHANGE = /^\* /m;

export const hasChanges = (text) => CHANGE.test(text.slice(...entryRange(text)));

// { text, empty }: the newest entry without the changes in `released`, and whether that leaves it with none.
export function withoutReleased(text, released) {
  const [start, end] = entryRange(text);
  const entry = text.slice(start, end);
  const kept = entry.split('\n').filter((line) => !(line.startsWith('* ') && released.some((sha) => line.includes(`/commit/${sha})`)))).join('\n');
  if (kept === entry) return { text, empty: !CHANGE.test(entry) };
  const tidy = kept.replace(/^### [^\n]+\n+(?=### |$(?![\s\S]))/gm, '').replace(/\n{4,}/g, '\n\n\n');
  return { text: text.slice(0, start) + tidy + text.slice(end), empty: !CHANGE.test(tidy) };
}
