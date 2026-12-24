import type { MediaType } from '@/lib/api';
import { msg } from '@/lib/i18n-msg';

export type { MediaType } from '@/lib/api';

// ── Option arrays ─────────────────────────────────────────────────────────────

export const MEDIA_TYPES: { id: MediaType; label: string; aspect: string }[] = [
  { id: 'poster',    label: msg('Poster'),    aspect: '2/3'  },
  { id: 'backdrop',  label: msg('Backdrop'),  aspect: '16/9' },
  { id: 'thumbnail', label: msg('Thumbnail'), aspect: '16/9' },
  { id: 'logo',      label: msg('Logo'),      aspect: '4/1'  },
];

export const ARTWORK_OPTIONS = [
  { id: 'tmdb',     label: 'TMDB',      desc: msg('The Movie Database — broad, reliable poster coverage') },
  { id: 'fanart',   label: 'Fanart.tv', desc: msg('Fanart.tv — high-resolution, often textless artwork') },
  { id: 'cinemeta', label: 'Cinemeta',  desc: msg("Stremio's Cinemeta catalogue artwork") },
  { id: 'omdb',     label: 'OMDb',      desc: msg('OMDb poster art; posters only, and needs an OMDb API key') },
  { id: 'random',   label: msg('Random'),    desc: msg('Pick a different source on each render') },
] as const;

export const SIZE_OPTIONS = [
  { id: 'small',  label: msg('Small')  },
  { id: 'normal', label: msg('Normal') },
  { id: 'large',  label: msg('Large')  },
  { id: '4k',     label: msg('Largest') },
] as const;

export const OUTPUT_FORMAT_OPTIONS = [
  { id: '',     label: msg('Auto') },
  { id: 'jpeg', label: 'JPEG' },
  { id: 'png',  label: 'PNG'  },
] as const;

export const TOP_RATED_STYLE_OPTIONS = [
  { id: '',       label: msg('Default') },
  { id: 'glass',  label: msg('Glass')   },
  { id: 'square', label: msg('Square')  },
  { id: 'plain',  label: msg('Plain')   },
  { id: 'tile',   label: msg('Tile')    },
  { id: 'silver', label: msg('Silver')  },
] as const;

export const TEXT_PREF_OPTIONS = [
  { id: 'original',    label: msg('Original'),    desc: msg('The poster as-is, including its title text') },
  { id: 'clean',       label: msg('Clean'),       desc: msg('Prefer artwork with minimal text') },
  { id: 'textless',    label: msg('Textless'),    desc: msg('Prefer artwork with no title text at all') },
  { id: 'alternative', label: msg('Alternative'), desc: msg('An alternate poster where one is available') },
  { id: 'random',      label: msg('Random'),      desc: msg('A different pick on each render') },
] as const;

// 'original' resolves per title from the language it was made in, so Seven
// Samurai renders Japanese art and The Matrix renders English from one setting.
export const ORIGINAL_LANGUAGE = 'original';

export const LANG_OPTIONS: { id: string; label: string }[] = [
  { id: ORIGINAL_LANGUAGE, label: msg("Original (the title's own)") },
  { id: 'en', label: msg('English')    },
  { id: 'ar', label: msg('Arabic')     },
  { id: 'bg', label: msg('Bulgarian')  },
  { id: 'cs', label: msg('Czech')      },
  { id: 'da', label: msg('Danish')     },
  { id: 'nl', label: msg('Dutch')      },
  { id: 'fi', label: msg('Finnish')    },
  { id: 'fr', label: msg('French')     },
  { id: 'de', label: msg('German')     },
  { id: 'el', label: msg('Greek')      },
  { id: 'he', label: msg('Hebrew')     },
  { id: 'hi', label: msg('Hindi')      },
  { id: 'hu', label: msg('Hungarian')  },
  { id: 'id', label: msg('Indonesian') },
  { id: 'it', label: msg('Italian')    },
  { id: 'ja', label: msg('Japanese')   },
  { id: 'ko', label: msg('Korean')     },
  { id: 'no', label: msg('Norwegian')  },
  { id: 'fa', label: msg('Persian')    },
  { id: 'pl', label: msg('Polish')     },
  { id: 'pt', label: msg('Portuguese') },
  { id: 'ro', label: msg('Romanian')   },
  { id: 'ru', label: msg('Russian')    },
  { id: 'zh', label: msg('Chinese')    },
  { id: 'es', label: msg('Spanish')    },
  { id: 'sv', label: msg('Swedish')    },
  { id: 'ta', label: msg('Tamil')      },
  { id: 'te', label: msg('Telugu')     },
  { id: 'th', label: msg('Thai')       },
  { id: 'tr', label: msg('Turkish')    },
  { id: 'uk', label: msg('Ukrainian')  },
  { id: 'vi', label: msg('Vietnamese') },
];

export const LAYOUT_OPTIONS = [
  { id: 'bottom',     label: msg('Bottom')       },
  { id: 'top',        label: msg('Top')          },
  { id: 'left',       label: msg('Left')         },
  { id: 'right',      label: msg('Right')        },
  { id: 'split-side', label: msg('Split sides')  },
  { id: 'top-bottom', label: msg('Top & bottom') },
  { id: 'none',       label: msg('Hidden')       },
] as const;

// Layouts that stack ratings in a column against an edge, so they share the
// vertical-position and per-column cap controls.
export const SIDE_LAYOUTS: readonly string[] = ['split-side', 'left', 'right'];

export const BADGE_STYLE_OPTIONS = [
  { id: 'pill',    label: msg('Pill')          },
  { id: 'square',  label: msg('Square')        },
  { id: 'glass',   label: msg('Glass')         },
  { id: 'tile',    label: msg('Tile')          },
  { id: 'stacked', label: msg('Stacked')       },
  { id: 'plain',   label: msg('No background') },
] as const;

export const BADGE_THEME_OPTIONS = [
  { id: 'dark',  label: msg('Dark')  },
  { id: 'light', label: msg('Light') },
] as const;

export const TREND_STYLE_OPTIONS = [
  { id: 'arrow-word', label: msg('Arrow + word') },
  { id: 'flame-word', label: msg('Flame + word') },
  { id: 'arrow',      label: msg('Arrow only')   },
  { id: 'flame',      label: msg('Flame only')   },
  { id: 'word',       label: msg('Word only')    },
] as const;

