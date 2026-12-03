'use client';

import { useT } from '@/lib/i18n';
import type { ConfiguratorState } from '../configurator-state';
import { useTraktLink } from '../trakt-link';
import { Card, F, Fine, OnOff, Range, SetRow } from './controls';
import { Icon } from './icons';

function InfoLine() {
  const t = useT();
  return (
    <Card title={t('Info Line')} desc={t('Age rating, year and genre on one line at the foot of the artwork')} toggle="metaLine">
      <SetRow label={t('Age Rating in the Info Line')} layout="inline" hint={t('Separate from the Age Rating badge.')}>
        <OnOff k="metaLineAgeRating" label={t('Age Rating in the Info Line')} />
      </SetRow>
      <SetRow label={t('Genre in the Info Line')} layout="inline" hint={t('Separate from the Genre badge, so the genre need not show twice.')}>
        <OnOff k="metaLineGenre" label={t('Genre in the Info Line')} />
      </SetRow>
      <Fine note={t('3 settings')}>
        <F label={t('Scale (%)')}><Range k="metaLineScale" label={t('Info Line Scale (%)')} min={60} max={200} step={5} /></F>
        <F label={t('Offset X (px)')} hint={t('Blank stays centered.')}>
          <Range k="metaLineOffsetX" label={t('Info Line Offset X (px)')} min={-1200} max={1200} zeroIsDefault={false} />
        </F>
        <F label={t('Offset Y (px)')} hint={t('Blank stays at the foot.')}>
          <Range k="metaLineOffsetY" label={t('Info Line Offset Y (px)')} min={-1200} max={1200} zeroIsDefault={false} />
        </F>
      </Fine>
    </Card>
  );
}

function Trakt({ s, goTo }: { s: ConfiguratorState; goTo: (id: 'profile') => void }) {
  const t = useT();
  const p = s.loadedProfile;
  const { ready, phase, error, busy, link, unlink, cancel } = useTraktLink({
    profileId: p?.id, hasPassword: p?.hasPassword, password: p?.password,
  });
  let body;
  if (!ready) {
    body = (
      <>
        <p className="hint">{t('Save this config to a profile with a password, then link Trakt here.')}</p>
        <button type="button" className="btn btn-tint start" onClick={() => goTo('profile')}><Icon name="i-user" />{t('Open Profile')}</button>
      </>
    );
  } else if (phase.kind === 'loading') {
    body = <span className="sk-block trakt-sk" role="status" aria-label={t('Loading the Trakt link')} />;
  } else if (phase.kind === 'linking') {
    body = (
      <div className="trakt-code reveal">
        <p className="hint">{t('Enter this code at Trakt, then come back here.')}</p>
        <b className="code">{phase.start.userCode}</b>
        <div className="row-acts">
          <a className="btn btn-ink" href={phase.start.verificationUrl} target="_blank" rel="noreferrer"><Icon name="i-link" />{t('Open Trakt')}</a>
          <button type="button" className="btn btn-plain" onClick={cancel}>{t('Cancel')}</button>
        </div>
        <p className="hint" role="status">{t('Waiting for you to approve it on Trakt…')}</p>
      </div>
    );
  } else if (!phase.status.available) {
    body = <p className="hint">{t('This server is not set up to link Trakt accounts.')}</p>;
  } else if (phase.status.linked) {
    body = (
      <div className="row-acts reveal">
        <p className="hint">{t('Trakt is linked. Bars update within a few minutes of watching.')}</p>
        <button type="button" className="btn btn-tint" onClick={() => void unlink()} disabled={busy}>{t('Unlink Trakt')}</button>
      </div>
    );
  } else {
    body = (
      <div className="reveal">
        {phase.status.needsRelink && <p className="hint warn-text">{t('Trakt asked for the link to be made again.')}</p>}
        <button type="button" className="btn btn-ink start" onClick={() => void link()} disabled={busy}>
          <Icon name="i-link" />{busy ? t('Linking…') : t('Link Trakt')}
        </button>
      </div>
    );
  }
  return (
    <div className="set stack trakt" data-field="action:traktLink" aria-live="polite">
      <div><b>{t('Trakt')}</b></div>
      {error && <p className="hint warn-text" role="alert">{error}</p>}
      {body}
      <p className="hint">{t('XRDB uses Trakt but is not endorsed or certified by Trakt.')} <a href="/privacy">{t('Privacy')}</a></p>
    </div>
  );
}

function WatchedProgress({ s, goTo }: { s: ConfiguratorState; goTo: (id: 'profile') => void }) {
  const t = useT();
  const poster = s.mediaType === 'poster';
  return (
    <section className="panel" aria-labelledby="watched-head">
      <div className="card-head">
        <div><h2 id="watched-head">{t('Watched Progress')}<span className="tag">{t('Poster Only')}</span></h2>
          <p>{t('A bar along the bottom of movie posters, filled to how far you are on Trakt')}</p></div>
        <OnOff k="watchedProgress" label={t('Watched Progress')} disabled={!poster} />
      </div>
      <div className="set stack">
        <p className="hint">{poster
          ? t('Only install links that use your profile ID show it; your alias and shared links never do.')
          : t('Switch the preview to Poster to change this.')}</p>
      </div>
      <Trakt s={s} goTo={goTo} />
    </section>
  );
}

export function InfoSection({ s, goTo }: { s: ConfiguratorState; goTo: (id: 'profile') => void }) {
  return (
    <>
      <InfoLine />
      <WatchedProgress s={s} goTo={goTo} />
    </>
  );
}
