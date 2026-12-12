import { test } from 'node:test';
import assert from 'node:assert/strict';
import { DEFAULT_CONFIG } from '../../components/configurator-types.ts';
import { configWithTemplate } from '../../components/template-config.ts';

const cinematic = { id: 'cinematic', config: { backdropAsPoster: true, logoWidth: 72, ratingPresentation: 'minimal', ratings: ['imdb'], badges: [] } };
const critics = { id: 'critics', config: { ratings: ['rt', 'imdb'], ageRating: true, badges: [] } };
const library = { id: 'library', config: { badgeStyle: 'stacked', badges: ['4k', 'hdr'] } };
const all = [cinematic, critics, library];

test('a template looks the same whichever one came before it', () => {
  const direct = configWithTemplate({ ...DEFAULT_CONFIG }, critics, all);
  for (const first of [cinematic, library]) {
    const after = configWithTemplate(configWithTemplate({ ...DEFAULT_CONFIG }, first, all), critics, all);
    assert.deepEqual(after, direct, `after ${first.id}`);
  }
});

test('values the user set themselves stay', () => {
  const mine = { ...DEFAULT_CONFIG, logoWidth: 55, badgeStyle: 'glass', language: 'fr' };
  const out = configWithTemplate(mine, critics, all);
  assert.equal(out.logoWidth, 55);
  assert.equal(out.badgeStyle, 'glass');
  assert.equal(out.language, 'fr');
});