export const RATING_OPTIONS: { id: string; label: string; accent: string; icon: string; group?: string }[] = [
  { id: 'imdb',           label: msg('IMDb'),            accent: '#f5c518', icon: '/rating-logos/imdb.png' },
  { id: 'tmdb',           label: msg('TMDB'),            accent: '#01b4e4', icon: '/rating-logos/tmdb.svg' },
  { id: 'rt',             label: msg('RT Critics'),      accent: '#fa320a', icon: '/rating-logos/rt.svg' },
  { id: 'rtaudience',     label: msg('RT Audience'),     accent: '#fa320a', icon: '/rating-logos/rtaudience.svg' },
  { id: 'metacritic',     label: msg('Metacritic'),      accent: '#ffcc34', icon: '/rating-logos/metacritic.png' },
  { id: 'metacriticuser', label: msg('Metacritic User'), accent: '#ffcc34', icon: '/rating-logos/metacriticuser.svg' },
  { id: 'letterboxd',     label: msg('Letterboxd'),      accent: '#00a99d', icon: '/rating-logos/letterboxd.png' },
  { id: 'mdblist',        label: msg('MDBList'),         accent: '#8b5cf6', icon: '/rating-logos/mdblist.png' },
  { id: 'trakt',          label: msg('Trakt'),           accent: '#ed1c24', icon: '/rating-logos/trakt.svg' },
  { id: 'simkl',          label: msg('SIMKL'),           accent: '#1cb0f6', icon: '/rating-logos/simkl.svg' },
  { id: 'pmdb',           label: msg('PMDB'),            accent: '#ebebeb', icon: '/rating-logos/pmdb.svg' },
  { id: 'rogerebert',     label: msg('Roger Ebert'),     accent: '#c1121f', icon: '/rating-logos/rogerebert.png' },
  { id: 'allocine',       label: msg('AlloCiné'),        accent: '#fecc00', icon: '/rating-logos/allocine.svg' },
  { id: 'allocinepress',  label: msg('AlloCiné Press'),  accent: '#f59e0b', icon: '/rating-logos/allocinepress.svg' },
  { id: 'filmweb',        label: msg('Filmweb'),         accent: '#ecb014', icon: '/rating-logos/filmweb.png' },
  { id: 'custom',         label: msg('Custom'),          accent: '#9ca3af', icon: '/rating-logos/custom.svg' },
  { id: 'mal',            label: msg('MyAnimeList'),     accent: '#2c6fbb', icon: '/rating-logos/mal.png', group: 'anime' },
  { id: 'anilist',        label: msg('AniList'),         accent: '#02a9ff', icon: '/rating-logos/anilist.png', group: 'anime' },
  { id: 'kitsu',          label: msg('Kitsu'),           accent: '#f76e18', icon: '/rating-logos/kitsu.svg', group: 'anime' },
];

export const AGE_POS_OPTIONS = [
  { id: 'inherit', label: msg('Auto')         },
  { id: 'tl',      label: msg('Top left')     },
  { id: 'tr',      label: msg('Top right')    },
  { id: 'bl',      label: msg('Bottom left')  },
  { id: 'br',      label: msg('Bottom right') },
] as const;

export const GENRE_POS_OPTIONS = [
  { id: 'inherit', label: msg('Auto')          },
  { id: 'tl',      label: msg('Top left')      },
  { id: 'tc',      label: msg('Top center')    },
  { id: 'tr',      label: msg('Top right')     },
  { id: 'bl',      label: msg('Bottom left')   },
  { id: 'bc',      label: msg('Bottom center') },
  { id: 'br',      label: msg('Bottom right')  },
] as const;

export const RING_POS_OPTIONS = [
  { id: 'br', label: msg('Bottom right') },
  { id: 'bl', label: msg('Bottom left')  },
  { id: 'tr', label: msg('Top right')    },
  { id: 'tl', label: msg('Top left')     },
] as const;

// Six-position placement (four corners + horizontal centres) for the advanced
// badge controls. "inherit" leaves the element at its default position.
export const SIX_POS_OPTIONS = [
  { id: 'inherit', label: msg('Auto')          },
  { id: 'tl',      label: msg('Top left')      },
  { id: 'tc',      label: msg('Top center')    },
  { id: 'tr',      label: msg('Top right')     },
  { id: 'bl',      label: msg('Bottom left')   },
  { id: 'bc',      label: msg('Bottom center') },
  { id: 'br',      label: msg('Bottom right')  },
] as const;

// How an accent colour marks a pill that carries no label.
export const ACCENT_SHAPE_OPTIONS = [
  { id: 'outline', label: msg('Outline'), desc: msg('Trace the pill in the accent colour and keep the body dark') },
  { id: 'strip',   label: msg('Top strip'), desc: msg('A centred bar along the top edge of the pill') },
] as const;

export const RATING_PRESENTATION_OPTIONS = [
  { id: 'standard',  label: msg('Standard'),  desc: msg('A row of individual rating badges') },
  { id: 'minimal',   label: msg('Minimal'),   desc: msg('One pill with the overall average score') },
  { id: 'average',   label: msg('Average'),   desc: msg('One pill labelled AVG with the overall average') },
  { id: 'dual',      label: msg('Dual'),      desc: msg('Critics score on top, audience score below') },
  { id: 'dual-minimal', label: msg('Dual (minimal)'), desc: msg('Critics and audience pills without labels') },
  { id: 'scorebar',  label: msg('Score bar'), desc: msg('A full-width bar coloured by the average score') },
  { id: 'editorial', label: msg('Editorial'), desc: msg('Magazine style: a genre label over a large score') },
  { id: 'none',      label: msg('Hidden'),    desc: msg('Hide ratings on this surface entirely') },
] as const;

export const RATING_VALUE_MODE_OPTIONS = [
  { id: 'native',          label: msg('Provider default'), desc: msg('Every source keeps its own scale, so Letterboxd stays out of five and Rotten Tomatoes stays a percentage') },
  { id: 'normalized',      label: msg('Out of ten'),       desc: msg('Put every source on a ten point scale so the badges can be read against each other') },
  { id: 'normalizedclean', label: msg('Out of ten, clean'), desc: msg('The same ten point scale with a trailing .0 trimmed, so 8.0 reads as 8') },
  { id: 'normalized100',   label: msg('Out of a hundred'), desc: msg('Round every source to a whole number out of a hundred to keep badges compact') },
] as const;

export const ICON_SHAPE_OPTIONS = [
  { id: '',         label: msg('Original') },
  { id: 'circle',   label: msg('Circle')   },
  { id: 'squircle', label: msg('Squircle') },
  { id: 'rounded',  label: msg('Rounded')  },
] as const;

export const QUALITY_STYLE_OPTIONS = [
  { id: 'default', label: msg('Glass') },
  { id: 'plain',   label: msg('Plain') },
  { id: 'tile',    label: msg('Tile')  },
] as const;

/** The surface behind a studio or full service logo. */
export const LOGO_STYLE_OPTIONS = [
  { id: 'glass', label: msg('Glass') },
  { id: 'plain', label: msg('Plain') },
  { id: '',      label: msg('Tile')  },
] as const;

export const SERVICE_LOGO_OPTIONS = [
  { id: '',     label: msg('Icons')      },
  { id: 'full', label: msg('Full Logos') },
] as const;

export const RELEASE_STATUS_STYLE_OPTIONS = [
  { id: '',       label: msg('Accent')  },
  { id: 'glass',  label: msg('Glass')   },
  { id: 'square',  label: msg('Square') },
  { id: 'plain',  label: msg('Plain')   },
  { id: 'silver', label: msg('Silver')  },
  { id: 'tile',   label: msg('Tile')    },
  { id: 'pill',   label: msg('Pill')    },
] as const;

export const RELEASE_CASE_OPTIONS = [
  { id: 'default', label: msg('Auto'),     desc: msg('Normal case on the pill, capitals on the other styles') },
  { id: 'upper',   label: msg('Capitals'), desc: msg('IN CINEMAS') },
  { id: 'normal',  label: msg('Normal'),   desc: msg('In cinemas') },
  { id: 'title',   label: msg('Title'),    desc: msg('In Cinemas') },
] as const;

export const RELEASE_DATE_FORMAT_OPTIONS = [
  { id: 'default',   label: msg('23 Oct 2026') },
  { id: 'day-month', label: msg('23 Oct') },
  { id: 'month-day', label: msg('Oct 23') },
] as const;

export const LOGO_SHADOW_STYLE_OPTIONS = [
  { id: '',        label: msg('Shadow')  },
  { id: 'extrude', label: msg('Extrude') },
  { id: 'emboss', label: msg('Emboss') },
  { id: 'gel',     label: msg('Gel')     },
] as const;

