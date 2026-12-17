'use client';

import { useEffect, useId, useRef, useState } from 'react';
import { useT } from '@/lib/i18n';
import { MEDIA_TYPES, SIZE_OPTIONS } from '../configurator-types';
import { EPISODE_ID_RE, type ConfiguratorState } from '../configurator-state';
import { useMediaSearch } from '../media-search';
import { FRAMES, SOURCE_ASPECT, shownShare } from '../nuvio-frame';
import { ArtworkButton } from './artwork-picker';
import { Icon } from './icons';

const ASPECT_LABEL: Record<string, string> = { '2/3': '2:3', '16/9': '16:9', '4/1': '4:1' };

/** "just now", "12 s ago", "3 min ago", refreshed while on screen. */
function useRenderedAgo(at: number | null): string {
  const t = useT();
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (!at) return;
    const id = setInterval(() => setNow(Date.now()), 15000);
    return () => clearInterval(id);
  }, [at]);
  if (!at) return '';
  const s = Math.max(0, Math.round((now - at) / 1000));
  if (s < 15) return t('Rendered just now');
  if (s < 60) return t('Rendered {n} s ago', { n: s });
  return t('Rendered {n} min ago', { n: Math.round(s / 60) });
}

function Stage({ s, onOpenInstall }: { s: ConfiguratorState; onOpenInstall: () => void }) {
  const t = useT();
  const aspect = MEDIA_TYPES.find(m => m.id === s.mediaType)?.aspect ?? '2/3';
  const surface = s.mediaTypeLabel;
  let body;
  if (s.imgError && s.previewNeedsKey) {
    body = (
      <div className="pv-state key" role="status" data-field="preview:errorNeedsKey">
        <Icon name="i-key" />
        <b>{t('This Instance Needs Its API Key')}</b>
        <p>{t('Enter the key under Install and the preview will load.')}</p>
        <button type="button" className="btn btn-tint" onClick={onOpenInstall} data-field="action:openInstall">{t('Open Install')}</button>
      </div>
    );
  } else if (s.imgError) {
    body = (
      <div className="pv-state err" role="status" data-field="preview:errorGeneric">
        <Icon name="i-warn" />
        <b>{t('Preview Unavailable')}</b>
        <p>{t('Check the backend is running. Your settings are kept.')}</p>
      </div>
    );
  } else {
    const loading = !s.previewSrc || s.imgLoading;
    body = (
      <>
        {loading && <span className="sk-block pv-sk" role="status" aria-label={t('Loading the preview')} />}
        {s.previewSrc && (
          /* eslint-disable-next-line @next/next/no-img-element */
          <img key={s.previewKey} src={s.previewSrc} alt={t('{type} preview of {title}', { type: surface, title: s.mediaTitle })}
            className={loading ? 'is-loading' : undefined} decoding="async"
            onLoad={s.onPreviewLoad} onError={s.onPreviewError} />
        )}
        {s.previewPending && <span className="updating" aria-hidden="true"><i />{t('Updating')}</span>}
      </>
    );
  }
  return (
    <div className="pv-frame" data-field="preview:image">
      <div className="pv-art" style={{ aspectRatio: aspect }}>{body}</div>
    </div>
  );
}

