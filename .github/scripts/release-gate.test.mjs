import assert from 'node:assert/strict';
import { test } from 'node:test';
import { isApprovalLink, isFeatureRelease, isReleaseDay, nextReleaseDay, releaseGate } from './release-gate.mjs';

const at = (iso) => Date.parse(iso);

test('release days are every second Saturday from 2 January 2027', () => {
  for (const day of ['2027-01-02', '2027-01-16', '2027-01-30', '2027-04-10']) assert.ok(isReleaseDay(at(`${day}T12:00:00Z`)), day);
  for (const day of ['2026-12-19', '2027-01-01', '2027-01-03', '2027-01-09', '2027-01-17']) assert.ok(!isReleaseDay(at(`${day}T12:00:00Z`)), day);
});

test('the day is the one in London, clocks forward included', () => {
  assert.ok(isReleaseDay(at('2027-04-09T23:30:00Z')));
  assert.ok(!isReleaseDay(at('2027-04-10T23:30:00Z')));
});

test('a feature waits, a fix does not', () => {
  const nowMs = at('2026-12-21T12:00:00Z');
  assert.match(releaseGate({ version: '4.3.0', previous: '4.2.0', nowMs }).why, /waits for Saturday 2027-01-02/);
  assert.equal(releaseGate({ version: '4.3.0', previous: '4.2.0', nowMs }).allowed, false);
  assert.equal(releaseGate({ version: '5.0.0', previous: '4.2.0', nowMs }).allowed, false);
  assert.equal(releaseGate({ version: '4.2.1', previous: '4.2.0', nowMs }).allowed, true);
  assert.equal(releaseGate({ version: '4.3.0', previous: 'v4.2.1', nowMs: at('2027-01-02T09:00:00Z') }).allowed, true);
  assert.equal(releaseGate({ version: '4.3.0', previous: '4.2.0', approved: true, nowMs }).allowed, true);
});

test('the next release day is today on a release day', () => {
  assert.equal(nextReleaseDay(at('2027-01-02T12:00:00Z')), '2027-01-02');
  assert.equal(nextReleaseDay(at('2027-01-03T12:00:00Z')), '2027-01-16');
});

test('an unreadable version stops the release', () => {
  assert.throws(() => isFeatureRelease('', '4.2.0'));
  assert.throws(() => isFeatureRelease('4.3', '4.2.0'));
});

test('an approval is a link to one Discord message', () => {
  assert.ok(isApprovalLink('https://discord.com/channels/123456789012345678/123456789012345678/123456789012345678'));
  for (const link of ['', 'yes', 'https://discord.com/channels/1/2/3', 'https://example.com/channels/123456789012345678/123456789012345678/123456789012345678']) assert.ok(!isApprovalLink(link), link);
});