export const AGE_STYLE_OPTIONS = [
  { id: 'default', label: msg('Glass')  },
  { id: 'square',  label: msg('Square') },
  { id: 'plain',   label: msg('Plain')  },
  { id: 'tile',    label: msg('Tile')   },
  { id: 'media',   label: msg('Media')  },
  { id: 'silver',  label: msg('Silver') },
] as const;

export const ANIME_GROUPING_OPTIONS = [
  { id: 'default',   label: msg('Own badge'),  desc: msg('Anime gets its own ANIME badge') },
  { id: 'animation', label: msg('As animation'), desc: msg('Anime is folded in with animation generally') },
  { id: 'secondary', label: msg('Next genre'), desc: msg('Anime and animation defer to the next strongest genre') },
] as const;

export const GENRE_CASE_OPTIONS = [
  { id: 'default', label: msg('Auto'),       desc: msg('Capitals for First only, the source\u2019s spelling otherwise') },
  { id: 'upper',   label: msg('Capitals'),   desc: msg('Shout the label whichever one is chosen') },
  { id: 'normal',  label: msg('As written'), desc: msg('Keep the spelling as the source has it') },
] as const;

export const GENRE_COUNT_OPTIONS = [
  { id: 'default', label: msg('Auto'), desc: msg('Up to three, trimmed to whatever fits the artwork') },
  { id: '1',       label: msg('One'),  desc: msg('The strongest genre only') },
  { id: '2',       label: msg('Two'),  desc: msg('Two genres, where the second carries the meaning') },
  { id: '3',       label: msg('Three'), desc: msg('Three, still trimmed if they do not fit') },
] as const;

export const GENRE_BORDER_OPTIONS = [
  { id: 'off',      label: msg('Off') },
  { id: 'hairline', label: msg('Hairline') },
  { id: 'custom',   label: msg('Custom') },
] as const;

export const RING_SHAPE_OPTIONS = [
  { id: 'ring',    label: msg('Ring') },
  { id: 'disc',    label: msg('Solid disc') },
  { id: 'chip',    label: msg('Chip') },
  { id: 'hexagon', label: msg('Hexagon') },
  { id: 'shield',  label: msg('Shield') },
  { id: 'verdict', label: msg('Verdict pill') },
  { id: 'diamond', label: msg('Diamond') },
  { id: 'seal',    label: msg('Seal') },
  { id: 'bars',    label: msg('Signal bars') },
  { id: 'fillpill', label: msg('Fill pill') },
  { id: 'dial',    label: msg('Dial') },
] as const;

export const RING_CENTER_OPTIONS = [
  { id: 'default',   label: msg('Default') },
  { id: 'invisible', label: msg('Invisible') },
  { id: 'custom',    label: msg('Custom') },
] as const;

export const GENRE_MODE_OPTIONS = [
  { id: 'default', label: msg('Text') },
  { id: 'icon',    label: msg('Icon') },
  { id: 'both',    label: msg('Both') },
] as const;

export const GENRE_STYLE_OPTIONS = [
  { id: 'default', label: msg('Default') },
  { id: 'glass',   label: msg('Glass')   },
  { id: 'pill',    label: msg('Pill')    },
  { id: 'square',  label: msg('Square')  },
  { id: 'plain',   label: msg('Plain')   },
  { id: 'clean',   label: msg('Clean')   },
  { id: 'tile',    label: msg('Tile')    },
] as const;

export const BADGE_FONT_OPTIONS = [
  { id: 'default', label: msg('Default') },
  { id: 'sans',    label: msg('Sans') },
  { id: 'serif',   label: msg('Serif') },
  { id: 'mono',    label: msg('Mono') },
  { id: 'display', label: msg('Display (caps)') },
] as const;

export const GENRE_ACCENT_OPTIONS = [
  { id: 'default', label: msg('Per style'), desc: msg('Square caps the label, the others carry no accent') },
  { id: 'left',    label: msg('Left edge'), desc: msg('A stripe down the left of the plate, the way v2 drew it') },
  { id: 'top',     label: msg('Above'),     desc: msg('A short bar centred above the label') },
  { id: 'none',    label: msg('None'),      desc: msg('No accent') },
] as const;

export const GENRE_LABEL_OPTIONS = [
  { id: 'default', label: msg('Genre list'), desc: msg('Up to three genres, as the source spells them') },
  { id: 'primary', label: msg('First only'), desc: msg('The strongest genre alone, in capitals, the way v2 read') },
  { id: 'family',  label: msg('Family name'), desc: msg('The group the genres resolve to, e.g. SCI FI, matching the glyph') },
] as const;

export const AGGREGATE_SOURCE_OPTIONS = [
  { id: 'overall',  label: msg('Overall')  },
  { id: 'critics',  label: msg('Critics')  },
  { id: 'audience', label: msg('Audience') },
] as const;

export const TREND_TAG_STYLE_OPTIONS = [
  { id: '',       label: msg('Glass')  },
  { id: 'square', label: msg('Square') },
  { id: 'plain',  label: msg('Plain')  },
  { id: 'pill',   label: msg('Pill')   },
] as const;

export const TRENDING_RANK_POS_OPTIONS = [
  { id: '',   label: msg('Top centre') },
  { id: 'tl', label: msg('Top left') },
  { id: 'tr', label: msg('Top right') },
] as const;

export const AGGREGATE_ACCENT_MODE_OPTIONS = [
  { id: 'default', label: msg('Score bands') },
  { id: 'genre',   label: msg('Genre')       },
  { id: 'source',  label: msg('Source')      },
  { id: 'dynamic', label: msg('By score')    },
  { id: 'custom',  label: msg('Custom')      },
] as const;

export const SCOREBAR_STYLE_OPTIONS = [
  { id: 'progress', label: msg('Progress') },
  { id: 'solid',    label: msg('Solid')    },
  { id: 'gradient', label: msg('Gradient') },
  { id: 'dynamic',  label: msg('Dynamic')  },
] as const;

// Every token the renderer draws needs a chip here, or a config carrying one
// renders a badge the user has no way to switch off.
export const QUALITY_BADGE_OPTIONS: { id: string; label: string }[] = [
  { id: '4k',        label: '4K'           },
  { id: 'hd',        label: 'HD'           },
  { id: '1080p',     label: '1080p'        },
  { id: '720p',      label: '720p'         },
  { id: 'hdr',       label: 'HDR'          },
  { id: 'hdr10',     label: 'HDR10'        },
  { id: 'hdr10plus', label: 'HDR10+'       },
  { id: 'dv',        label: 'Dolby Vision' },
  { id: 'dts',       label: 'DTS'          },
  { id: 'atmos',     label: 'Atmos'        },
  { id: 'imax',      label: 'IMAX'         },
  { id: 'bluray',    label: 'Blu-ray'      },
  { id: 'remux',     label: 'Remux'        },
  { id: 'bdremux',   label: 'BD Remux'     },
  { id: 'cam',       label: 'CAM'          },
];

export const QUALITY_MODE_OPTIONS = [
  { id: '',     label: msg('Every picked format') },
  { id: 'best', label: msg('Best resolution only') },
] as const;

// Best mode needs the finer tiers to choose between.
export const QUALITY_BEST_TIERS = ['1080p', '720p', 'cam'] as const;

