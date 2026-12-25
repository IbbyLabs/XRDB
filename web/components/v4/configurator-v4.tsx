'use client';

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react';
import { useSearchParams } from 'next/navigation';
import { browserPosterLang, useT } from '@/lib/i18n';
import { copyText } from '@/lib/clipboard';
import { useInstanceFeatures } from '@/lib/instance-features';
import { DEFAULT_CONFIG, MEDIA_TYPES, fromStoredConfig, type ConfigState, type SurfaceConfigs } from '../configurator-types';
import { sameConfigValue, useConfiguratorState, type ConfiguratorState } from '../configurator-state';
import { useProfile } from '../profile-panel';
import { EditContext, OnOff } from './controls';
import { DockMenu } from './dock-menu';
import { Icon } from './icons';
import { KEY_SECTIONS } from './option-map';
import { Preview } from './preview';
import { SectionSkeleton } from './section-skeleton';
import { ArtworkPicksProvider } from './artwork-picker';
import { ArtworkSection } from './section-artwork';
import { BadgesSection } from './section-badges';
import { InstallSection } from './section-install';
import { DirtyContext, SectionList, SectionNav, onSectionClick, sectionHref } from './section-list';
import { StartSection } from './section-start';
import { RatingsSection } from './section-ratings';
import { ScoresSection } from './section-scores';
import { StreamingSection } from './section-streaming';
import { InfoSection } from './section-info';
import { OutputSection } from './section-output';
import { ProfileSection } from './section-profile';
import { SECTIONS, SECTION_COUNTS, isSectionId, type SectionDef, type SectionId } from './sections';

type Route = SectionId | 'sections';

function readRoute(): Route {
  const q = new URLSearchParams(window.location.search);
  const s = q.get('s') ?? q.get('tab');
  if (s === 'sections') return 'sections';
  return isSectionId(s) ? s : 'start';
}

const NARROW = '(max-width: 1023px)';
function useNarrow(): boolean {
  return useSyncExternalStore(
    cb => { const m = matchMedia(NARROW); m.addEventListener('change', cb); return () => m.removeEventListener('change', cb); },
    () => matchMedia(NARROW).matches,
    () => false,
  );
}

/** Keys on any surface that differ from the baseline, by section. */
function dirtySections(configs: SurfaceConfigs, baseline: SurfaceConfigs | null, fresh: ConfigState): Set<SectionId> {
  const out = new Set<SectionId>();
  for (const m of MEDIA_TYPES) {
    const cur = configs[m.id];
    const base: ConfigState = baseline?.[m.id] ?? fresh;
    for (const key of Object.keys(cur) as (keyof ConfigState)[]) {
      const sec = KEY_SECTIONS[key];
      if (isSectionId(sec) && !sameConfigValue(cur[key], base[key])) out.add(sec);
    }
  }
  return out;
}

function changedCount(cur: ConfigState, base: ConfigState): number {
  return (Object.keys(cur) as (keyof ConfigState)[]).filter(k => !sameConfigValue(cur[k], base[k])).length;
}

function Toast({ s }: { s: ConfiguratorState }) {
  const t = useT();
  if (!s.notice) return null;
  const { type, message } = s.notice;
  const undo = type === 'info' && s.canUndo;
  return (
    <div className={`toast notice ${type === 'error' ? 'down' : 'info'}`} role={type === 'error' ? 'alert' : 'status'} data-field="notice">
      <span className="ico"><Icon name={type === 'error' ? 'i-warn' : 'i-check'} /></span>
      <div>
        <p>{message}</p>
        <div className="acts">
          {undo && <button type="button" onClick={s.undo} data-field="action:noticeUndo"><Icon name="i-undo" />{t('Undo')}</button>}
          <button type="button" onClick={() => s.setNotice(null)}>{t('Dismiss')}</button>
        </div>
      </div>
    </div>
  );
}

