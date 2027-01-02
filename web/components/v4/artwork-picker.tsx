'use client';

import {
  createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode,
} from 'react';
import { useLang, useT } from '@/lib/i18n';
import {
  changeArtworkPicks, fetchArtworkChoices, loadArtworkPicks,
  type ArtworkChoice, type ArtworkPick, type ArtworkPickKey, type ArtworkPicksChange, type TitleArtwork,
} from '@/lib/artwork-picks';
import {
  ALL_LANGUAGES, MINE, NO_TEXT, activeLanguage, baseLanguage, inLanguage, languageCounts, languageUnknown, ownLanguage, type LanguageFilter,
} from '@/lib/artwork-filter';
import { LANG_OPTIONS } from '../configurator-types';
import { buildPreviewSrc, type ConfiguratorState } from '../configurator-state';
import { useMediaSearch } from '../media-search';
import { Icon } from './icons';
import { Toast } from './toast';

type Surface = ArtworkPick['surface'];
type OpenProfile = NonNullable<ConfiguratorState['loadedProfile']>;
const titleOf = (pick: ArtworkPick) => pick.title || pick.tmdbId;
const choiceId = (owner: OpenProfile, pick: ArtworkPick) => `${owner.id}:${pick.kind}:${pick.tmdbId}:${pick.surface}`;
type SourceFilter = 'all' | ArtworkChoice['source'];

const SURFACES: readonly { id: Surface; label: string; use: string }[] = [
  { id: 'poster', label: 'Poster', use: 'Use This Poster' },
  { id: 'backdrop', label: 'Backdrop', use: 'Use This Backdrop' },
  { id: 'logo', label: 'Logo', use: 'Use This Logo' },
];
const SOURCE_LABEL: Record<ArtworkChoice['source'], string> = { tmdb: 'TMDB', fanart: 'Fanart.tv', mediux: 'MediUX' };
const SOURCES: readonly ArtworkChoice['source'][] = ['tmdb', 'fanart', 'mediux'];
/** Your Choices gets a search box past this many picks. */
const SEARCH_FROM = 10;

export interface PickerTarget { id: string; title: string }

interface PicksCtx {
  /** A saved, unlocked profile is loaded, so picks can be stored. */
  enabled: boolean;
  locked: boolean;
  picks: ArtworkPick[];
  loading: boolean;
  /** The picker is open. */
  picking: boolean;
  open: (target?: PickerTarget, surface?: Surface) => void;
  remove: (pick: ArtworkPick) => Promise<void>;
}

const ArtworkPicksContext = createContext<PicksCtx | null>(null);

export function useArtworkPicks(): PicksCtx {
  const ctx = useContext(ArtworkPicksContext);
  if (!ctx) throw new Error('useArtworkPicks outside ArtworkPicksProvider');
  return ctx;
}

function samePick(a: ArtworkPickKey, b: ArtworkPickKey) {
  return a.kind === b.kind && a.tmdbId === b.tmdbId && a.surface === b.surface;
}

const keyOf = ({ kind, tmdbId, surface }: ArtworkPick): ArtworkPickKey => ({ kind, tmdbId, surface });

/** The browser's own name for a language, or the code in capitals. */
function browserName(code: string, lang: string): string {
  try {
    const name = new Intl.DisplayNames([lang], { type: 'language', fallback: 'none' }).of(code);
    if (name) return name.charAt(0).toLocaleUpperCase(lang) + name.slice(1);
  } catch {
    // Not a well-formed language code.
  }
  return code.toUpperCase();
}

/** Names a language code: "English", "Croatian" or "No text". */
function useLanguageName(): (code: string) => string {
  const t = useT();
  const lang = useLang();
  return useCallback(code => {
    const base = baseLanguage(code);
    if (!base) return t('No text');
    const known = LANG_OPTIONS.find(o => o.id === code.toLowerCase()) ?? LANG_OPTIONS.find(o => o.id === base);
    return known ? t(known.label) : browserName(base, lang);
  }, [t, lang]);
}

function choiceMeta(c: ArtworkChoice, t: (s: string, v?: Record<string, string | number>) => string): string {
  if (c.source === 'tmdb') {
    return c.votes ? t('{score} ★ · {n} votes', { score: (c.score ?? 0).toFixed(1), n: c.votes }) : t('No votes');
  }
  if (c.source === 'mediux') return c.likes ? t('{n} downloads', { n: c.likes }) : t('Community set');
  return c.likes === 1 ? t('1 like') : t('{n} likes', { n: c.likes ?? 0 });
}