// A higher-tier format already implies the ones below it, so the renderer draws
// only the highest selected and drops the rest. Mirrored here so the
// configurator can say which of your picks will not appear, rather than
// quietly rendering fewer badges than you selected.
const QUALITY_BADGE_IMPLIES: Record<string, readonly string[]> = {
  dv:        ['hdr10plus', 'hdr10', 'hdr'],
  hdr10plus: ['hdr10', 'hdr'],
  hdr10:     ['hdr'],
};

// suppressedQualityBadges maps each selected badge that will not be drawn to
// the selected badge that supersedes it.
export function suppressedQualityBadges(selected: readonly string[]): Record<string, string> {
  const picked = new Set(selected.map(s => s.toLowerCase()));
  const out: Record<string, string> = {};
  for (const [superior, implied] of Object.entries(QUALITY_BADGE_IMPLIES)) {
    if (!picked.has(superior)) continue;
    for (const token of implied) {
      if (picked.has(token)) out[token] = superior;
    }
  }
  return out;
}

export const PREVIEW_DEBOUNCE_MS = 500;

// The title the configurator opens on.
export const DEFAULT_MEDIA_ID = 'tt0468569';

// Keys the preview always sends, even at their default value.
export const ALWAYS_SEND = new Set(['ratings']);

// ── Types ─────────────────────────────────────────────────────────────────────

/** Trackers the watched-progress bar can be read from. */
export const WATCHED_SOURCES = [
  { id: '', label: msg('Trakt') },
  { id: 'mdblist', label: msg('MDBList') },
];