export function ConfiguratorV4() {
  const t = useT();
  const s = useConfiguratorState();
  const features = useInstanceFeatures();
  const narrow = useNarrow();
  const [route, setRoute] = useState<Route>('start');
  const [routed, setRouted] = useState(false);
  const [sheetOpen, setSheetOpen] = useState(false);
  const sheetRef = useRef<HTMLDivElement>(null);
  const thumbRef = useRef<HTMLButtonElement>(null);
  const headingRef = useRef<HTMLHeadingElement>(null);
  const focusHeading = useRef(false);
  const [dockCopy, setDockCopy] = useState<'idle' | 'copied' | 'failed'>('idle');

  // The section follows the URL: a nav link, Back and Forward all change it.
  const search = useSearchParams().toString();
  useEffect(() => {
    /* eslint-disable react-hooks/set-state-in-effect */
    setRoute(readRoute());
    setRouted(true);
    /* eslint-enable react-hooks/set-state-in-effect */
  }, [search]);
  useEffect(() => {
    const onPop = () => setRoute(readRoute());
    addEventListener('popstate', onPop);
    return () => removeEventListener('popstate', onPop);
  }, []);

  // A loaded profile saves itself as you edit, the same way the classic configurator does.
  const pr = useProfile({
    configs: s.configs, mediaType: s.mediaType, mediaId: s.mediaId, mediaTitle: s.mediaTitle,
    loaded: s.loadedProfile, setLoaded: s.setLoadedProfile, onLoadConfigs: s.handleLoadConfigs,
    onLoadPreview: s.handleLoadPreview, flash: s.flash, keysWaitForSave: true,
  });

  const goTo = useCallback((id: Route) => {
    const href = id === 'sections' ? '/configurator?s=sections' : sectionHref(id);
    if (window.location.pathname + window.location.search !== href) history.pushState(null, '', href);
    setRoute(id);
    setSheetOpen(false);
    focusHeading.current = true;
    const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
    window.scrollTo({ top: 0, behavior: reduce ? 'auto' : 'smooth' });
  }, []);

  // A section change moves focus to its heading, so a keyboard or screen reader user lands on it.
  useEffect(() => {
    if (!focusHeading.current) return;
    focusHeading.current = false;
    headingRef.current?.focus({ preventScroll: true });
  }, [route]);

  // The scroll edge shows once the page has moved under the nav bar.
  useEffect(() => {
    const edge = document.querySelector('.edge');
    const on = () => edge?.classList.toggle('on', scrollY > 8);
    addEventListener('scroll', on, { passive: true });
    on();
    return () => removeEventListener('scroll', on);
  }, []);

  // The preview sheet: Escape closes it, the page under it stays put, focus returns to the thumbnail.
  useEffect(() => {
    if (!sheetOpen) return;
    const root = document.documentElement;
    const thumb = thumbRef.current;
    const prev = root.style.overflow;
    root.style.overflow = 'hidden';
    // Everything behind the sheet is inert while it is open, and Tab stays inside it.
    const behind = [...document.querySelectorAll<HTMLElement>('.cfg, .nav-shell, footer, .skip')];
    behind.forEach(el => { el.inert = true; });
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') { setSheetOpen(false); return; }
      if (e.key !== 'Tab' || !sheetRef.current) return;
      const items = [...sheetRef.current.querySelectorAll<HTMLElement>('a[href], button:not(:disabled), input:not(:disabled), select:not(:disabled), [tabindex]:not([tabindex="-1"])')];
      if (items.length === 0) return;
      const first = items[0];
      const last = items[items.length - 1];
      if (e.shiftKey && (document.activeElement === first || document.activeElement === sheetRef.current)) { e.preventDefault(); last.focus(); }
      else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
    };
    addEventListener('keydown', onKey);
    return () => {
      behind.forEach(el => { el.inert = false; });
      root.style.overflow = prev;
      removeEventListener('keydown', onKey);
      thumb?.focus({ preventScroll: true });
    };
  }, [sheetOpen]);
  useEffect(() => { if (!narrow) setSheetOpen(false); }, [narrow]); // eslint-disable-line react-hooks/set-state-in-effect

  // The dock flattens into the page once the footer scrolls into view.
  const [settled, setSettled] = useState(false);
  useEffect(() => {
    const foot = document.querySelector('footer');
    if (!foot) return;
    const io = new IntersectionObserver(([e]) => setSettled(e.isIntersecting));
    io.observe(foot);
    return () => io.disconnect();
  }, []);

  const openSheet = (keyboard: boolean) => {
    setSheetOpen(true);
    requestAnimationFrame(() => {
      const sheet = sheetRef.current;
      if (!sheet) return;
      (keyboard ? sheet.querySelector<HTMLElement>('[data-close]') : sheet)?.focus();
    });
  };

  // What a first visit starts from: the defaults in the browser's language.
  const fresh = useMemo<ConfigState>(() => (s.hydrated ? { ...DEFAULT_CONFIG, language: browserPosterLang() } : DEFAULT_CONFIG), [s.hydrated]);
  // A loaded profile compares against what the server last stored; otherwise against a first visit.
  const saved = useMemo<SurfaceConfigs | null>(
    () => (s.loadedProfile && pr.savedSnapshot ? fromStoredConfig({ surfaces: JSON.parse(pr.savedSnapshot) }) : null),
    [s.loadedProfile, pr.savedSnapshot],
  );
  const dirty = useMemo(() => dirtySections(s.configs, saved, fresh), [s.configs, saved, fresh]);
  const section: SectionDef = SECTIONS.find(x => x.id === (route === 'sections' ? 'start' : route)) ?? SECTIONS[0];
  const index = SECTIONS.indexOf(section);
  const prev = SECTIONS[index - 1];
  const next = SECTIONS[index + 1];
  const profile = s.loadedProfile;
  const surface = s.mediaTypeLabel;
  const changes = changedCount(s.config, saved?.[s.mediaType] ?? fresh);
  const atDefaults = changedCount(s.config, fresh) === 0;

  const copyFromDock = async () => {
    const ok = await copyText(s.configKey || s.shareLink());
    setDockCopy(ok ? 'copied' : 'failed');
    setTimeout(() => setDockCopy('idle'), 2000);
  };

  const name = profile ? (profile.alias || profile.name || profile.id) : '';
  let status: React.ReactNode;
  let dockAction: React.ReactNode;
  if (!profile) {
    status = changes === 0
      ? <span>{t('Default settings on {surface}', { surface })}</span>
      : <><span className="unsaved" aria-hidden="true" /><span>
        <b>{changes === 1 ? t('1 change') : t('{n} changes', { n: changes })}</b> {t('on {surface}, not saved', { surface })}
      </span></>;
    dockAction = (
      <button type="button" className="btn btn-tint" onClick={() => goTo('profile')} data-field="action:saveShortcut"
        title={t('Save these settings to a profile')}>{t('Save')}</button>
    );
  } else if (pr.locked) {
    status = <><span className="unsaved warn" aria-hidden="true" /><span><b>{t('Locked')}</b> {t('Nothing is saving')}</span></>;
    dockAction = <button type="button" className="btn btn-tint" onClick={() => goTo('profile')} data-field="action:saveShortcut">{t('Unlock')}</button>;
  } else if (pr.isDirty && pr.saveError) {
    status = <><Icon name="i-warn" className="err" /><span><b>{t('Not saved')}</b> <span className="why">{pr.saveError}</span></span></>;
    dockAction = (
      <button type="button" className="btn btn-tint" onClick={() => void pr.handleUpdate(true)} disabled={pr.busy}
        data-field="action:saveShortcut">{t('Retry')}</button>
    );
  } else if (pr.reattaching || pr.isDirty || pr.busy) {
    status = <span className="saving"><span className="dot" aria-hidden="true" /><b>{pr.reattaching ? t('Reconnecting…') : t('Saving…')}</b></span>;
  } else {
    status = <><Icon name="i-check" /><span><b>{t('Saved')}</b> {t('to {name}', { name })}</span></>;
  }

  const pending = profile ? pr.isDirty || pr.locked || Boolean(pr.saveError) : changes > 0;

  const thumbImg = s.previewSrc && !s.imgError
    // eslint-disable-next-line @next/next/no-img-element
    ? <img src={s.previewSrc} alt="" decoding="async"
      {...(narrow && !sheetOpen ? { onLoad: s.onPreviewLoad, onError: s.onPreviewError } : {})} />
    : <span className="sk-block" />;

  const editCtx = { config: s.config, update: s.updateConfig, fine: s.fine };

  let body: React.ReactNode;
  if (!routed || !s.hydrated) body = <SectionSkeleton />;
  else if (route === 'sections') body = <SectionList current="sections" goTo={goTo} />;
  else if (section.id === 'start') body = <StartSection s={s} />;
  else if (section.id === 'artwork') body = <ArtworkSection mediaType={s.mediaType} goToProfile={() => goTo('profile')} />;
  else if (section.id === 'badges') body = <BadgesSection features={features} />;
  else if (section.id === 'ratings') body = <RatingsSection s={s} />;
  else if (section.id === 'scores') body = <ScoresSection />;
  else if (section.id === 'streaming') body = <StreamingSection s={s} />;
  else if (section.id === 'info') body = <InfoSection s={s} goTo={goTo} />;
  else if (section.id === 'output') body = <OutputSection s={s} />;
  else if (section.id === 'profile') body = <ProfileSection s={s} pr={pr} />;
  else body = <InstallSection s={s} goTo={goTo} />;

  const title = route === 'sections' ? t('All Sections') : section.id === 'start' ? t('Configurator') : t(section.title);

  return (
    <DirtyContext.Provider value={dirty}>
      <EditContext.Provider value={editCtx}>
        <ArtworkPicksProvider s={s} locked={pr.locked}>
        <div className="cfg">
          <SectionNav current={section.id} goTo={goTo} />
          <div className="cfg-main">
            <div className="stepper">
              <span className="select boxed">
                <select aria-label={t('Section')} value={route === 'sections' ? 'sections' : section.id}
                  onChange={e => { const v = e.target.value; if (v === 'sections' || isSectionId(v)) goTo(v); }}>
                  <option value="sections">{t('All Sections')}</option>
                  {SECTIONS.map(x => <option key={x.id} value={x.id}>{t(x.title)}</option>)}
                </select>
                <Icon name="i-chev" />
              </span>
              {route !== 'sections' && <p className="hint">{t('Section {n} of {total}', { n: index + 1, total: SECTIONS.length })}</p>}
            </div>

            <div className="sec-body" key={route}>
              <header className="sec-intro">
                <h1 ref={headingRef} tabIndex={-1} data-field={section.id === 'start' ? 'heading' : undefined}>{title}</h1>
                <p>{route === 'sections' ? t('Every part of the configurator. Pick one to open it.') : t(section.intro)}</p>
                {route !== 'sections' && section.id !== 'start' && (
                  <div className="meta">
                    <span>{t('{n} settings', { n: SECTION_COUNTS[section.id] })}</span>
                    <span>{section.perSurface ? t('Set per surface') : t('Whole config')}</span>
                  </div>
                )}
              </header>

              {route !== 'sections' && section.perSurface && (
                <div className="scope">
                  <p>{t('Editing')} <b>{surface}</b>. {t('{others} keep their own settings.', { others: s.otherSurfaceLabels })}</p>
                  <button type="button" className="btn btn-tint" onClick={s.copyToAllSurfaces} data-field="action:copyToAllSurfaces">{t('Copy to All Surfaces')}</button>
                  <div className="fine-all"><span id="fine-all-label">{t('Show All Fine Tuning')}</span>
                    <OnOff field="ui:fineTuning" label={t('Show All Fine Tuning')} value={s.fine} onChange={s.setFine} />
                  </div>
                </div>
              )}

              {body}

              {route !== 'sections' && (
                <nav className="sec-pager" aria-label={t('Section steps')}>
                  {prev ? <a className="pg-prev" href={sectionHref(prev.id)} onClick={e => onSectionClick(e, prev.id, goTo)}><small>{t('Previous')}</small><b>{t(prev.title)}</b><span className="pg-short" aria-hidden="true">‹ {t('Previous')}</span></a> : <span className="pg-prev" />}
                  <span className="pg-dots" aria-hidden="true">{SECTIONS.map((x, i) => <i key={x.id} className={i === index ? 'on' : undefined} />)}</span>
                  {next ? <a className="pg-next" href={sectionHref(next.id)} onClick={e => onSectionClick(e, next.id, goTo)}><small>{t('Next')}</small><b>{t(next.title)}</b><span className="pg-short" aria-hidden="true">{t('Next')} ›</span></a> : <span className="pg-next" />}
                </nav>
              )}
            </div>

            <div className={`dock-shell${settled ? ' settled' : ''}`}>
              <Toast s={s} />
              <div className={`dock glass${dockAction ? ' has-action' : ''}`}>
                <button ref={thumbRef} type="button" className={`dock-thumb${pending ? ' is-pending' : ''}`} data-field="action:backToPreview"
                  aria-label={t('Show the preview')} aria-haspopup="dialog" aria-expanded={sheetOpen}
                  onClick={e => openSheet(e.detail === 0)}>
                  {thumbImg}
                </button>
                <p>{status}</p>
                <span className="sr-only" aria-live="polite">{status}</span>
                <div className="dock-btns">
                  <DockMenu surface={surface} atDefaults={atDefaults}
                    onReset={() => { s.resetSurfaceTo(fresh); s.flash('info', t('{surface} reset to defaults', { surface })); }} />
                  {dockAction}
                  {section.id === 'install' && route !== 'sections'
                    ? <button type="button" className="btn btn-ink" onClick={() => void copyFromDock()}>
                      <span aria-live="polite">{dockCopy === 'copied' ? t('Copied') : s.configKey ? t('Copy Config Key') : t('Copy Share Link')}</span>
                    </button>
                    : <a className="btn btn-ink" href={sectionHref('install')} onClick={e => onSectionClick(e, 'install', goTo)}>{t('Install')}</a>}
                </div>
              </div>
            </div>
          </div>

          {!narrow && (
            <aside className="pv-col" aria-label={t('Live preview')}>
              <Preview s={s} onOpenInstall={() => goTo('install')} revertAll={pr.handleRevert} canRevertAll={pr.canRevert} />
            </aside>
          )}
        </div>

        {narrow && sheetOpen && (
          <>
            <div className="scrim" onClick={() => setSheetOpen(false)} />
            <div className="sheet pv-sheet" role="dialog" aria-modal="true" aria-labelledby="pv-sheet-title" tabIndex={-1} ref={sheetRef}>
              <div className="sheet-head">
                <div><h2 id="pv-sheet-title">{t('Preview')}</h2><p><span>{surface}</span> · <span className="t">{s.mediaTitle}</span></p></div>
                <button type="button" className="icon-btn tint" data-close aria-label={t('Close')} onClick={() => setSheetOpen(false)}>
                  <Icon name="i-close" />
                </button>
              </div>
              <div className="sheet-body">
                <Preview s={s} inSheet onOpenInstall={() => goTo('install')} revertAll={pr.handleRevert} canRevertAll={pr.canRevert} />
              </div>
            </div>
          </>
        )}
        </ArtworkPicksProvider>
      </EditContext.Provider>
    </DirtyContext.Provider>
  );
}
