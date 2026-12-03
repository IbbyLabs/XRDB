'use client';

import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';

/** Request-level inputs an app or URL sets, which have no control here. Ids match v3-options.json. */
export const SET_BY_APPS: readonly { id: string; name: string; line: string }[] = [
  { id: 'api:lang', name: 'lang, language', line: msg('An app asks for artwork in a language for one image, over the profile’s own.') },
  { id: 'api:tmdbKey', name: 'tmdbKey', line: msg('An app sends its own TMDB key for that image.') },
  { id: 'api:cb', name: 'cb', line: msg('A cache buster an app adds to force a fresh render.') },
  { id: 'api:v', name: 'v', line: msg('The profile version, which XRDB writes into links so apps fetch an edit.') },
  { id: 'api:wp', name: 'wp', line: msg('Watched percent, written into Stremio poster links to refresh them.') },
  { id: 'api:pkt', name: 'pkt', line: msg('A preview token this configurator sends so the preview uses your profile’s keys.') },
  { id: 'api:inlineConfig', name: 'config={…}', line: msg('A whole config as JSON in the link, as the preview sends; otherwise config names a profile.') },
  { id: 'api:profileName', name: 'name', line: msg('A display name a script can store on a profile beside its username.') },
  { id: 'api:uuid', name: 'uuid', line: msg('Kept in old links; it only changes the cache key.') },
  { id: 'api:v2.imageText', name: 'imageText', line: msg('A v2 link’s text preference, read as Text on Poster.') },
  { id: 'api:v2.ratingStyle', name: 'ratingStyle', line: msg('A v2 link’s rating style, read as Badge Style.') },
  { id: 'api:v2.posterRatings', name: 'posterRatings', line: msg('A v2 link’s rating sources, renamed to today’s ids.') },
  { id: 'api:v2.posterRatingsLayout', name: 'posterRatingsLayout', line: msg('A v2 link’s ratings position.') },
  { id: 'api:legacyMediaId', name: 'imdb:tt….jpg', line: msg('v2 artwork paths with the imdb: prefix and a file extension.') },
  { id: 'api:legacyThumbnailPath', name: '/thumbnail/{id}/S1E1', line: msg('v2’s episode thumbnail path, still sent by apps set up for v2.') },
  { id: 'api:rpdbRoute', name: '/{key}/imdb/{resource}/{id}', line: msg('RPDB’s link shape, so moving from RPDB is a host swap.') },
  { id: 'api:rpdbIsValid', name: '/{key}/isValid', line: msg('The key check AIOStreams makes before using XRDB as a poster source.') },
];

export function SetByApps() {
  const t = useT();
  return (
    <section className="panel" aria-labelledby="apps-head">
      <div className="card-head">
        <div><h2 id="apps-head">{t('Set by Apps')}</h2><p>{t('Inputs an app or a link sets for one image. Nothing to configure here.')}</p></div>
      </div>
      <details className="fine">
        <summary>{t('Show the List')}<span className="n">{t('{n} inputs', { n: SET_BY_APPS.length })}</span></summary>
        <dl className="apps">
          {SET_BY_APPS.map(a => (
            <div key={a.id} data-api={a.id}>
              <dt><code>{a.name}</code></dt>
              <dd>{t(a.line)}</dd>
            </div>
          ))}
        </dl>
      </details>
    </section>
  );
}