export interface ConfigState {
  size: string;
  outputFormat: string; // '' = auto | jpeg | png
  outputQuality: number; // JPEG quality 40-100; 0 = default
  artworkSource: string;
  artworkSourceMovie: string; // '' = fall back to artworkSource
  artworkSourceSeries: string;
  artworkSourceAnime: string;
  randomPosterText: string; // any | text | textless
  randomPosterLanguage: string; // any | requested
  randomPosterMinVoteCount: number;
  randomPosterMinVoteAverage: number;
  randomPosterMinWidth: number;
  randomPosterMinHeight: number;
  randomPosterFallback: string; // best | original
  language: string;
  textPreference: string;
  ratingsLayout: string;
  badgeStyle: string;
  badgeTheme: string;
  ratings: string[];
  ageRating: boolean;
  genrePlaceholder: boolean;
  ageRatingPlaceholder: boolean;
  ratingRingPlaceholder: boolean;
  placeholderStyle: string;
  releaseStatus: boolean;
  releaseStatusPos: string;
  releaseStatusScale: number;
  releaseStatusHideDigital: boolean; // draw nothing for a title already out on digital or disc
  releaseStatusPreferDisc: boolean; // a disc release wins over digital
  releaseStatusLabelColor: string; // "#RRGGBB"; "" = the state's accent
  releaseStatusBackgroundOpacity: number; // 0 = the style's own
  releaseStatusCase: string; // upper | normal | title; "" = normal on pill, upper otherwise
  releaseStatusFont: string; // sans | serif | mono | display; "" = default
  releaseStatusDateFormat: string; // day-month | month-day; "" = 23 Oct 2026
  releaseStatusBorderWidth: number; // px; 0 = hairline, -1 = off
  releaseStatusBorderColor: string; // "#RRGGBB"; "" = the status colour
  releaseStatusBorderOpacity: number; // 0 = the style's own
  releaseStatusOffsetX: number;
  releaseStatusOffsetY: number;
  topRated: boolean;
  topRatedPos: string;
  topRatedScale: number;
  topRatedOffsetX: number;
  topRatedOffsetY: number;
  topRatedBadgeStyle: string; // '' = default | glass | square | plain | tile | silver
  topRatedTileColor: string; // '#RRGGBB' for the tile style
  awards: boolean;
  awardsPos: string; // 'inherit' | six positions
  awardsScale: number;
  awardsBorderWidth: number; // px; 0 = hairline, -1 = off
  awardsOffsetX: number;
  awardsOffsetY: number;
  stinger: boolean;
  stingerPos: string; // 'inherit' | six positions
  stingerScale: number;
  stingerOffsetX: number;
  stingerOffsetY: number;
  studio: boolean;
  studioPos: string; // 'inherit' (top left) | six positions
  studioMax: number; // 1-2; 0 = 1
  studioStyle: string; // '' tile | 'glass' | 'plain'
  studioScale: number;
  studioOffsetX: number;
  studioOffsetY: number;
  releaseStatusBadgeStyle: string; // glass | square | plain | tile | silver
  releaseStatusTileColor: string; // '#RRGGBB' for the tile style
  ageRatingPos: string;
  ageRatingScale: number; // percent; 0 = default (100%)
  ageRatingOffsetX: number; // px nudge; 0 = default
  ageRatingOffsetY: number;
  hideCinemetaRating: boolean;
  /** Draws the owner's progress on posters, on their own id only. */
  watchedProgress: boolean;
  watchedSource: string; // '' Trakt | 'mdblist'
  watchedBarColor: string; // hex; '' = auto contrast
  watchedBarScale: number; // percent; 0 = default (100%)
  backdropLogo: boolean;
  genre: boolean;
  genrePos: string;
  badges: string[];
  providers: boolean;
  providersCountry: string; // ISO country for watch providers; '' = default
  networkTileColor: string; // '#RRGGBB' tile behind provider chips; '' = default
  providersPos: string; // 'inherit' | six positions
  providersLayout: string; // '' row | 'column'
  providersAllow: string[]; // services to show, most wanted first; [] = all
  providersMax: number; // 1-5; 0 = 5
  providersLogos: string; // '' icons | 'full'
  providersStyle: string; // '' tile | 'glass' | 'plain'
  providersSubscriptionOnly: boolean;
  providerBadgeScale: number;
  providerBadgeOffsetX: number;
  providerBadgeOffsetY: number;
  aggregateBar: boolean;
  aggregateBarPos: string;
  trending: boolean;
  trendingRank: boolean; // "#9 Today" tab from today's trending list
  trendingRankScale: number; // percent, 50-200; 0 = 100
  trendingRankPos: string; // tc | tl | tr; "" = top centre
  trendingRankBackgroundOpacity: number; // 0 = the style's own
  trendingRankBorderWidth: number; // px; 0 = hairline, -1 = off (pill)
  trendingRankBorderColor: string; // "#RRGGBB"; "" = the border colour
  trendingRankBorderOpacity: number; // 0 = the style's own
  trendingStyle: string;
  backdropAsPoster: boolean;
  logoWidth: number;
  logoScrimSize: number;
  logoScrimOpacity: number;
  logoShadowOffsetX: number;
  logoShadowOffsetY: number;
  logoShadowStyle: string; // '' = shadow | 'extrude' | 'gel' | 'emboss'
  logoShadowColor: string;
  logoFrost: boolean; // blur the artwork behind the title logo
  logoBottomMargin: number; // % of height from the bottom edge to the logo's lower edge; 0 = off
  bottomFadeHeight: number; // % of height; 0 = off
  bottomFadeOpacity: number; // 0-100; 0 = 80
  bottomFadeColor: string; // "#RRGGBB"; '' = black
  bottomBlurHeight: number; // % of height; 0 = off
  bottomBlurStrength: number; // 1-100; 0 = 50
  bottomBlurFeather: number; // 0-100 share of the band that ramps the blur in
  topBlurHeight: number; // % of height; 0 = off
  topBlurStrength: number; // 1-100; 0 = 50
  topBlurFeather: number; // 0-100
  logoHeight: number;
  logoPos: number;
  logoAnchor: string; // \'\' = centre on the position | \'bottom\'
  ratingRing: boolean;
  ratingRingPos: string;
  ratingRingColor: string;
  ratingRingPlaceholderColor: string;
  // Advanced (v2 parity) — fine-grained styling. Zero/empty means "default".
  ratingBadgeScale: number;
  ratingIconHidden: boolean;
  stackedLineHidden: boolean;
  ratingAccentBarHidden: boolean;
  ratingsMax: number; // 0 = no cap
  ratingBadgeOffsetX: number;
  ratingBadgeOffsetY: number;
  ratingXOffsetPillGlass: number;
  ratingYOffsetPillGlass: number;
  ratingXOffsetSquare: number;
  ratingYOffsetSquare: number;
  posterEdgeOffset: number; // 0..80 extra inset from the edge
  thumbnailSafeInset: number; // 0..25 % of the thumbnail width kept clear at the left and right edges
  bottomRatingsRow: boolean; // keep every badge on one row instead of wrapping
  ratingsUniformWidth: boolean; // pad every badge to the widest so they share one edge
  ratingUnavailableMark: boolean; // draw a dash where a rating hidden for thin votes would go
  badgeShadow: boolean; // draw the drop shadow under every badge
  badgeFrost: number; // 0 = off; 1-100 blurs the artwork behind every badge
  ratingsAnchored: boolean; // flush the row to the poster edge with squared corners
  ratingPresentation: string; // standard|editorial|none
  ratingValueMode: string; // native|normalized|normalizedclean|normalized100
  ratingBadgeFont: string; // 'default' | sans | serif | mono | display
  ratingVoteCounts: boolean;
  hideNativeScale: boolean; // drop the /5 or /4 a native-scale badge carries
  malEpisodeOnly: boolean; // on episode artwork, hide the series MAL score when the episode has none
  ratingMinVotes: boolean;
  ratingMinVotesBySource: Record<string, number>; // source → minimum; absent = built-in default, 0 = no minimum
  iconShape: string; // '' = the mark's own outline; circle|squircle|rounded
  sideRatingsPosition: string; // top|middle|bottom|custom (split-side layout)
  sideRatingsOffset: number; // px vertical offset for the custom position
  ratingsMaxPerSide: number; // cap badges per side; 0 = no cap
  ratingProviderOverrides: Record<string, string>; // source id → hex accent; empty = none
  genreFamilyColors: Record<string, string>; // family id → hex accent; absent = built-in default
  ratingProviderIconScale: Record<string, number>; // source id → icon scale percent 50-150; no entry = 100
  ratingProviderIconUrl: Record<string, string>; // source id → http(s) image URL drawn instead of the bundled mark
  customIconKeepRtMarks: boolean; // with a custom RT icon, keep the bundled Certified Fresh and Rotten marks
  customRatingLabel: string; // text before the custom source's score when it has no icon
  ratingProviderWeights: Record<string, number>; // source id → weight; no entry = 1, 0 = ignore
  genreBadgeScale: number;
  genreBadgeOffsetX: number;
  genreBadgeOffsetY: number;
  genreBadgeBackgroundOpacity: number; // 0 = default
  genreBadgeBorderWidth: number; // px tile border; 0 = default hairline
  noBackgroundBadgeOutlineColor: string; // '#RRGGBB' outline for plain badges; '' = default
  noBackgroundBadgeOutlineWidth: number;
  noBackgroundBadgeOutlineGlow: boolean;
  qualityBadgesHidden: boolean; // draw none, keeping the chip selection
  qualityBadgesPos: string; // 'inherit' | six positions
  qualityBadgeScale: number;
  qualityBadgesMax: number; // 0 = show all
  qualityBadgeOffsetX: number;
  qualityBadgeOffsetY: number;
  qualityBadgesStyle: string; // 'default' | plain | tile
  qualityBadgesMode: string; // '' | best
  qualityBadgesTileAccentColor: string;
  genreBadgeStyle: string; // 'default' | glass | pill | square | plain | clean | tile
  genreBadgeFont: string; // 'default' | sans | serif | mono | display
  genreBadgeTileAccentColor: string; // '#RRGGBB' for the tile style; '' = default
  genreBadgeLabelColor: string; // '#RRGGBB'; '' = the genre family's colour
  genreBadgeBorderColor: string; // '#RRGGBB'; '' = the style's own border
  genreBadgeBorderOpacity: number; // 0-100; 0 = the style's own
  genreBadgeBorderSourceTint: boolean; // border takes the genre family's colour
  genreBadgeAccent: string; // 'default' | left | top | none
  genreBadgeLabel: string;
  genreBadgeCase: string;
  genreBadgeMaxGenres: number;
  genreBadgeShortNames: boolean;  // 'default' (list) | primary
  genreBadgeMode: string;  // 'default' (text) | icon | both
  genreBadgeAnimeGrouping: string; // 'default' (split) | animation | secondary
  aggregateAccentColor: string; // '' = auto score-band
  aggregateAccentMode: string;  // '' = auto score-band
  aggregateBarOffset: number;
  aggregateBarScale: number; // percent of the default bar height; 0 = 100 // px inward nudge, -12..12; 0 = flush
  aggregateRatingSource: string; // overall | critics | audience
  aggregatePillPos: string; // 'inherit' | six positions
  aggregateAccentShape: string; // outline | strip
  aggregateValueColor: string; // '' = white
  aggregateCriticsAccentColor: string; // '' = falls back to aggregateAccentColor
  aggregateAudienceAccentColor: string;
  aggregateCriticsValueColor: string; // '' = falls back to aggregateValueColor
  aggregateAudienceValueColor: string;
  aggregateDynamicStops: string; // 'score:#RRGGBB' pairs on a 0-100 scale; '' = built-in bands
  aggregateFillByScore: boolean; // fill the whole pill with the accent, not just the rail
  aggregatePillBodyTint: number; // 0-100: blend the accent into the dark body short of the full fill
  aggregatePillIcon: string; // rating mark drawn inside single-score pills; '' = none
  aggregateDualIcons: boolean; // mark dual pills with critics/audience glyphs
  aggregateAccentBarVisible: boolean; // the colour rail on an aggregate pill
  aggregateAccentBarOffset: number; // px nudge of that rail
  scorebarStyle: string; // progress | solid | gradient
  scorebarLowColor: string;
  scorebarMidColor: string;
  scorebarHighColor: string;
  scorebarLowThreshold: number; // 0 = default 5
  scorebarHighThreshold: number; // 0 = default 8
  trendingTextColor: string;
  trendingTagStyle: string; // '' = glass; square | plain
  trendingAccentColor: string; // '#RRGGBB' border/hairline tint; '' = default warm orange
  trendingTileColor: string; // '#RRGGBB' tile fill for the trending tag and rank tab; '' = dark
  ageRatingBadgeStyle: string; // 'default' | plain | tile
  ageRatingTileColor: string;
  ageRatingBackgroundOpacity: number; // 0 = the style's own
  ageRatingBorderWidth: number;       // 0 = the style's own, <0 = off
  ageRatingBorderColor: string;
  ageRatingBorderOpacity: number;     // 0 = the style's own
  ageRatingLabelColor: string;
  trendingPos: string; // 'inherit' | six positions
  trendingScale: number;
  trendingOffsetX: number;
  trendingOffsetY: number;
  logoBackground: string; // 'transparent' | 'dark'
  episodeArtworkMode: string; // 'still' | 'series' | 'streaming' (thumbnail/backdrop episodes)
  fallbackLanguage: string; // '' = none
  logoCountryOnly: boolean; // logos in the language must match the country
  ratingsMovie: string[];
  ratingsSeries: string[];
  ratingsAnime: string[];
  metaLine: boolean;
  metaLineAgeRating: boolean;
  metaLineGenre: boolean;
  metaLineScale: number;
  metaLineOffsetX: number;
  metaLineOffsetY: number; // percent; 0 = 100
  aggregateAccentWidth: number; // px; 0 = default
  ratingBadgeDensity: number; // percent of default padding; 0 = 100
  ratingBadgeGap: number; // percent of the default gap between badges; 0 = 100
  ratingIconGap: number; // percent of the default gap between a badge's logo and score; 0 = 100
  ratingValueColor: string; // '' = aggregate value colour, then the style's own
  ratingBadgeBorderSourceTint: boolean;
  ratingBadgeBorderGlow: boolean;
  ratingBadgeBorderGlowStrength: number; // 0 = built-in default
  ratingBadgeBorderColor: string; // '' = per style
  ratingBadgeBorderOpacity: number; // 0 = default
  ratingBadgeBackgroundOpacity: number; // 0 = whatever the style and theme picked
  ratingBadgeBorderWidth: number; // -1 = off, 0 = hairline
  iconPlateFilled: boolean; // fill the mark's plate with the source's colour
  iconOutlineColor: string; // '' = none
  iconOutlineWidth: number; // 0 = none
  ringScale: number; // percent of the default ring size; 0 = 100
  ringCenterOpacity: number; // 0 = default
  ringOffsetX: number; // px nudge; 0 = default
  ringOffsetY: number;
  ringValueSource: string; // 'overall' | provider id
  ringProgressSource: string;
  ringGlow: boolean;
  ringPerSource: boolean;
  ringLogoPosition: 'below' | 'above';
  ringShape: string; // 'ring' | a RING_SHAPE_OPTIONS id
  ringCriticsPriority: string[]; // order 'Top critic' walks; [] = built-in
  ringAudiencePriority: string[]; // order 'Top audience' walks; [] = built-in
}

