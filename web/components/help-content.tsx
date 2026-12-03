'use client';

import { BRAND_DISCORD_URL, BRAND_GITHUB_URL, BRAND_SUPPORT_URL } from '@/lib/brand';
import { useT, useRich } from '@/lib/i18n';
import type { RichTags } from '@/lib/i18n';
import { ReadPage } from './v4/pages/read';

const MARKUP: RichTags = {
  b: c => <strong>{c}</strong>,
  i: c => <em>{c}</em>,
  code: c => <code>{c}</code>,
};

const LINKS: RichTags = {
  discord: c => <a href={BRAND_DISCORD_URL} target="_blank" rel="noreferrer">{c}</a>,
  github: c => <a href={BRAND_GITHUB_URL} target="_blank" rel="noreferrer">{c}</a>,
  support: c => <a href={BRAND_SUPPORT_URL} target="_blank" rel="noreferrer">{c}</a>,
};

export function HelpContent() {
  const t = useT();
  const rich = useRich();
  const terms = (rows: [string, string][]) => (
    <dl className="terms">
      {rows.map(([term, def]) => <div key={term}><dt>{term}</dt><dd>{def}</dd></div>)}
    </dl>
  );
  return (
    <ReadPage
      title={t('Help and Documentation')}
      lede={t('How XRDB overlays your media artwork, and how to dial in a look.')}
      sections={[
        { id: 'what', title: t('What XRDB Does'), body: (
          <p>{t('XRDB sits in front of your media library and re-renders artwork — posters, backdrops, thumbnails and logos — with overlays: ratings, quality badges, genre and age labels, a trending tag, and aggregate or score-based presentations. You design a look once in the configurator and every image your setup requests is rendered to match.')}</p>
        ) },
        { id: 'workflow', title: t('The Workflow'), body: (
          <>
            <ol>
              <li>{rich('<b>Find a title</b> — search by name, or paste an IMDb (<code>tt…</code>) or TMDB ID.', MARKUP)}</li>
              <li>{rich('<b>Adjust the controls</b> — the preview updates live. Undo any change with Ctrl/Cmd+Z.', MARKUP)}</li>
              <li>{rich('<b>Style each surface</b> — poster, backdrop, thumbnail and logo are configured separately; use <i>Copy to all surfaces</i> to match them.', MARKUP)}</li>
              <li>{rich('<b>Save a profile</b> to get a short config key, then open <i>Install</i> to wire it into your media setup. You can also share a link that carries the exact look.', MARKUP)}</li>
            </ol>
            <p data-field="persist:session">
              {t('A reload keeps your surface, title and all four surfaces in that tab. Pins, recent profiles and the fine tuning switch stay in the browser.')}
            </p>
          </>
        ) },
        { id: 'sources', title: t('Artwork Sources'), body: (
          <>
            {terms([
              ['TMDB', t('The Movie Database — broad, reliable poster coverage.')],
              ['Fanart.tv', t('High-resolution, often textless artwork.')],
              ['Cinemeta', t("Stremio's Cinemeta catalogue artwork.")],
              ['OMDb', t('OMDb poster art; posters only, and needs an OMDb API key')],
              ['Kitsu', t('Kitsu anime artwork, for anime titles')],
              ['MediUX', t('MediUX community sets; needs a MediUX key on the server or your profile')],
              [t('Random'), t('Pick a different source on each render.')],
            ])}
            <p>{rich('<i>Text on poster</i> chooses how much title text the artwork carries: <i>Original</i> keeps it, <i>Clean</i> prefers minimal text, and <i>Textless</i> prefers none.', MARKUP)}</p>
          </>
        ) },
        { id: 'ratings', title: t('Rating Presentation'), body: (
          <>
            {terms([
              [t('Standard'), t('A row of individual rating badges.')],
              [t('Minimal'), t('One pill with the overall average score.')],
              [t('Dual'), t('Critics score on top, audience score below.')],
              [t('Score bar'), t('A full-width bar coloured by the average score.')],
              [t('Editorial'), t('Magazine style: a genre label over a large score.')],
              [t('Hidden'), t('No ratings on that surface.')],
            ])}
            <p>{t("A source only appears if it actually has a rating for that title — selecting it doesn't force it to show.")}</p>
          </>
        ) },
        { id: 'trouble', title: t('Troubleshooting'), body: terms([
          [t("A rating isn't showing"), t("The provider has no score for that title, or its API key isn't configured on this instance.")],
          [t("Search says it's unavailable"), t('The instance needs a TMDB key for search and shuffle.')],
          [t('“Preview unavailable”'), t("The backend that renders images isn't reachable — check it's running.")],
        ]) },
        { id: 'more', title: t('More Help'), body: (
          <p>{rich('Questions or a bug? Join the <discord>Discord</discord>, read the <github>source on GitHub</github>, or <support>support the project</support>.', LINKS)}</p>
        ) },
      ]}
    />
  );
}
