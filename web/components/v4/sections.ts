import { msg } from '@/lib/i18n-msg';
import type { IconName } from './icons';
import { OPTION_SECTIONS, ADDED_OPTIONS } from './option-map';

export type SectionId =
  | 'start' | 'artwork' | 'ratings' | 'scores' | 'badges' | 'streaming'
  | 'info' | 'output' | 'profile' | 'install';

export interface SectionDef {
  id: SectionId;
  title: string;
  /** One line for the sidebar and the phone section list. */
  summary: string;
  /** The intro under the section title. */
  intro: string;
  group: 'start' | 'look' | 'config';
  icon: IconName;
  /** Settings are stored separately for each surface. */
  perSurface: boolean;
  /** Built in v4. The rest still live in the classic configurator. */
  built: boolean;
}

export const SECTIONS: readonly SectionDef[] = [
  { id: 'start', title: msg('Start'), summary: msg('Templates and how it works'),
    intro: msg('Pick a template, watch the preview update live, copy the URL.'),
    group: 'start', icon: 'i-start', perSurface: false, built: true },
  { id: 'artwork', title: msg('Artwork'), summary: msg('Source, language, text and the title logo'),
    intro: msg('Where the image comes from, which language and text it carries, and the title logo on clean art.'),
    group: 'look', icon: 'i-art', perSurface: true, built: true },
  { id: 'ratings', title: msg('Ratings'), summary: msg('Sources, order, presentation and badge style'),
    intro: msg('Which rating sources show, in what order, and how the rating badges look.'),
    group: 'look', icon: 'i-star', perSurface: true, built: false },
  { id: 'scores', title: msg('Scores'), summary: msg('Score bar, colors and the average ring'),
    intro: msg('The score bar, the colors scores take and the average ring.'),
    group: 'look', icon: 'i-ring', perSurface: true, built: false },
  { id: 'badges', title: msg('Badges'), summary: msg('Age, genre, release, trending and more'),
    intro: msg('Every badge drawn on the artwork. Turn one on, place it, then open Fine Tuning to style it.'),
    group: 'look', icon: 'i-badge', perSurface: true, built: true },
  { id: 'streaming', title: msg('Quality and Streaming'), summary: msg('Quality badges and where to watch'),
    intro: msg('Quality badges and the streaming services a title is on.'),
    group: 'look', icon: 'i-tv', perSurface: true, built: false },
  { id: 'info', title: msg('Info and Progress'), summary: msg('Info line and watched progress'),
    intro: msg('The info line under the title and your watched progress from Trakt.'),
    group: 'look', icon: 'i-lines', perSurface: true, built: false },
  { id: 'output', title: msg('Output'), summary: msg('Resolution, format and addon metadata'),
    intro: msg('Image size and format, and what the addon sends with its metadata.'),
    group: 'look', icon: 'i-out', perSurface: true, built: false },
  { id: 'profile', title: msg('Profile'), summary: msg('Sign in, save, keys and export'),
    intro: msg('Save this config under a username, sign in to one you made, and manage your own API keys.'),
    group: 'config', icon: 'i-user', perSurface: false, built: false },
  { id: 'install', title: msg('Install'), summary: msg('AIOMetadata, Stremio and manual links'),
    intro: msg('Use this config in AIOMetadata, Stremio or anywhere that takes an artwork URL.'),
    group: 'config', icon: 'i-install', perSurface: false, built: true },
];

export const SECTION_GROUPS = [
  { id: 'start', label: msg('Start') },
  { id: 'look', label: msg('The Look') },
  { id: 'config', label: msg('This Config') },
] as const;

export function isSectionId(v: unknown): v is SectionId {
  return typeof v === 'string' && SECTIONS.some(s => s.id === v);
}

const added = new Set(ADDED_OPTIONS);

/** How many v3 options each section holds, from the v3-to-v4 contract. */
export const SECTION_COUNTS: Record<SectionId, number> = Object.fromEntries(
  SECTIONS.map(s => [s.id, Object.entries(OPTION_SECTIONS)
    .filter(([id, sec]) => sec === s.id && !added.has(id)).length]),
) as Record<SectionId, number>;
