import { getProfile, renderAuthHeaders } from './api';

const NEEDS_RENDER_KEY =
  'Unauthorized — this instance has an API key set. Enter it under the Install tab.';
const NEEDS_KEY_OR_PASSWORD =
  'Unauthorized — wrong profile password, or this instance needs its API key (Install tab).';

function base(): string {
  if (typeof window !== 'undefined') return process.env.NEXT_PUBLIC_API_BASE_URL ?? '';
  return process.env.NEXT_PUBLIC_API_BASE_URL ?? 'http://localhost:8787';
}

function profilePasswordHeaders(password?: string): Record<string, string> {
  return password ? { 'X-Profile-Password': password } : {};
}

/** One image a source offers for a title (FR-250). */
export interface ArtworkChoice {
  source: 'tmdb' | 'fanart' | 'mediux';
  surface: 'poster' | 'backdrop' | 'logo';
  url: string;
  thumb: string;
  /** Language code; empty is textless. */
  language: string;
  score?: number;
  votes?: number;
  likes?: number;
  width?: number;
  height?: number;
}

export interface TitleArtwork {
  kind: 'movie' | 'series';
  tmdbId: string;
  imdbId?: string;
  title: string;
  year?: number;
  /** The language the title was made in. */
  originalLanguage?: string;
  choices: ArtworkChoice[];
}

/** An image the owner chose for one title, stored on the profile. */
export interface ArtworkPick {
  kind: 'movie' | 'series';
  tmdbId: string;
  imdbId?: string;
  title?: string;
  year?: number;
  surface: 'poster' | 'backdrop' | 'logo';
  source: ArtworkChoice['source'];
  url: string;
  thumb?: string;
  language?: string;
}

export async function fetchArtworkChoices(id: string, kind?: 'movie' | 'series'): Promise<TitleArtwork> {
  const q = new URLSearchParams({ id });
  if (kind) q.set('kind', kind);
  const res = await fetch(`${base()}/api/artwork-choices?${q}`, { headers: renderAuthHeaders() });
  if (res.status === 401) throw new Error(NEEDS_RENDER_KEY);
  if (!res.ok) throw new Error(`artwork lookup failed: ${res.status}`);
  return res.json() as Promise<TitleArtwork>;
}

export interface SavedArtworkPicks {
  artworkPicks?: ArtworkPick[];
  versionToken: string;
  previewToken?: string;
}

/** The title and surface a pick is for. */
export type ArtworkPickKey = Pick<ArtworkPick, 'kind' | 'tmdbId' | 'surface'>;

/** Titles to set or put back to automatic; the profile's other picks stay as they are. */
export interface ArtworkPicksChange {
  set?: ArtworkPick[];
  remove?: ArtworkPickKey[];
}

const SAVE_TIMEOUT_MS = 30_000;

export async function changeArtworkPicks(id: string, change: ArtworkPicksChange, password?: string): Promise<SavedArtworkPicks> {
  const res = await fetch(`${base()}/profile/${encodeURIComponent(id)}/artwork-picks`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json', ...renderAuthHeaders(), ...profilePasswordHeaders(password) },
    body: JSON.stringify(change),
    signal: AbortSignal.timeout(SAVE_TIMEOUT_MS),
  });
  if (res.status === 401) throw new Error(NEEDS_KEY_OR_PASSWORD);
  if (!res.ok) throw new Error((await res.text()) || `saving artwork picks failed: ${res.status}`);
  return res.json() as Promise<SavedArtworkPicks>;
}

/** The picks stored on a profile. */
export async function loadArtworkPicks(id: string, password?: string): Promise<ArtworkPick[]> {
  const p = await getProfile(id, password) as { artworkPicks?: ArtworkPick[] };
  return p.artworkPicks ?? [];
}
