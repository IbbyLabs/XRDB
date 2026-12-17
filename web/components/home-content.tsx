'use client';

import Link from 'next/link';
import { useEffect, useState } from 'react';
import { BRAND_DISCORD_DM_URL, BRAND_DISCORD_URL, BRAND_GITHUB_URL, BRAND_SUPPORT_URL } from '@/lib/brand';
import { renderUrl } from '@/lib/api';
import { getRenderKey } from '@/lib/render-key';
import { useT } from '@/lib/i18n';
import { defaultPreviewPayload } from '@/components/configurator-types';
import { PublicInstanceCard } from '@/components/public-instance-card';
import { Icon } from './v4/icons';

const SHELF = [
  { id: 'tt0468569', title: 'The Dark Knight' },
  { id: 'tt11126994', title: 'Arcane' },
  { id: 'tt15239678', title: 'Dune: Part Two' },
];

/** A real render of a title with the default look, behind a skeleton until it lands. */
function ShelfPoster({ id, title }: { id: string; title: string }) {
  const t = useT();
  const [state, setState] = useState<'loading' | 'ready' | 'failed'>('loading');
  const [src, setSrc] = useState('');
  // The render key lives in browser storage, so the URL is built after mount.
  // eslint-disable-next-line react-hooks/set-state-in-effect
  useEffect(() => { setSrc(renderUrl('poster', id, defaultPreviewPayload(), getRenderKey())); }, [id]);
  return (
    <div className="shelf-art">
      {state === 'loading' && <span className="sk-block" role="status" aria-label={t('Loading {title}', { title })} />}
      {state === 'failed'
        ? <div className="shelf-ph" role="img" aria-label={title}><Icon name="i-image" /><span>{title}</span></div>
        : src && (
          // eslint-disable-next-line @next/next/no-img-element
          <img src={src} alt={t('{title}, rendered with the default look', { title })} decoding="async"
            className={state === 'ready' ? undefined : 'is-loading'}
            onLoad={() => setState('ready')}
            onError={() => { console.warn('A home page render failed', id); setState('failed'); }} />
        )}
    </div>
  );
}

export function HomeContent() {
  const t = useT();
  return (
    <div className="pg home">
      <section className="home-hero" aria-labelledby="home-h">
        <div>
          <h1 id="home-h"><span>X</span>RDB</h1>
          <p className="long">e<span>X</span>tended Ratings DataBase</p>
          <p className="lede">{t('Ratings overlays and artwork for your media library.')}</p>
          <div className="home-acts">
            <Link className="btn btn-ink btn-lg" href="/configurator">{t('Open Configurator')}</Link>
            <a className="btn btn-tint btn-lg" href="#how">{t('How It Works')}</a>
          </div>
        </div>
        <figure className="shelf">
          <div className="shelf-row">
            {SHELF.map(s => <ShelfPoster key={s.id} {...s} />)}
          </div>
          <figcaption className="shelf-cap"><span>{t('Rendered live with the default look')}</span><span>{t('Ratings, age and quality badges')}</span></figcaption>
        </figure>
      </section>

      <PublicInstanceCard />

      <section className="home-sec" id="how" aria-labelledby="how-h">
        <h2 id="how-h">{t('How It Works')}</h2>
        <div className="steps3">
          <div className="card"><small>{t('Step 1')}</small><h3>{t('Pick a Look')}</h3><p>{t('Start from a template, then change anything. The preview updates as you go.')}</p></div>
          <div className="card"><small>{t('Step 2')}</small><h3>{t('Save a Profile')}</h3><p>{t('A username and password keep your look, and give you a config key.')}</p></div>
          <div className="card"><small>{t('Step 3')}</small><h3>{t('Install It')}</h3><p>{t('One click into AIOMetadata, or add XRDB to Stremio directly.')}</p></div>
        </div>
        <p className="hint">
          {t('Want the details?')} <Link href="/help">{t('Read the Help')}</Link>.
        </p>
      </section>

      <section className="home-sec" aria-labelledby="close-h">
        <div className="close">
          <div>
            <h2 id="close-h">{t('Something broken? Got an idea?')}</h2>
            <p>{t('One person builds XRDB. Bugs, requests and plain questions all land in the same place, and they get read.')}</p>
          </div>
          <div className="reach">
            <a className="primary" href={BRAND_DISCORD_URL} target="_blank" rel="noreferrer"><Icon name="i-discord" /><div><b>{t('Join the Discord')}</b><span>{t('Community, bugs and requests')}</span></div></a>
            <a href={BRAND_DISCORD_DM_URL} target="_blank" rel="noreferrer"><Icon name="i-dm" /><div><b>{t('Send a DM')}</b><span>{t('@ibbys89 on Discord')}</span></div></a>
            <a href={BRAND_GITHUB_URL} target="_blank" rel="noreferrer"><Icon name="i-gh" /><div><b>GitHub</b><span>{t('Source and issues')}</span></div></a>
            <a href={BRAND_SUPPORT_URL} target="_blank" rel="noreferrer"><Icon name="i-kofi" /><div><b>{t('Support on Ko-fi')}</b><span>{t('Keeps the servers on')}</span></div></a>
          </div>
        </div>
      </section>
    </div>
  );
}