/** The file a URL names, so two sizes of one TMDB image compare equal. */
function fileOf(url: string): string {
  const i = url.lastIndexOf('/');
  return i >= 0 ? url.slice(i + 1) : url;
}

export function ArtworkPicksProvider({ s, locked, children }: { s: ConfiguratorState; locked: boolean; children: ReactNode }) {
  const t = useT();
  const profile = s.loadedProfile;
  const enabled = profile !== null && !locked;
  const [picks, setPicks] = useState<ArtworkPick[]>([]);
  const [loading, setLoading] = useState(false);
  const loadedFor = useRef<string | null>(null);
  const [target, setTarget] = useState<{ target?: PickerTarget; surface: Surface } | null>(null);
  const profileRef = useRef(profile);
  useEffect(() => { profileRef.current = profile; });

  const profileId = profile?.id;
  const password = profile?.password;
  useEffect(() => {
    /* eslint-disable react-hooks/set-state-in-effect */
    loadedFor.current = null;
    setPicks([]);
    if (!profileId || locked) return;
    let live = true;
    setLoading(true);
    loadArtworkPicks(profileId, password || undefined)
      .then(list => { if (live) { loadedFor.current = profileId; setPicks(list); } })
      .catch(() => { if (live) s.flash('error', t('Could not load your artwork choices. Reload the page before choosing another.')); })
      .finally(() => { if (live) setLoading(false); });
    return () => { live = false; };
    /* eslint-enable react-hooks/set-state-in-effect */
  }, [profileId, password, locked]);

  // Choices that failed to save. Their error stays on screen until they save or it is dismissed.
  const failed = useRef(new Map<string, { title: string; reason: string }>());
  const failedNotice = useRef('');
  const showFailed = useCallback(() => {
    const all = [...failed.current.values()];
    failedNotice.current = `${[...new Set(all.map(f => f.title))].join(', ')}: ${all[all.length - 1].reason}`;
    s.flash('error', failedNotice.current);
  }, [s]);
  useEffect(() => {
    if (s.notice?.message !== failedNotice.current) failed.current.clear();
  }, [s.notice]);

  const saveChange = useCallback(async (owner: OpenProfile, change: ArtworkPicksChange, pick: ArtworkPick, done: string) => {
    try {
      const saved = await changeArtworkPicks(owner.id, change, owner.password || undefined);
      const latest = profileRef.current;
      if (latest?.id !== owner.id) return false;
      setPicks(saved.artworkPicks ?? []);
      s.setLoadedProfile({
        ...latest, versionToken: saved.versionToken, previewToken: saved.previewToken ?? latest.previewToken,
      });
      const retried = failed.current.delete(choiceId(owner, pick));
      if (!failed.current.size) s.flash('info', done);
      else if (retried) showFailed();
      return true;
    } catch (e) {
      const reason = e instanceof Error && e.name !== 'TimeoutError' ? e.message : t('Could not save your artwork choice');
      failed.current.delete(choiceId(owner, pick));
      failed.current.set(choiceId(owner, pick), { title: titleOf(pick), reason });
      showFailed();
      return false;
    }
  }, [s, t, showFailed]);

  // One save at a time, so the last answer is the newest list. Each goes to the profile open at the click.
  const queue = useRef<Promise<unknown>>(Promise.resolve());
  const persist = useCallback(async (change: ArtworkPicksChange, pick: ArtworkPick, done: string) => {
    const owner = profileRef.current;
    if (!owner) return false;
    if (loadedFor.current !== owner.id) {
      s.flash('error', t('Your artwork choices have not loaded yet'));
      return false;
    }
    const run = queue.current.then(() => saveChange(owner, change, pick, done));
    queue.current = run;
    return run;
  }, [s, t, saveChange]);

  const remove = useCallback(async (pick: ArtworkPick) => {
    await persist({ remove: [keyOf(pick)] }, pick, t('{title} is back to automatic artwork', { title: titleOf(pick) }));
  }, [persist, t]);

  const open = useCallback((tgt?: PickerTarget, surface?: Surface) => {
    const fallback: Surface = s.mediaType === 'backdrop' || s.mediaType === 'logo' ? s.mediaType : 'poster';
    setTarget({ target: tgt, surface: surface ?? fallback });
  }, [s.mediaType]);

  const close = useCallback(() => setTarget(null), []);
  const picking = target !== null;
  const ctx = useMemo<PicksCtx>(() => ({ enabled, locked, picks, loading, picking, open, remove }), [enabled, locked, picks, loading, picking, open, remove]);

  return (
    <ArtworkPicksContext.Provider value={ctx}>
      {children}
      {target && (
        <PickerSheet s={s} initial={target.target} initialSurface={target.surface} picks={picks}
          onClose={close}
          onUse={async pick => {
            if (await persist({ set: [pick] }, pick, t('{title} now uses the {surface} you chose', { title: titleOf(pick), surface: t(SURFACES.find(x => x.id === pick.surface)?.label ?? '').toLowerCase() }))) setTarget(null);
          }}
          onClear={async pick => {
            if (await persist({ remove: [keyOf(pick)] }, pick, t('{title} is back to automatic artwork', { title: titleOf(pick) }))) setTarget(null);
          }} />
      )}
    </ArtworkPicksContext.Provider>
  );
}

