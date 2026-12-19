'use client';

import { useEffect, useRef, useState } from 'react';
import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';
import { fetchTemplates, type Template } from '@/lib/api';
import { BRAND_DISCORD_URL } from '@/lib/brand';
import type { ConfiguratorState } from '../configurator-state';
import { Icon } from './icons';

const TOUR_URL = 'https://media.ibbylabs.dev/xrdb/v4-launch-20261219.mp4';

/** A 27-second tour. Nothing downloads until it is tapped. */
function Tour() {
  const t = useT();
  const [open, setOpen] = useState(false);
  const [failed, setFailed] = useState(false);
  const video = useRef<HTMLVideoElement>(null);
  // The button that was focused is gone once the video replaces it.
  useEffect(() => { if (open) video.current?.focus(); }, [open]);
  if (open && failed) {
    return (
      <div className="notice warn" role="status">
        <span className="ico"><Icon name="i-warn" /></span>
        <div>
          <h2>{t('The Video Did Not Load')}</h2>
          <p><a href={TOUR_URL} target="_blank" rel="noreferrer">{t('Open the video in a new tab')}</a></p>
        </div>
      </div>
    );
  }
  if (open) {
    return (
      <div className="tour panel">
        <video ref={video} className="tour-video" src={TOUR_URL} poster="/xrdb-tour.jpg" controls autoPlay playsInline width={1280} height={720} aria-label={t('XRDB tour')} onError={() => setFailed(true)} />
      </div>
    );
  }
  return (
    <button type="button" className="tour panel tour-btn" onClick={() => setOpen(true)}>
      <span className="tour-thumb" aria-hidden="true">
        {/* eslint-disable-next-line @next/next/no-img-element */}
        <img src="/xrdb-tour.jpg" alt="" width={640} height={360} loading="lazy" decoding="async" />
        <span className="tour-play"><svg viewBox="0 0 24 24" fill="currentColor"><path d="M8 5.5v13l11-6.5z" /></svg></span>
      </span>
      <span className="tour-text"><b>{t('See It in Action')}</b><small>{t('Video')} · 0:27</small></span>
    </button>
  );
}

const CATEGORY_LABELS: Record<string, string> = {
  minimal: msg('Minimal'), detailed: msg('Detailed'), cinema: msg('Cinema'), streaming: msg('Streaming'),
};

/** ⌘ on Apple platforms, Ctrl elsewhere. */
function useModKey(): string {
  const [mod, setMod] = useState('Ctrl');
  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    if (/Mac|iPhone|iPad/.test(navigator.platform || navigator.userAgent)) setMod('⌘');
  }, []);
  return mod;
}

function Templates({ s }: { s: ConfiguratorState }) {
  const t = useT();
  const [templates, setTemplates] = useState<Template[] | null>(null);
  const [error, setError] = useState('');
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    let live = true;
    fetchTemplates()
      .then(list => { if (live) { setTemplates(list); setError(''); } })
      .catch((e: unknown) => {
        console.error('Could not load the templates', e);
        if (live) setError((e as Error).message);
      });
    return () => { live = false; };
  }, [attempt]);

  if (error) {
    return (
      <div className="notice warn" role="status">
        <span className="ico"><Icon name="i-warn" /></span>
        <div>
          <h2>{t('Templates Did Not Load')}</h2>
          <p>{t('Every setting is still here in the sections. Try again in a moment.')}</p>
          <div className="acts"><button type="button" onClick={() => { setError(''); setTemplates(null); setAttempt(a => a + 1); }}>{t('Try Again')}</button></div>
        </div>
      </div>
    );
  }
  return (
    <div className="tpl scroll-row" data-field="action:applyTemplate" role="group" aria-label={t('Templates')} aria-busy={templates === null}>
      {templates === null
        ? [0, 1, 2, 3, 4, 5].map(i => (
          <div key={i} className="tpl-sk" aria-hidden="true">
            <span className="sk-block" style={{ width: '40%', height: 10 }} />
            <span className="sk-block" style={{ width: '70%', height: 16 }} />
            <span className="sk-block" style={{ width: '90%', height: 10 }} />
          </div>
        ))
        : templates.map(tpl => (
          <button key={tpl.id} type="button" aria-pressed={s.appliedTemplate === tpl.id} onClick={() => s.applyTemplate(tpl, templates)}>
            <small>{CATEGORY_LABELS[tpl.category] ? t(CATEGORY_LABELS[tpl.category]) : tpl.category}</small>
            <b>{tpl.name}</b>
            <span>{tpl.description}</span>
          </button>
        ))}
    </div>
  );
}

export function StartSection({ s }: { s: ConfiguratorState }) {
  const t = useT();
  const mod = useModKey();
  return (
    <>
      <Tour />

      <details className="glossary panel howto" open data-field="help:howItWorks">
        <summary>{t('New to XRDB? How This Works')}</summary>
        <ol className="steps-list">
          <li><span><b>{t('Find a title.')}</b> {t('Search by name, or paste an IMDb or TMDB ID.')}</span></li>
          <li><span><b>{t('Adjust the controls.')}</b> {t('The preview updates live.')}
            <span className="kbd-hint"> {t('Undo any change with')} <span className="keys"><kbd>{mod}</kbd> <kbd>Z</kbd></span>.</span></span></li>
          <li><span><b>{t('Each surface is styled on its own.')}</b> {t('Poster, backdrop, thumbnail and logo. Use Copy to All Surfaces to match them.')}</span></li>
          <li><span><b>{t('Save a profile')}</b> {t('to get a config key, then open Install to use it in your media setup.')}</span></li>
        </ol>
        <p className="hint">
          {t('Full guide in')} <a href="/help">{t('Help')}</a>. {t('Stuck?')}{' '}
          <a href={BRAND_DISCORD_URL} target="_blank" rel="noreferrer">{t('Ask in the Discord')}</a>.
        </p>
      </details>

      <section aria-labelledby="tpl-head">
        <div className="sec-head"><h2 id="tpl-head">{t('Start From a Template')}</h2><p>{t('Applies to {surface}, the surface you are editing', { surface: s.mediaTypeLabel })}</p></div>
        <Templates s={s} />
      </section>

      <section className="panel kbd-only" aria-labelledby="kbd-head">
        <div className="panel-head"><div><h2 id="kbd-head">{t('Keyboard Shortcuts')}</h2></div></div>
        <div className="set" data-field="kbd:undoRedo">
          <div><b>{t('Undo and Redo')}</b><p className="hint">{t('Up to 50 changes, anywhere outside a text field.')}</p></div>
          <span className="keys"><kbd>{mod}</kbd> <kbd>Z</kbd> · <kbd>{mod}</kbd> <kbd>⇧</kbd> <kbd>Z</kbd></span>
        </div>
        <div className="set inline" data-field="kbd:focusSearch">
          <div><b>{t('Find a Title')}</b></div><span className="keys"><kbd>/</kbd></span>
        </div>
      </section>

    </>
  );
}
