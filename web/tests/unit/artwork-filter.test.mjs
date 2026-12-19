import { test } from 'node:test';
import assert from 'node:assert/strict';
import {
  ALL_LANGUAGES, MINE, NO_TEXT, activeLanguage, baseLanguage, inLanguage, languageCounts, ownLanguage,
} from '../../lib/artwork-filter.ts';

const art = (language, url = language) => ({ source: 'tmdb', surface: 'poster', url, thumb: '', language });
const list = [art('en', 'a'), art('en', 'b'), art('', 'c'), art('hu'), art('ko'), art('pt-BR')];
const none = () => false;
const urls = (filter, own, keep = none) => list.filter(c => inLanguage(c, filter, own, keep)).map(c => c.url);

test('regional and duplicate codes count as one language', () => {
  assert.equal(baseLanguage('pt-BR'), 'pt');
  assert.equal(baseLanguage('nb'), 'no');
  assert.equal(baseLanguage('cn'), 'zh');
  assert.equal(baseLanguage('xx'), '');
  assert.equal(baseLanguage(undefined), '');
});

test('"original" follows the title and a region is dropped', () => {
  assert.equal(ownLanguage('original', 'ko'), 'ko');
  assert.equal(ownLanguage('original', undefined), '');
  assert.equal(ownLanguage('en-GB', 'ko'), 'en');
});

test('languages are listed textless first, then by count', () => {
  assert.deepEqual(languageCounts(list).map(c => `${c.id}:${c.n}`), [`${NO_TEXT}:1`, 'en:2', 'hu:1', 'ko:1', 'pt:1']);
});

test("the picker opens on the owner's language and textless art", () => {
  assert.equal(activeLanguage(MINE, 'en', languageCounts(list)), MINE);
  assert.deepEqual(urls(MINE, 'en'), ['a', 'b', 'c']);
});

test('the automatic image stays in view whatever its language', () => {
  assert.deepEqual(urls(MINE, 'en', c => c.url === 'ko'), ['a', 'b', 'c', 'ko']);
  assert.deepEqual(urls('hu', 'en', c => c.url === 'ko'), ['hu']);
});

test("a title with nothing in the owner's language shows every language", () => {
  assert.equal(activeLanguage(MINE, 'fr', languageCounts(list)), ALL_LANGUAGES);
  assert.equal(activeLanguage(MINE, '', languageCounts(list)), ALL_LANGUAGES);
  assert.equal(urls(ALL_LANGUAGES, 'fr').length, list.length);
});

test('a picked language this list lacks falls back to the default view', () => {
  assert.equal(activeLanguage('de', 'en', languageCounts(list)), MINE);
  assert.equal(activeLanguage('hu', 'en', languageCounts(list)), 'hu');
  assert.equal(activeLanguage(ALL_LANGUAGES, 'en', languageCounts(list)), ALL_LANGUAGES);
});

test('regional art shows under its language', () => {
  assert.deepEqual(urls('pt', 'en'), ['pt-BR']);
  assert.deepEqual(urls(NO_TEXT, 'en'), ['c']);
});