export const DEFAULT_CONFIG: ConfigState = {
  size: 'small',
  outputFormat: '',
  outputQuality: 0,
  artworkSource: 'tmdb',
  artworkSourceMovie: '',
  artworkSourceSeries: '',
  artworkSourceAnime: '',
  randomPosterText: 'any',
  randomPosterLanguage: 'any',
  randomPosterMinVoteCount: 0,
  randomPosterMinVoteAverage: 0,
  randomPosterMinWidth: 0,
  randomPosterMinHeight: 0,
  randomPosterFallback: 'best',
  language: 'en',
  textPreference: 'original',
  ratingsLayout: 'bottom',
  badgeStyle: 'pill',
  badgeTheme: 'dark',
  ratings: ['imdb', 'tmdb'],
  ageRating: true,
  genrePlaceholder: false,
  ageRatingPlaceholder: false,
  ratingRingPlaceholder: false,
  placeholderStyle: '',
  releaseStatus: false,
  topRated: false,
  topRatedPos: 'inherit',
  topRatedScale: 0,
  topRatedOffsetX: 0,
  topRatedOffsetY: 0,
  topRatedBadgeStyle: '',
  topRatedTileColor: '',
  awards: false,
  awardsPos: 'inherit',
  awardsScale: 0,
  awardsBorderWidth: 0,
  awardsOffsetX: 0,
  awardsOffsetY: 0,
  stinger: false,
  stingerPos: 'inherit',
  stingerScale: 0,
  stingerOffsetX: 0,
  stingerOffsetY: 0,
  studio: false,
  studioPos: 'inherit',
  studioMax: 0,
  studioStyle: '',
  studioScale: 0,
  studioOffsetX: 0,
  studioOffsetY: 0,
  releaseStatusBadgeStyle: '',
  releaseStatusTileColor: '',
  releaseStatusPos: 'inherit',
  releaseStatusScale: 0,
  releaseStatusHideDigital: false,
  releaseStatusPreferDisc: false,
  releaseStatusLabelColor: '',
  releaseStatusBackgroundOpacity: 0,
  releaseStatusCase: '',
  releaseStatusFont: '',
  releaseStatusDateFormat: '',
  releaseStatusBorderWidth: 0,
  releaseStatusBorderColor: '',
  releaseStatusBorderOpacity: 0,
  releaseStatusOffsetX: 0,
  releaseStatusOffsetY: 0,
  ageRatingPos: 'inherit',
  ageRatingScale: 0,
  ageRatingOffsetX: 0,
  ageRatingOffsetY: 0,
  hideCinemetaRating: false,
  watchedProgress: false,
  watchedSource: '',
  watchedBarColor: '',
  watchedBarScale: 0,
  backdropLogo: false,
  genre: false,
  genrePos: 'inherit',
  badges: [],
  providers: false,
  providersCountry: '',
  networkTileColor: '',
  providersPos: 'inherit',
  providersLayout: '',
  providersAllow: [],
  providersMax: 0,
  providersLogos: '',
  providersStyle: '',
  providersSubscriptionOnly: false,
  providerBadgeScale: 0,
  providerBadgeOffsetX: 0,
  providerBadgeOffsetY: 0,
  aggregateBar: false,
  aggregateBarPos: 'bottom',
  trending: false,
  trendingRank: false,
  trendingRankScale: 0,
  trendingRankPos: '',
  trendingRankBackgroundOpacity: 0,
  trendingRankBorderWidth: 0,
  trendingRankBorderColor: '',
  trendingRankBorderOpacity: 0,
  trendingStyle: 'arrow-word',
  backdropAsPoster: false,
  logoWidth: 0,
  logoScrimSize: 0,
  logoScrimOpacity: 0,
  logoShadowOffsetX: 0,
  logoShadowOffsetY: 0,
  logoShadowStyle: '',
  logoShadowColor: '',
  logoFrost: false,
  logoBottomMargin: 0,
  bottomFadeHeight: 0,
  bottomFadeOpacity: 0,
  bottomFadeColor: '',
  bottomBlurHeight: 0,
  bottomBlurStrength: 0,
  bottomBlurFeather: 100,
  topBlurHeight: 0,
  topBlurStrength: 0,
  topBlurFeather: 100,
  logoHeight: 0,
  logoPos: 0,
  logoAnchor: '',
  ratingRing: false,
  ratingRingPos: 'br',
  ratingRingColor: '',
  ratingRingPlaceholderColor: '',
  ratingBadgeScale: 0,
  ratingIconHidden: false,
  stackedLineHidden: false,
  ratingAccentBarHidden: false,
  ratingsMax: 0,
  ratingBadgeOffsetX: 0,
  ratingBadgeOffsetY: 0,
  ratingXOffsetPillGlass: 0,
  ratingYOffsetPillGlass: 0,
  ratingXOffsetSquare: 0,
  ratingYOffsetSquare: 0,
  posterEdgeOffset: 0,
  thumbnailSafeInset: 0,
  bottomRatingsRow: false,
  ratingsUniformWidth: false,
  ratingUnavailableMark: false,
  badgeShadow: true,
  badgeFrost: 0,
  ratingsAnchored: false,
  ratingPresentation: 'standard',
  ratingValueMode: 'native',
  ratingBadgeFont: 'default',
  ratingVoteCounts: false,
  hideNativeScale: false,
  malEpisodeOnly: false,
  ratingMinVotes: false,
  ratingMinVotesBySource: {},
  iconShape: '',
  sideRatingsPosition: 'middle',
  sideRatingsOffset: 0,
  ratingsMaxPerSide: 0,
  ratingProviderOverrides: {},
  genreFamilyColors: {},
  ratingProviderIconScale: {},
  ratingProviderIconUrl: {},
  customIconKeepRtMarks: false,
  customRatingLabel: '',
  ratingProviderWeights: {},
  genreBadgeScale: 0,
  genreBadgeOffsetX: 0,
  genreBadgeOffsetY: 0,
  genreBadgeBackgroundOpacity: 0,
  genreBadgeBorderWidth: 0,
  noBackgroundBadgeOutlineColor: '',
  noBackgroundBadgeOutlineWidth: 0,
  noBackgroundBadgeOutlineGlow: false,
  qualityBadgesHidden: false,
  qualityBadgesPos: 'inherit',
  qualityBadgeScale: 0,
  qualityBadgesMax: 0,
  qualityBadgeOffsetX: 0,
  qualityBadgeOffsetY: 0,
  qualityBadgesStyle: 'default',
  qualityBadgesMode: '',
  qualityBadgesTileAccentColor: '',
  genreBadgeStyle: 'default',
  genreBadgeFont: 'default',
  genreBadgeTileAccentColor: '',
  genreBadgeLabelColor: '',
  genreBadgeBorderColor: '',
  genreBadgeBorderOpacity: 0,
  genreBadgeBorderSourceTint: false,
  genreBadgeAccent: 'default',
  genreBadgeLabel: 'default',
  genreBadgeCase: '',
  genreBadgeMaxGenres: 0,
  genreBadgeShortNames: false,
  genreBadgeMode: 'default',
  genreBadgeAnimeGrouping: 'default',
  aggregateAccentColor: '',
  aggregateAccentMode: '',
  aggregateBarOffset: 0,
  aggregateBarScale: 0,
  aggregateRatingSource: 'overall',
  aggregatePillPos: 'inherit',
  aggregateAccentShape: 'outline',
  aggregateValueColor: '',
  aggregateCriticsAccentColor: '',
  aggregateAudienceAccentColor: '',
  aggregateCriticsValueColor: '',
  aggregateAudienceValueColor: '',
  aggregateDynamicStops: '',
  aggregateFillByScore: false,
  aggregatePillBodyTint: 0,
  aggregatePillIcon: '',
  aggregateDualIcons: false,
  aggregateAccentBarVisible: true,
  aggregateAccentBarOffset: 0,
  scorebarStyle: 'progress',
  scorebarLowColor: '',
  scorebarMidColor: '',
  scorebarHighColor: '',
  scorebarLowThreshold: 0,
  scorebarHighThreshold: 0,
  trendingTextColor: '',
  trendingTagStyle: '',
  trendingAccentColor: '',
  trendingTileColor: '',
  ageRatingBadgeStyle: 'default',
  ageRatingTileColor: '',
  ageRatingBackgroundOpacity: 0,
  ageRatingBorderWidth: 0,
  ageRatingBorderColor: '',
  ageRatingBorderOpacity: 0,
  ageRatingLabelColor: '',
  trendingPos: 'inherit',
  trendingScale: 0,
  trendingOffsetX: 0,
  trendingOffsetY: 0,
  logoBackground: 'transparent',
  episodeArtworkMode: 'still',
  fallbackLanguage: '',
  logoCountryOnly: false,
  ratingsMovie: [],
  ratingsSeries: [],
  ratingsAnime: [],
  metaLine: false,
  metaLineAgeRating: true,
  metaLineGenre: true,
  metaLineScale: 0,
  metaLineOffsetX: 0,
  metaLineOffsetY: 0,
  aggregateAccentWidth: 0,
  ratingBadgeDensity: 0,
  ratingBadgeGap: 0,
  ratingIconGap: 0,
  ratingValueColor: '',
  ratingBadgeBorderSourceTint: false,
  ratingBadgeBorderGlow: false,
  ratingBadgeBorderGlowStrength: 0,
  ratingBadgeBorderColor: '',
  ratingBadgeBorderOpacity: 0,
  ratingBadgeBackgroundOpacity: 0,
  ratingBadgeBorderWidth: 0,
  iconPlateFilled: false,
  iconOutlineColor: '',
  iconOutlineWidth: 0,
  ringScale: 0,
  ringCenterOpacity: 0,
  ringOffsetX: 0,
  ringOffsetY: 0,
  ringValueSource: 'overall',
  ringProgressSource: 'overall',
  ringGlow: true,
  ringPerSource: false,
  ringLogoPosition: 'below',
  ringShape: 'ring',
  ringCriticsPriority: [],
  ringAudiencePriority: [],
};

