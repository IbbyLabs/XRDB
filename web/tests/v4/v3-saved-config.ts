import { DEFAULT_CONFIG, type ConfigState, type SurfaceConfigs } from '../../components/configurator-types';

// A config as v3 saves it, with every key moved off its default to a value the
// v3 coercion keeps as-is, so a round trip that drops or rewrites any key shows.

const STRING_MAPS: Record<string, Record<string, string>> = {
  ratingProviderOverrides: { imdb: '#123456' },
  genreFamilyColors: { drama: '#654321' },
  ratingProviderIconUrl: { imdb: 'https://example.com/imdb.png' },
};
const NUMBER_MAPS: Record<string, Record<string, number>> = {
  ratingMinVotesBySource: { imdb: 50, trakt: 0 },
  ratingProviderWeights: { imdb: 2, tmdb: 1 },
  ratingProviderIconScale: { imdb: 120 },
};
const ARRAYS: Record<string, string[]> = {
  ratings: ['rt', 'imdb', 'tmdb'],
  ratingsMovie: ['imdb', 'letterboxd'],
  ratingsSeries: ['tmdb'],
  ratingsAnime: ['mal', 'anilist'],
  badges: ['4k', 'hdr', 'atmos'],
  ringCriticsPriority: ['metacritic', 'rt'],
  ringAudiencePriority: ['tmdb', 'imdb'],
  providersAllow: ['Netflix', 'Max'],
};

function moved(key: string, value: unknown, seed: number): unknown {
  if (key in STRING_MAPS) return STRING_MAPS[key];
  if (key in NUMBER_MAPS) return NUMBER_MAPS[key];
  if (key in ARRAYS) return seed % 2 ? [...ARRAYS[key]].reverse() : ARRAYS[key];
  if (typeof value === 'boolean') return !value;
  if (typeof value === 'number') return value + 3 + seed;
  if (typeof value === 'string') return /color$/i.test(key) ? `#a${seed}b2c3` : `${value || 'v3'}-${seed}`;
  throw new Error(`no moved value for ${key}`);
}

export function v3Surface(seed: number): ConfigState & { futureKey: string } {
  const out: Record<string, unknown> = {};
  for (const [k, v] of Object.entries(DEFAULT_CONFIG)) out[k] = moved(k, v, seed);
  // A key this build does not know, as a newer or older version may have written.
  out.futureKey = `kept-${seed}`;
  return out as unknown as ConfigState & { futureKey: string };
}

export function v3Surfaces(): SurfaceConfigs {
  return { poster: v3Surface(0), backdrop: v3Surface(1), thumbnail: v3Surface(2), logo: v3Surface(3) };
}