function TitleFinder({ s }: { s: ConfiguratorState }) {
  const {
    t, uid, query, setQuery, results, open, setOpen, activeIndex, setActiveIndex, searching, shuffling, pins,
    wrapRef, inputRef, optionId, runSearch, selectResult, onInputKeyDown, shuffle, isPinned, togglePin, unpin,
  } = useMediaSearch({
    mediaId: s.mediaId, mediaTitle: s.mediaTitle, onSelect: s.handleMediaSelect,
    onError: message => s.flash('error', message),
  });
  return (
    <div className="pv-find" ref={wrapRef}>
      <label className="search" data-field="mediaId">
        <Icon name="i-search" />
        <span className="sr">{t('Find a Title')}</span>
        <input ref={inputRef} type="search" value={query} autoComplete="off" spellCheck={false}
          placeholder={t('Find a title or paste an ID')}
          onChange={e => { setQuery(e.target.value); runSearch(e.target.value); }}
          onKeyDown={onInputKeyDown} onFocus={() => { if (results.length > 0) setOpen(true); }}
          role="combobox" aria-expanded={open} aria-controls={`${uid}-results`} aria-autocomplete="list"
          aria-activedescendant={open && activeIndex >= 0 ? optionId(activeIndex) : undefined} />
        <kbd className="kbd-hint" data-field="kbd:focusSearch" aria-hidden="true">/</kbd>
      </label>
      {searching && <p className="hint" role="status">{t('Searching…')}</p>}
      {open && (
        <ul id={`${uid}-results`} className="pv-results" role="listbox" aria-label={t('Search results')}>
          {results.map((hit, i) => (
            <li key={`${hit.mediaType}-${hit.tmdbId}`}>
              <button type="button" id={optionId(i)} role="option" aria-selected={i === activeIndex}
                onMouseMove={() => setActiveIndex(i)} onClick={() => void selectResult(hit)}>
                <b>{hit.title}</b>
                <small>{hit.year > 0 && `${hit.year} · `}{hit.mediaType === 'tv' ? t('Series') : t('Movie')}</small>
              </button>
            </li>
          ))}
        </ul>
      )}
      <div className="pv-title">
        <b data-field="preview:currentTitle" title={s.mediaId}>{s.mediaTitle || s.mediaId}</b>
        <ArtworkButton s={s} />
        <button type="button" className="btn btn-tint" aria-pressed={isPinned} onClick={togglePin} data-field="action:pinTitle"
          aria-label={isPinned ? t('Unpin this title') : t('Pin this title')}>
          <Icon name="i-pin" />{isPinned ? t('Pinned') : t('Pin')}
        </button>
        <button type="button" className={`btn btn-tint${shuffling ? ' is-busy' : ''}`} onClick={() => void shuffle()} disabled={shuffling}
          data-field="action:shuffle" aria-label={t('Shuffle to a trending title')}>
          <Icon name="i-shuffle" />{t('Shuffle')}
        </button>
      </div>
      {pins.length > 0 && (
        <ul className="pv-pins" data-field="action:pinnedChips" aria-label={t('Pinned titles')}>
          {pins.map(p => (
            <li key={p.id} className={p.id === s.mediaId ? 'on' : undefined}>
              <button type="button" onClick={() => s.handleMediaSelect(p.id, p.title)} title={p.id}
                aria-current={p.id === s.mediaId ? 'true' : undefined}>{p.title}</button>
              <button type="button" className="x" onClick={() => unpin(p.id)} aria-label={t('Unpin {title}', { title: p.title })}>
                <Icon name="i-close" />
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}

function Episode({ s }: { s: ConfiguratorState }) {
  const t = useT();
  if (s.mediaType !== 'thumbnail' || EPISODE_ID_RE.test(s.mediaId)) return null;
  return (
    <fieldset className="pv-episode" data-field="previewEpisode">
      <legend>{t('Preview Episode')}</legend>
      <label><span>{t('Season')}</span>
        <input className="input" type="number" inputMode="numeric" min={0} max={99} value={s.previewEpisode.season}
          onChange={e => s.setPreviewEpisode(p => ({ ...p, season: Math.max(0, Number(e.target.value) || 0) }))} />
      </label>
      <label><span>{t('Episode')}</span>
        <input className="input" type="number" inputMode="numeric" min={1} max={999} value={s.previewEpisode.episode}
          onChange={e => s.setPreviewEpisode(p => ({ ...p, episode: Math.max(1, Number(e.target.value) || 1) }))} />
      </label>
      <p className="hint">{t('Thumbnails are episode artwork. A movie falls back to its own artwork.')}</p>
    </fieldset>
  );
}

function Nuvio({ s }: { s: ConfiguratorState }) {
  const t = useT();
  const [frameId, setFrameId] = useState('');
  const source = SOURCE_ASPECT[s.mediaType];
  const frames = FRAMES.filter(f => f.surfaces.includes(s.mediaType));
  const frame = frames.find(f => f.id === frameId);
  if (!source || frames.length === 0) {
    return <p className="hint pv-nuvio-none" data-field="preview:nuvioFrame">{t('See It in Nuvio covers posters, backdrops and thumbnails.')}</p>;
  }
  return (
    <div className="pv-nuvio-wrap">
      <label className="pv-nuvio">
        <span>{t('See It in Nuvio')}</span>
        <span className="select" data-field="preview:nuvioFrame">
          <select value={frame?.id ?? ''} onChange={e => setFrameId(e.target.value)}>
            <option value="">{t('Off')}</option>
            {frames.map(f => <option key={f.id} value={f.id}>{t(f.label)}</option>)}
          </select>
          <Icon name="i-chev" />
        </span>
      </label>
      {frame && s.previewSrc && !s.imgError && (
        <figure className="nuvio-card reveal">
          <div className="nuvio-crop" style={{ aspectRatio: String(frame.aspect) }}>
            {/* eslint-disable-next-line @next/next/no-img-element */}
            <img src={s.previewSrc} alt={t('{surface} as Nuvio crops it', { surface: s.mediaTypeLabel })} decoding="async" />
          </div>
          <figcaption className="hint">{shownShare(t, source, frame.aspect)}</figcaption>
        </figure>
      )}
    </div>
  );
}

/**
 * Undo. Holding it, right-clicking it or Shift-clicking it undoes every change
 * since the loaded profile was opened, and the toast that confirms it offers Undo.
 */
function UndoButton({ s, revertAll, canRevertAll }: { s: ConfiguratorState; revertAll?: () => void; canRevertAll: boolean }) {
  const t = useT();
  const hintId = useId();
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const held = useRef(false);
  useEffect(() => () => { if (timer.current) clearTimeout(timer.current); }, []);
  const clear = () => { if (timer.current) clearTimeout(timer.current); timer.current = null; };
  const all = () => {
    held.current = true;
    if (canRevertAll && revertAll) revertAll();
    else s.flash('info', t('Nothing to undo since this profile was opened.'));
  };
  const hint = canRevertAll ? t('Hold, right-click or Shift-click to undo every change since this profile was opened.') : '';
  return (
    <span data-field="action:revert" className="undo-hold">
      <button type="button" className="icon-btn tint" data-field="action:undo" aria-label={t('Undo')} aria-describedby={hint ? hintId : undefined}
        title={canRevertAll ? `${t('Undo the last change')}. ${hint}` : t('Undo the last change')}
        disabled={!s.canUndo && !canRevertAll}
        onPointerDown={e => { if (e.button !== 0) return; held.current = false; clear(); timer.current = setTimeout(all, 600); }}
        onPointerUp={clear} onPointerLeave={clear} onPointerCancel={clear}
        onContextMenu={e => { e.preventDefault(); clear(); all(); }}
        onClick={e => {
          if (held.current) { held.current = false; return; }
          if (e.shiftKey) { all(); held.current = false; return; }
          if (s.canUndo) s.undo();
          else s.flash('info', hint);
        }}>
        <Icon name="i-undo" />
      </button>
      {hint && <span id={hintId} className="sr">{hint}</span>}
    </span>
  );
}

export function Preview({ s, onOpenInstall, inSheet, revertAll, canRevertAll = false }: {
  s: ConfiguratorState; onOpenInstall: () => void; inSheet?: boolean; revertAll?: () => void; canRevertAll?: boolean;
}) {
  const t = useT();
  const surface = MEDIA_TYPES.find(m => m.id === s.mediaType);
  const size = SIZE_OPTIONS.find(o => o.id === s.config.size)?.label ?? s.config.size;
  const ago = useRenderedAgo(s.renderedAt);
  return (
    <div className={`pv${inSheet ? ' in-sheet' : ''}`}>
      <div className="seg pv-surface" role="group" aria-label={t('Surface')} data-field="mediaType">
        {MEDIA_TYPES.map(m => (
          <button key={m.id} type="button" aria-pressed={s.mediaType === m.id} onClick={() => s.setMediaType(m.id)}>{t(m.label)}</button>
        ))}
      </div>
      <Stage s={s} onOpenInstall={onOpenInstall} />
      <div className="pv-cap">
        <span>{s.mediaTypeLabel} · <b>{t(size)}</b>, {ASPECT_LABEL[surface?.aspect ?? '2/3']}</span>
        <span aria-live="polite">{s.previewPending ? t('Updating…') : s.imgError ? t('Not rendered') : ago}</span>
      </div>
      <div className="pv-acts">
        <a className="btn btn-tint" href={s.previewSrc || undefined} target="_blank" rel="noreferrer" data-field="action:fullSize"
          aria-disabled={!s.previewSrc}><Icon name="i-expand" />{t('Full Size')}</a>
        <button type="button" className={`btn btn-tint${s.shareState === 'copied' ? ' is-copied' : ''}`} onClick={() => void s.shareLook()}
          data-field="action:shareLook">
          <Icon name={s.shareState === 'copied' ? 'i-check' : 'i-link'} />
          <span aria-live="polite">{s.shareState === 'copied' ? t('Link Copied') : s.shareState === 'failed' ? t('Copy Failed') : t('Share This Look')}</span>
        </button>
        <span className="ur">
        <UndoButton s={s} revertAll={revertAll} canRevertAll={canRevertAll} />
        <button type="button" className="icon-btn tint" onClick={s.redo} disabled={!s.canRedo}
          aria-label={t('Redo')} title={t('Redo')} data-field="action:redo"><Icon name="i-redo" /></button>
        </span>
      </div>
      <TitleFinder s={s} />
      <Episode s={s} />
      <Nuvio s={s} />
    </div>
  );
}