/** Focus starts on the search box, or on the sheet when a title is already open. */
function useSheetFocus(ref: React.RefObject<HTMLDivElement | null>, onClose: () => void, search: boolean) {
  useEffect(() => {
    const root = document.documentElement;
    const before = document.activeElement as HTMLElement | null;
    const prev = root.style.overflow;
    root.style.overflow = 'hidden';
    const behind = [...document.querySelectorAll<HTMLElement>('.cfg, .nav-shell, footer, .skip, .pv-sheet')].filter(el => !el.inert);
    behind.forEach(el => { el.inert = true; });
    requestAnimationFrame(() => (search ? ref.current?.querySelector<HTMLElement>('input') : ref.current)?.focus());
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') { onClose(); return; }
      if (e.key !== 'Tab' || !ref.current) return;
      const items = [...ref.current.querySelectorAll<HTMLElement>('button:not(:disabled), input:not(:disabled), select:not(:disabled), [tabindex]:not([tabindex="-1"])')];
      if (items.length === 0) return;
      const first = items[0];
      const last = items[items.length - 1];
      if (e.shiftKey && (document.activeElement === first || document.activeElement === ref.current)) { e.preventDefault(); last.focus(); }
      else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
    };
    addEventListener('keydown', onKey);
    return () => {
      behind.forEach(el => { el.inert = false; });
      root.style.overflow = prev;
      removeEventListener('keydown', onKey);
      before?.focus({ preventScroll: true });
    };
  }, [ref, onClose, search]);
}

/** The image XRDB picks on its own for this title and surface, read off a fresh render. */
function useAutomatic(s: ConfiguratorState, id: string, surface: Surface): string {
  const [auto, setAuto] = useState<Record<string, string>>({});
  const key = `${surface}|${id}`;
  useEffect(() => {
    if (!id || auto[key] !== undefined) return;
    let live = true;
    // No preview token, so the owner's picks stay out of it; cb makes it a fresh render that reports its source.
    const src = buildPreviewSrc(surface, id, s.configs[surface], s.renderKey);
    fetch(`${src}${src.includes('?') ? '&' : '?'}cb=auto-${Date.now()}`)
      .then(r => { if (live) setAuto(a => ({ ...a, [key]: r.headers.get('X-Artwork-Source') ?? '' })); })
      .catch(() => { if (live) setAuto(a => ({ ...a, [key]: '' })); });
    return () => { live = false; };
  }, [id, surface, key, auto, s.configs, s.renderKey]);
  return auto[key] ?? '';
}