// The order the renderer walks for the 'Top critic' and 'Top audience' ring
// modes when a config sets none of its own. Mirrors defaultCriticsPriority /
// defaultAudiencePriority in internal/compose/badge_overlay.go.
export const DEFAULT_CRITICS_PRIORITY = ['rt', 'metacritic', 'rogerebert', 'allocinepress'];
export const DEFAULT_AUDIENCE_PRIORITY = [
  'imdb', 'tmdb', 'trakt', 'letterboxd', 'mdblist', 'rtaudience', 'simkl', 'allocine', 'filmweb',
];

export type UpdateConfigFn = <K extends keyof ConfigState>(key: K, value: ConfigState[K]) => void;

// ── Per-surface configs ─────────────────────────────────────────────────────────
// Each surface (poster, backdrop, thumbnail, logo) is styled independently.
// A single profile carries all four; the backend resolves the right one from
// the request path.

export type SurfaceConfigs = Record<MediaType, ConfigState>;

export const STORED_CONFIG_VERSION = 2;

export const DEFAULT_SURFACE_CONFIGS: SurfaceConfigs = {
  poster:    { ...DEFAULT_CONFIG },
  backdrop:  { ...DEFAULT_CONFIG },
  thumbnail: { ...DEFAULT_CONFIG },
  logo:      { ...DEFAULT_CONFIG },
};

/** Coerce only the string entries of an array-typed field; fall back to default. */
function coerceStringArray(value: unknown, fallback: string[]): string[] {
  if (!Array.isArray(value)) return [...fallback];
  return value.filter((v): v is string => typeof v === 'string');
}

// The renderer lowercases and alias-maps badge tokens every time it draws, but
// never writes that back. A config carrying "UHD" or "HDR10+" therefore draws a
// badge that no chip here matches, so it cannot be switched off. Mirrors
// qualityBadgeAliases and qualityBadgeTokens in internal/imageconfig.
const QUALITY_BADGE_ALIASES: Record<string, string> = {
  'dolbyvision':  'dv',
  'dolby-vision': 'dv',
  'dolby vision': 'dv',
  'dolbyatmos':   'atmos',
  'dolby-atmos':  'atmos',
  'dolby atmos':  'atmos',
  'hdr10+':       'hdr10plus',
  'uhd':          '4k',
};

/** Fold a stored badge list onto the tokens the chips use. */
export function canonicaliseBadges(tokens: readonly string[]): string[] {
  const known = new Set(QUALITY_BADGE_OPTIONS.map(o => o.id));
  const out: string[] = [];
  for (const raw of tokens) {
    const tok = raw.trim().toLowerCase();
    if (!tok) continue;
    const id = QUALITY_BADGE_ALIASES[tok] ?? tok;
    // A token with no tile is a v2 feature word, not a quality badge. Dropping
    // it here keeps the count pill honest about what will actually be drawn.
    if (known.has(id) && !out.includes(id)) out.push(id);
  }
  return out;
}

