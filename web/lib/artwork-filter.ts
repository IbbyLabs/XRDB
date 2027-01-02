import type { ArtworkChoice } from './artwork-picks';

/** A language code, or one of the two fixed views. */
export type LanguageFilter = string;

/** The owner's language plus textless art. */
export const MINE = '*mine';
export const ALL_LANGUAGES = '*all';
/** The filter id for textless art. */
export const NO_TEXT = '*none';

const SAME_LANGUAGE: Record<string, string> = { nb: 'no', nn: 'no', iw: 'he', in: 'id', cn: 'zh', cz: 'cs', ua: 'uk' };

/** "pt" for pt-BR; codes that name one language in two ways become one. */
export function baseLanguage(code: string | undefined): string {
  const base = (code ?? '').trim().toLowerCase().split(/[-_]/)[0];
  if (base === 'xx' || base === '00') return '';
  return SAME_LANGUAGE[base] ?? base;
}

/** The language the owner's artwork is in, or '' when it cannot be told. */
export function ownLanguage(configured: string, original: string | undefined): string {
  return baseLanguage(configured === 'original' ? original : configured);
}

/** Whether the source leaves the language out. MediUX never says if an image is textless. */
export function languageUnknown(c: { source: string; language?: string }): boolean {
  return c.source === 'mediux' && baseLanguage(c.language) === '';
}

export interface LanguageCount { id: string; n: number }

/** Each language in the list with its count, textless first. */
export function languageCounts(choices: readonly ArtworkChoice[]): LanguageCount[] {
  const counts = new Map<string, number>();
  for (const c of choices) {
    if (languageUnknown(c)) continue;
    const id = baseLanguage(c.language) || NO_TEXT;
    counts.set(id, (counts.get(id) ?? 0) + 1);
  }
  return [...counts].map(([id, n]) => ({ id, n }))
    .sort((a, b) => Number(b.id === NO_TEXT) - Number(a.id === NO_TEXT) || b.n - a.n || a.id.localeCompare(b.id));
}

/** The filter in force: the one picked when this list has it, else the owner's language, else all. */
export function activeLanguage(picked: LanguageFilter, own: string, counts: readonly LanguageCount[]): LanguageFilter {
  const has = (id: string) => counts.some(c => c.id === id);
  if (picked === ALL_LANGUAGES || (picked !== MINE && has(picked))) return picked;
  return own !== '' && has(own) ? MINE : ALL_LANGUAGES;
}

/** Whether a choice passes the filter. keep names the images the owner's view always shows. */
export function inLanguage(c: ArtworkChoice, filter: LanguageFilter, own: string, keep: (c: ArtworkChoice) => boolean): boolean {
  if (filter === ALL_LANGUAGES) return true;
  if (languageUnknown(c)) return filter === MINE;
  const id = baseLanguage(c.language) || NO_TEXT;
  if (filter === MINE) return id === own || id === NO_TEXT || keep(c);
  return id === filter;
}