function PickerSheet({ s, initial, initialSurface, picks, onClose, onUse, onClear }: {
  s: ConfiguratorState; initial?: PickerTarget; initialSurface: Surface; picks: ArtworkPick[];
  onClose: () => void; onUse: (pick: ArtworkPick) => Promise<void>; onClear: (pick: ArtworkPick) => Promise<void>;
}) {
  const t = useT();
  const languageName = useLanguageName();
  const ref = useRef<HTMLDivElement>(null);
  useSheetFocus(ref, onClose, !initial);
  const [title, setTitle] = useState<PickerTarget | null>(initial ?? null);
  const [art, setArt] = useState<TitleArtwork | null>(null);
  const [failed, setFailed] = useState(false);
  const [surface, setSurface] = useState<Surface>(initialSurface);
  const [source, setSource] = useState<SourceFilter>('all');
  const [language, setLanguage] = useState<LanguageFilter>(MINE);
  const [selected, setSelected] = useState<string>('');
  const [busy, setBusy] = useState(false);

  const {
    uid, query, setQuery, results, open: listOpen, activeIndex, setActiveIndex, searching,
    wrapRef, inputRef, optionId, runSearch, selectResult, onInputKeyDown,
  } = useMediaSearch({
    mediaId: '', mediaTitle: '',
    onSelect: (id, name) => setTitle({ id, title: name }),
    onError: message => s.flash('error', message),
  });

  const titleId = title?.id ?? '';
  useEffect(() => {
    /* eslint-disable react-hooks/set-state-in-effect */
    if (!titleId) return;
    let live = true;
    setArt(null);
    setFailed(false);
    setSelected('');
    fetchArtworkChoices(titleId)
      .then(a => { if (live) setArt(a); })
      .catch(() => { if (live) setFailed(true); });
    return () => { live = false; };
    /* eslint-enable react-hooks/set-state-in-effect */
  }, [titleId]);

  const automatic = useAutomatic(s, art ? (art.imdbId || `tmdb:${art.kind}:${art.tmdbId}`) : '', surface);
  const existing = art ? picks.find(p => samePick(p, { kind: art.kind, tmdbId: art.tmdbId, surface })) : undefined;
  const onSurface = useMemo(() => (art?.choices ?? []).filter(c => c.surface === surface), [art, surface]);
  const autoFile = automatic ? fileOf(automatic) : '';
  const own = ownLanguage(s.configs[surface].language, art?.originalLanguage);
  const languages = useMemo(() => languageCounts(onSurface), [onSurface]);
  const lang = activeLanguage(language, own, languages);
  const keep = (c: ArtworkChoice) => (autoFile !== '' && fileOf(c.url) === autoFile) || c.url === existing?.url;
  const countIn = (f: LanguageFilter) => onSurface.filter(c => inLanguage(c, f, own, keep)).length;
  const byLanguage = onSurface.filter(c => inLanguage(c, lang, own, keep));
  const activeSource = source !== 'all' && byLanguage.some(c => c.source === source) ? source : 'all';
  const bySource = activeSource === 'all' ? byLanguage : byLanguage.filter(c => c.source === activeSource);
  const shown = autoFile
    ? [...bySource.filter(c => fileOf(c.url) === autoFile), ...bySource.filter(c => fileOf(c.url) !== autoFile)]
    : bySource;
  const current = selected || existing?.url || '';
  const chosen = onSurface.find(c => c.url === current);
  const surfaceDef = SURFACES.find(x => x.id === surface) ?? SURFACES[0];
  const wide = surface !== 'poster';

  const use = async () => {
    if (!art || !chosen) return;
    setBusy(true);
    await onUse({
      kind: art.kind, tmdbId: art.tmdbId, imdbId: art.imdbId, title: art.year ? `${art.title} (${art.year})` : art.title,
      year: art.year, surface, source: chosen.source, url: chosen.url, thumb: chosen.thumb, language: chosen.language,
    });
    setBusy(false);
  };

  return (
    <>
      <div className="scrim" onClick={onClose} />
      <div className="sheet pk-sheet" role="dialog" aria-modal="true" aria-labelledby="pk-title" tabIndex={-1} ref={ref}
        data-field="artworkPicker">
        <div className="sheet-head">
          <div><h2 id="pk-title">{t('Choose Artwork')}</h2>{art && <p>{art.year ? `${art.title} (${art.year})` : art.title}</p>}</div>
          <button type="button" className="icon-btn tint" aria-label={t('Close')} onClick={onClose}><Icon name="i-close" /></button>
        </div>
        <div className="sheet-body">
          <div className="pv-find pk-find" ref={wrapRef}>
            <label className="search">
              <Icon name="i-search" />
              <span className="sr">{t('Find a Title')}</span>
              <input ref={inputRef} type="search" value={query} autoComplete="off" spellCheck={false}
                placeholder={title ? title.title : t('Search a film or series')}
                onChange={e => { setQuery(e.target.value); runSearch(e.target.value); }}
                onKeyDown={onInputKeyDown}
                role="combobox" aria-expanded={listOpen} aria-controls={`${uid}-pk`} aria-autocomplete="list"
                aria-activedescendant={listOpen && activeIndex >= 0 ? optionId(activeIndex) : undefined} />
            </label>
            {searching && <p className="hint" role="status">{t('Searching…')}</p>}
            {listOpen && (
              <ul id={`${uid}-pk`} className="pv-results" role="listbox" aria-label={t('Search results')}>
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
          </div>

          {!title && <p className="hint pk-empty">{t('Search a film or series, then tap the image you want.')}</p>}
          {title && !art && !failed && (
            <div className={`pk-grid${wide ? ' wide' : ''}`} role="status" aria-label={t('Loading artwork')}>
              {Array.from({ length: 10 }, (_, i) => <span key={i} className="sk-block pk-sk" />)}
            </div>
          )}
          {failed && <p className="hint" role="alert">{t('Could not load the artwork for this title. Try again in a moment.')}</p>}

          {art && (
            <>
              <div className="pk-bar">
                <div className="seg" role="group" aria-label={t('Artwork type')}>
                  {SURFACES.map(x => (
                    <button key={x.id} type="button" aria-pressed={surface === x.id}
                      onClick={() => { setSurface(x.id); setSelected(''); }}>{t(x.label)}</button>
                  ))}
                </div>
                <div className="seg" role="group" aria-label={t('Source')}>
                  <button type="button" aria-pressed={activeSource === 'all'} onClick={() => setSource('all')}>
                    {t('All')}<span className="n">{byLanguage.length}</span>
                  </button>
                  {SOURCES.map(src => {
                    const n = byLanguage.filter(c => c.source === src).length;
                    return (
                      <button key={src} type="button" aria-pressed={activeSource === src} onClick={() => setSource(src)} disabled={n === 0}>
                        {SOURCE_LABEL[src]}<span className="n">{n}</span>
                      </button>
                    );
                  })}
                </div>
                {languages.length > 1 && (
                  <span className="select boxed pk-lang" data-field="artworkLanguageFilter">
                    <select aria-label={t('Language')} value={lang} onChange={e => setLanguage(e.target.value)}>
                      {own !== '' && languages.some(l => l.id === own) && (
                        <option value={MINE}>{t('{language} and No Text ({n})', { language: languageName(own), n: countIn(MINE) })}</option>
                      )}
                      <option value={ALL_LANGUAGES}>{t('All Languages ({n})', { n: onSurface.length })}</option>
                      {languages.map(l => (
                        <option key={l.id} value={l.id}>{`${languageName(l.id === NO_TEXT ? '' : l.id)} (${l.n})`}</option>
                      ))}
                    </select>
                    <Icon name="i-chev" />
                  </span>
                )}
              </div>

              {shown.length === 0
                ? <p className="hint">{t('No {surface} artwork here for this title.', { surface: t(surfaceDef.label).toLowerCase() })}</p>
                : (
                  <ul className={`pk-grid${wide ? ' wide' : ''}`} aria-label={t('Artwork')}>
                    {shown.map(c => {
                      const on = c.url === current;
                      const isAuto = automatic !== '' && fileOf(automatic) === fileOf(c.url);
                      return (
                        <li key={c.url}>
                          <button type="button" className={`pk-it${on ? ' sel' : ''}`} aria-pressed={on}
                            onClick={() => setSelected(c.url)}
                            aria-label={[SOURCE_LABEL[c.source], !languageUnknown(c) && languageName(c.language), choiceMeta(c, t), isAuto && t('Automatic')].filter(Boolean).join(', ')}>
                            {/* eslint-disable-next-line @next/next/no-img-element */}
                            <img src={c.thumb || c.url} alt="" loading="lazy" decoding="async" />
                            <span className="src">{SOURCE_LABEL[c.source]}</span>
                            {on ? <span className="tick"><Icon name="i-check" /></span> : isAuto && <span className="auto">{t('Automatic')}</span>}
                            <span className="cap">{!languageUnknown(c) && <>{languageName(c.language)}<br /></>}{choiceMeta(c, t)}</span>
                          </button>
                        </li>
                      );
                    })}
                  </ul>
                )}

              <div className="pk-foot">
                <Toast s={s} />
                {existing && (
                  <button type="button" className="btn btn-tint" disabled={busy}
                    onClick={async () => { setBusy(true); await onClear(existing); setBusy(false); }}>
                    {t('Back to Automatic')}
                  </button>
                )}
                <button type="button" className="btn btn-ink" disabled={!chosen || busy || chosen.url === existing?.url}
                  onClick={() => void use()} data-field="action:useArtwork">
                  {t(surfaceDef.use)}
                </button>
              </div>
            </>
          )}
          {!art && <Toast s={s} />}
        </div>
      </div>
    </>
  );
}

const SURFACE_LABEL: Record<Surface, string> = { poster: 'Poster', backdrop: 'Backdrop', logo: 'Logo' };

/** The Chosen Artwork card in the Artwork section. */
export function ChosenArtworkCard({ goToProfile }: { goToProfile: () => void }) {
  const t = useT();
  const languageName = useLanguageName();
  const { enabled, locked, picks, loading, open, remove } = useArtworkPicks();
  const [filter, setFilter] = useState('');
  const shown = filter
    ? picks.filter(p => (p.title || '').toLowerCase().includes(filter.toLowerCase()))
    : picks;

  return (
    <section className="panel" aria-labelledby="chosen-art" data-field="artworkPicks">
      <div className="card-head"><div><h2 id="chosen-art">{t('Chosen Artwork')}</h2><p>{t('Pick the exact image for a title')}</p></div></div>
      {!enabled ? (
        <div className="set stack">
          <div className="notice info">
            <span className="ico"><Icon name="i-info" /></span>
            <div>
              <h3>{locked ? t('Unlock Your Profile First') : t('Save a Profile First')}</h3>
              <p>{t('Your choices are stored in your profile, so they reach every app that uses it. Share links leave them out.')}</p>
              <div className="acts"><button type="button" onClick={goToProfile}><Icon name="i-user" />{t('Open Profile')}</button></div>
            </div>
          </div>
        </div>
      ) : (
        <>
          {(loading || picks.length > 0) && (
            <div className="set stack">
              <div>
                <b>{t('Your Choices')}</b>
                <p className="hint">{t('These titles always use the image you chose, whatever the source above says. Remove one to go back to the automatic choice.')}</p>
              </div>
              {picks.length > SEARCH_FROM && (
                <label className="search pk-filter">
                  <Icon name="i-search" />
                  <span className="sr">{t('Search Your Choices')}</span>
                  <input type="search" value={filter} placeholder={t('Search your choices')} autoComplete="off"
                    onChange={e => setFilter(e.target.value)} />
                </label>
              )}
              {loading
                ? <div className="pin-list" role="status" aria-label={t('Loading your choices')}><span className="sk-block pin-sk" /></div>
                : (
                  <ul className="pin-list">
                    {shown.map(p => (
                      <li key={`${p.kind}-${p.tmdbId}-${p.surface}`} className="pin-row">
                        {/* eslint-disable-next-line @next/next/no-img-element */}
                        <img src={p.thumb || p.url} alt="" loading="lazy" className={p.surface === 'poster' ? undefined : 'wide'} />
                        <div>
                          <b>{p.title || p.tmdbId}</b>
                          <small>{t(SURFACE_LABEL[p.surface])} · {SOURCE_LABEL[p.source]}{!languageUnknown(p) && ` · ${languageName(p.language ?? '')}`}</small>
                        </div>
                        <div className="pin-acts">
                          <button type="button" className="btn btn-tint"
                            onClick={() => open({ id: p.imdbId || `tmdb:${p.kind}:${p.tmdbId}`, title: p.title || p.tmdbId }, p.surface)}>
                            {t('Change')}
                          </button>
                          <button type="button" className="btn btn-danger" onClick={() => void remove(p)}
                            aria-label={t('Remove the {surface} chosen for {title}', { surface: t(SURFACE_LABEL[p.surface]).toLowerCase(), title: p.title || p.tmdbId })}>
                            {t('Remove')}
                          </button>
                        </div>
                      </li>
                    ))}
                    {shown.length === 0 && <li className="hint">{t('No choices match that search.')}</li>}
                  </ul>
                )}
            </div>
          )}
          <div className="set inline">
            <div>
              <b>{t('Choose Artwork for a Title')}</b>
              <p className="hint">{t('Search a film or series, then tap the poster, backdrop or logo you want. You can also tap Artwork under the preview.')}</p>
            </div>
            <button type="button" className="btn btn-tint" onClick={() => open()} data-field="action:chooseArtwork">{t('Choose…')}</button>
          </div>
        </>
      )}
    </section>
  );
}

/** The Artwork button beside Pin and Shuffle, for the title on preview. */
export function ArtworkButton({ s }: { s: ConfiguratorState }) {
  const t = useT();
  const { enabled, open } = useArtworkPicks();
  if (!enabled || s.mediaType === 'thumbnail') return null;
  return (
    <button type="button" className="btn btn-tint" data-field="action:artworkForTitle"
      onClick={() => open({ id: s.mediaId, title: s.mediaTitle || s.mediaId })}
      aria-label={t('Choose the artwork for {title}', { title: s.mediaTitle || s.mediaId })}>
      <Icon name="i-image" />{t('Artwork')}
    </button>
  );
}