/** Keep only string→number entries of a map field; drop anything malformed. */
function coerceNumberMap(value: unknown): Record<string, number> {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return {};
  const out: Record<string, number> = {};
  for (const [k, v] of Object.entries(value as Record<string, unknown>)) {
    if (typeof v === 'number' && Number.isFinite(v) && v >= 0) out[k] = v;
  }
  return out;
}

/** Keep only string→string entries of a map field; drop anything malformed. */
function coerceStringMap(value: unknown): Record<string, string> {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return {};
  const out: Record<string, string> = {};
  for (const [k, v] of Object.entries(value as Record<string, unknown>)) {
    if (typeof v === 'string') out[k] = v;
  }
  return out;
}

/**
 * Fill any missing/invalid fields of a partial config from the defaults. Array
 * fields are validated explicitly — malformed stored/shared data (e.g.
 * `ratings: "imdb"` or `badges: {}`) would otherwise crash the controls that
 * call array methods on them.
 */
function coerceConfig(raw: unknown): ConfigState {
  if (!raw || typeof raw !== 'object') return { ...DEFAULT_CONFIG };
  const input = raw as Partial<Record<keyof ConfigState, unknown>>;
  return {
    ...DEFAULT_CONFIG,
    ...(raw as Partial<ConfigState>),
    ratings: coerceStringArray(input.ratings, DEFAULT_CONFIG.ratings),
    ratingsMovie: coerceStringArray(input.ratingsMovie, []),
    ratingsSeries: coerceStringArray(input.ratingsSeries, []),
    ratingsAnime: coerceStringArray(input.ratingsAnime, []),
    badges: canonicaliseBadges(coerceStringArray(input.badges, DEFAULT_CONFIG.badges)),
    ratingProviderOverrides: coerceStringMap(input.ratingProviderOverrides),
    genreFamilyColors: coerceStringMap(input.genreFamilyColors),
  ratingMinVotes: Boolean(input.ratingMinVotes),
  ratingMinVotesBySource: coerceNumberMap(input.ratingMinVotesBySource),
    ratingProviderWeights: coerceNumberMap(input.ratingProviderWeights),
    ratingProviderIconScale: coerceNumberMap(input.ratingProviderIconScale),
    ratingProviderIconUrl: coerceStringMap(input.ratingProviderIconUrl),
    ringCriticsPriority: coerceStringArray(input.ringCriticsPriority, []),
    ringAudiencePriority: coerceStringArray(input.ringAudiencePriority, []),
    providersAllow: coerceStringArray(input.providersAllow, []),
  };
}

/** Seed all four surfaces from one flat config (legacy → per-surface). */
export function cloneToAllSurfaces(cfg: ConfigState): SurfaceConfigs {
  return {
    poster:    { ...cfg },
    backdrop:  { ...cfg },
    thumbnail: { ...cfg },
    logo:      { ...cfg },
  };
}

/**
 * Build the stored profile config — the per-surface envelope. Saved profiles use
 * `{ v, surfaces: { poster, backdrop, thumbnail, logo } }` so every surface
 * renders with its own settings under a single profile key.
 */
export function toStoredConfig(configs: SurfaceConfigs): Record<string, unknown> {
  return {
    v: STORED_CONFIG_VERSION,
    surfaces: {
      poster:    configs.poster,
      backdrop:  configs.backdrop,
      thumbnail: configs.thumbnail,
      logo:      configs.logo,
    },
  };
}

/**
 * Parse a stored profile config back into per-surface state. Accepts both the
 * per-surface envelope and a legacy flat config (applied to every surface), so
 * profiles and share links saved before per-surface settings keep working.
 */
export function fromStoredConfig(raw: unknown): SurfaceConfigs {
  if (raw && typeof raw === 'object' && 'surfaces' in raw) {
    const surfaces = ((raw as { surfaces?: Record<string, unknown> }).surfaces) ?? {};
    return {
      poster:    coerceConfig(surfaces.poster),
      backdrop:  coerceConfig(surfaces.backdrop),
      thumbnail: coerceConfig(surfaces.thumbnail),
      logo:      coerceConfig(surfaces.logo),
    };
  }
  // Legacy flat config — apply uniformly to every surface.
  return cloneToAllSurfaces(coerceConfig(raw));
}

// ── Utilities ─────────────────────────────────────────────────────────────────

export function readSession<T>(key: string, fallback: T): T {
  if (typeof window === 'undefined') return fallback;
  try {
    const raw = sessionStorage.getItem(key);
    return raw ? (JSON.parse(raw) as T) : fallback;
  } catch { return fallback; }
}

// ── Shareable links ───────────────────────────────────────────────────────────
// The full configurator state travels in the URL hash (#c=…) so a look can be
// shared or bookmarked. base64url keeps it copy-paste safe in chat apps.

export interface ShareState {
  t: MediaType;
  id: string;
  title: string;
  cfgs: SurfaceConfigs;
}

export function encodeShare(state: ShareState): string {
  const json = JSON.stringify(state);
  const bytes = new TextEncoder().encode(json);
  let bin = '';
  bytes.forEach(b => { bin += String.fromCharCode(b); });
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

export function decodeShare(fragment: string): ShareState | null {
  try {
    const b64 = fragment.replace(/-/g, '+').replace(/_/g, '/');
    const bytes = Uint8Array.from(atob(b64), c => c.charCodeAt(0));
    const parsed = JSON.parse(new TextDecoder().decode(bytes)) as
      Partial<ShareState> & { cfg?: unknown; cfgs?: unknown };
    if (!parsed || typeof parsed.id !== 'string') return null;
    // Accept the per-surface shape (cfgs) and the legacy single-config shape
    // (cfg, applied to every surface) so older links still resolve.
    const hasCfgs = !!parsed.cfgs && typeof parsed.cfgs === 'object';
    const hasCfg = !!parsed.cfg && typeof parsed.cfg === 'object';
    if (!hasCfgs && !hasCfg) return null;
    const cfgs = hasCfgs
      ? fromStoredConfig({ surfaces: parsed.cfgs })
      : cloneToAllSurfaces(coerceConfig(parsed.cfg));
    const t = typeof parsed.t === 'string' && MEDIA_TYPES.some(m => m.id === parsed.t)
      ? (parsed.t as MediaType)
      : 'poster';
    return {
      t,
      id: parsed.id,
      title: typeof parsed.title === 'string' ? parsed.title : parsed.id,
      cfgs,
    };
  } catch {
    return null;
  }
}

export function normalizeError(e: unknown): string {
  const text = (e as Error).message ?? 'Unknown error';
  if (text.includes('Failed to fetch') || text.includes('NetworkError'))
    return msg('Could not reach the backend.');
  return text;
}

// The preview URL a first visit asks for. Built from the same constants the
// client uses, so a change to DEFAULT_CONFIG or ALWAYS_SEND cannot leave a
// preloaded URL pointing at an image the page will not display.
export function defaultPreviewPayload(): string {
  const payload: Record<string, unknown> = {};
  for (const key of Object.keys(DEFAULT_CONFIG) as (keyof ConfigState)[]) {
    if (ALWAYS_SEND.has(key as string)) payload[key as string] = DEFAULT_CONFIG[key];
  }
  return JSON.stringify(payload);
}
