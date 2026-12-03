'use client';

import { useCallback, useEffect, useMemo, useRef, useState, useSyncExternalStore } from 'react';
import { browserPosterLang, useT } from '@/lib/i18n';
import { updateProfile } from '@/lib/api';
import { copyText } from '@/lib/clipboard';
import { useInstanceFeatures } from '@/lib/instance-features';
import { DEFAULT_CONFIG, MEDIA_TYPES, toStoredConfig, type ConfigState, type SurfaceConfigs } from '../configurator-types';
import { sameConfigValue, useConfiguratorState, type ConfiguratorState } from '../configurator-state';
import { EditContext, OnOff } from './controls';
import { Icon } from './icons';
import { KEY_SECTIONS } from './option-map';
import { Preview } from './preview';
import { ArtworkSection } from './section-artwork';
import { BadgesSection } from './section-badges';
import { InstallSection } from './section-install';
import { DirtyContext, SectionList, SectionNav, onSectionClick, sectionHref } from './section-list';
import { PendingSection } from './section-pending';
import { StartSection } from './section-start';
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

function SectionSkeleton() {
  return (
    <div className="sec-sk" role="status" aria-label="Loading">
      <span className="sk-block" style={{ width: '38%', height: 40 }} />
      <span className="sk-block" style={{ width: '72%', height: 14 }} />
      {[0, 1, 2].map(i => <span key={i} className="sk-block sk-card" />)}
    </div>
  );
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
  // The config as last saved from this tab, so the dock and the dots can say what is unsaved.
  const [saved, setSaved] = useState<SurfaceConfigs | null>(null);
  const [saving, setSaving] = useState(false);
  const [dockCopy, setDockCopy] = useState<'idle' | 'copied' | 'failed'>('idle');

  useEffect(() => {
    /* eslint-disable react-hooks/set-state-in-effect */
    setRoute(readRoute());
    setRouted(true);
    /* eslint-enable react-hooks/set-state-in-effect */
    const onPop = () => setRoute(readRoute());
    addEventListener('popstate', onPop);
    return () => removeEventListener('popstate', onPop);
  }, []);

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
  const dirty = useMemo(() => dirtySections(s.configs, saved, fresh), [s.configs, saved, fresh]);
  const section: SectionDef = SECTIONS.find(x => x.id === (route === 'sections' ? 'start' : route)) ?? SECTIONS[0];
  const index = SECTIONS.indexOf(section);
  const prev = SECTIONS[index - 1];
  const next = SECTIONS[index + 1];
  const profile = s.loadedProfile;
  const locked = profile !== null && profile.hasPassword && !profile.password;
  const surface = s.mediaTypeLabel;
  const baseline = saved?.[s.mediaType] ?? fresh;
  const changes = changedCount(s.config, baseline);
  const isSaved = profile !== null && saved !== null && dirty.size === 0;

  const save = async () => {
    if (!profile) { goTo('profile'); return; }
    if (locked) {
      s.flash('error', t('Unlock "{name}" with its password before saving.', { name: profile.name || profile.alias || profile.id }));
      goTo('profile');
      return;
    }
    setSaving(true);
    const snapshot = s.configs;
    try {
      const updated = await updateProfile(profile.id, {
        name: profile.name,
        type: s.mediaType,
        config: toStoredConfig(snapshot),
        preview: { mediaType: s.mediaType, id: s.mediaId, title: s.mediaTitle },
      }, profile.password || undefined);
      s.setLoadedProfile({
        ...profile,
        versionToken: updated.versionToken ?? '',
        previewToken: updated.previewToken ?? profile.previewToken,
        keysSet: updated.keysSet ?? profile.keysSet,
      });
      setSaved(snapshot);
      s.flash('success', t('Saved to {name}', { name: profile.alias || profile.name || profile.id }));
    } catch (e) {
      console.error('Saving the profile failed', e);
      s.flash('error', (e as Error).message);
    } finally {
      setSaving(false);
    }
  };

  const copyFromDock = async () => {
    const ok = await copyText(s.configKey || s.shareLink());
    setDockCopy(ok ? 'copied' : 'failed');
    setTimeout(() => setDockCopy('idle'), 2000);
  };

  const status = saving
    ? <span><b>{t('Saving…')}</b></span>
    : isSaved
      ? <><Icon name="i-check" /><span>{t('Saved to {name}', { name: profile?.alias || profile?.name || '' })}</span></>
      : changes === 0 && !profile
        ? <span>{t('Default settings on {surface}', { surface })}</span>
        : <><span className="unsaved" aria-hidden="true" /><span>
          <b>{changes === 1 ? t('1 change') : t('{n} changes', { n: changes })}</b>{' '}
          {t('on {surface}, not saved', { surface })}
        </span></>;

  const thumbImg = s.previewSrc && !s.imgError
    // eslint-disable-next-line @next/next/no-img-element
    ? <img src={s.previewSrc} alt="" decoding="async"
      {...(narrow && !sheetOpen ? { onLoad: s.onPreviewLoad, onError: s.onPreviewError } : {})} />
    : <span className="sk-block" />;

  const editCtx = { config: s.config, update: s.updateConfig, fine: s.fine };

  let body: React.ReactNode;
  if (!routed || !s.hydrated) body = <SectionSkeleton />;
  else if (route === 'sections') body = <SectionList current="sections" goTo={goTo} />;
  else if (!section.built) body = <PendingSection section={section} />;
  else if (section.id === 'start') body = <StartSection s={s} goTo={goTo} />;
  else if (section.id === 'artwork') body = <ArtworkSection mediaType={s.mediaType} />;
  else if (section.id === 'badges') body = <BadgesSection features={features} />;
  else body = <InstallSection s={s} goTo={goTo} />;

  const title = route === 'sections' ? t('All Sections') : section.id === 'start' ? t('Configurator') : t(section.title);

  return (
    <DirtyContext.Provider value={dirty}>
      <EditContext.Provider value={editCtx}>
        <div className="cfg">
          <SectionNav current={section.id} goTo={goTo} />
          <div className="cfg-main">
            <div className="stepper">
              <span className="select boxed">
                <select aria-label={t('Section')} value={route === 'sections' ? '' : section.id}
                  onChange={e => isSectionId(e.target.value) && goTo(e.target.value)}>
                  {route === 'sections' && <option value="">{t('Choose a section')}</option>}
                  {SECTIONS.map(x => <option key={x.id} value={x.id}>{t(x.title)}</option>)}
                </select>
                <Icon name="i-chev" />
              </span>
              <a className="btn btn-tint" href="/configurator?s=sections" aria-current={route === 'sections' ? 'page' : undefined}
                onClick={e => { if (!e.metaKey && !e.ctrlKey) { e.preventDefault(); goTo('sections'); } }}>{t('All Sections')}</a>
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
                    {!section.built && <span className="tag warn">{t('Not built yet')}</span>}
                  </div>
                )}
              </header>

              {route !== 'sections' && section.perSurface && section.built && (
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
                  {prev ? <a href={sectionHref(prev.id)} onClick={e => onSectionClick(e, prev.id, goTo)}><small>{t('Previous')}</small><b>{t(prev.title)}</b></a> : <span />}
                  {next ? <a href={sectionHref(next.id)} onClick={e => onSectionClick(e, next.id, goTo)}><small>{t('Next')}</small><b>{t(next.title)}</b></a> : <span />}
                </nav>
              )}
            </div>

            <div className="dock-shell">
              <Toast s={s} />
              <div className="dock glass">
                <button ref={thumbRef} type="button" className="dock-thumb" data-field="action:backToPreview"
                  aria-label={t('Show the preview')} aria-haspopup="dialog" aria-expanded={sheetOpen}
                  onClick={e => openSheet(e.detail === 0)}>
                  {thumbImg}
                </button>
                <p aria-live="polite">{status}</p>
                <div className="dock-btns">
                  <button type="button" className="btn btn-plain" onClick={() => { s.resetSurface(); s.flash('info', t('{surface} reset to defaults', { surface })); }}
                    data-field="action:resetSurface" title={t('Reset every setting for the {surface} surface', { surface })}>
                    {t('Reset {surface}', { surface })}
                  </button>
                  <button type="button" className="btn btn-tint" onClick={() => void save()} disabled={saving || isSaved}
                    data-field="action:saveShortcut" title={profile ? undefined : t('Save these settings to a profile')}>
                    {isSaved ? t('Saved') : t('Save')}
                  </button>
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
              <Preview s={s} onOpenInstall={() => goTo('install')} />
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
                <Preview s={s} inSheet onOpenInstall={() => goTo('install')} />
              </div>
            </div>
          </>
        )}
      </EditContext.Provider>
    </DirtyContext.Provider>
  );
}
