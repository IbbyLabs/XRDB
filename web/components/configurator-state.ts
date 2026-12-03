'use client';

import { useState, useCallback, useRef, useEffect, useMemo } from 'react';
import { renderUrl, upcomingTitles, renderIDFor, type MediaType, type Template, type ProfilePreview } from '@/lib/api';
import { getRenderKey, setRenderKey } from '@/lib/render-key';
import { isRemembering, setRemembering, rememberedPassword, rememberPassword } from '@/lib/remember';
import { copyText } from '@/lib/clipboard';
import { syncShares } from '@/lib/shares';
import { browserPosterLang, useT } from '@/lib/i18n';
import {
  MEDIA_TYPES, DEFAULT_CONFIG, DEFAULT_SURFACE_CONFIGS, PREVIEW_DEBOUNCE_MS,
  ALWAYS_SEND, DEFAULT_MEDIA_ID,
  readSession, encodeShare, decodeShare, cloneToAllSurfaces, fromStoredConfig,
  type ConfigState, type SurfaceConfigs,
} from './configurator-types';
import type { LoadedProfile } from './profile-panel';

// A media id that already names a season and episode.
export const EPISODE_ID_RE = /:\d+:\d+$/;

// Cap on the undo stack: deep enough for a real editing session, bounded so it
// can't grow without limit.
const HISTORY_MAX = 50;

// Remembers whether the fine-tuning controls are revealed. A preference about
// how the editor looks, not part of any config, so it outlives the session.
const FINE_KEY = 'xrdb-fine-tuning';

export type NoticeType = 'error' | 'success' | 'info';
export interface NoticeState { type: NoticeType; message: string }
export type FlashFn = (type: NoticeType, message: string, opts?: { persist?: boolean }) => void;

// Structural comparison: several config values are arrays or objects, where
// identity would report every render as a change.
export function sameConfigValue(a: unknown, b: unknown): boolean {
  if (a === b) return true;
  if (Array.isArray(a) && Array.isArray(b)) {
    return a.length === b.length && a.every((v, i) => sameConfigValue(v, b[i]));
  }
  if (a && b && typeof a === 'object' && typeof b === 'object') {
    const ka = Object.keys(a as object);
    const kb = Object.keys(b as object);
    if (ka.length !== kb.length) return false;
    return ka.every(k =>
      Object.prototype.hasOwnProperty.call(b, k) &&
      sameConfigValue((a as Record<string, unknown>)[k], (b as Record<string, unknown>)[k]));
  }
  return false;
}

/** The preview payload: what differs from the defaults, plus ALWAYS_SEND. */
export function previewPayload(cfg: ConfigState): Record<string, unknown> {
  const payload: Record<string, unknown> = {};
  for (const key of Object.keys(cfg) as (keyof ConfigState)[]) {
    if (ALWAYS_SEND.has(key as string) || !sameConfigValue(cfg[key], DEFAULT_CONFIG[key])) {
      payload[key as string] = cfg[key];
    }
  }
  return payload;
}

/**
 * The configurator's whole editing state: the four surface configs, the title
 * on preview, undo history, the live preview URL and what survives a reload.
 * Both the classic and the v4 configurator render from this one hook, so the
 * config they write and the URLs they build cannot drift apart.
 */
export function useConfiguratorState() {
  const t = useT();

  const [mediaType, setMediaType] = useState<MediaType>('poster');
  const [mediaId, setMediaId] = useState(DEFAULT_MEDIA_ID);
  // Whether the title on screen is one the user asked for. The preview may
  // replace its own default; it must never replace a choice.
  const [mediaPicked, setMediaPicked] = useState(false);
  const [previewEpisode, setPreviewEpisode] = useState({ season: 1, episode: 1 });
  const [mediaTitle, setMediaTitle] = useState('The Dark Knight (2008)');
  const [configs, setConfigs] = useState<SurfaceConfigs>(DEFAULT_SURFACE_CONFIGS);
  const [hydrated, setHydrated] = useState(false);
  // Instance render key (XRDB_API_KEY). Empty on an open instance.
  const [renderKey, setRenderKeyState] = useState('');
  const [remember, setRemember] = useState(false);
  const [fine, setFine] = useState(false);
  const config = configs[mediaType];
  // Mirror of the live configs, so undo/redo can read the current state without a
  // stale closure and without mutating refs inside a setState updater.
  const configsRef = useRef(configs);
  const [loadedProfile, setLoadedProfile] = useState<LoadedProfile | null>(null);

  // Restore persisted state after mount: the page is statically prerendered,
  // so reading storage during the first render mismatches the server HTML
  // (React #418). A share link (#c=…) beats the stored session and is consumed
  // from the URL so refreshes fall back to the session.
  useEffect(() => {
    const shared = window.location.hash.startsWith('#c=')
      ? decodeShare(window.location.hash.slice(3))
      : null;
    /* eslint-disable react-hooks/set-state-in-effect */
    if (shared) {
      setMediaType(shared.t);
      setMediaId(shared.id);
      setMediaPicked(true);
      setMediaTitle(shared.title);
      setConfigs(shared.cfgs);
      history.replaceState(null, '', window.location.pathname + window.location.search);
    } else {
      const storedType = readSession<string>('xrdb-media-type', 'poster');
      setMediaType(MEDIA_TYPES.some(m => m.id === storedType) ? (storedType as MediaType) : 'poster');
      setMediaId(readSession<string>('xrdb-media-id', DEFAULT_MEDIA_ID));
      setMediaPicked(readSession<boolean>('xrdb-media-picked', false));
      setMediaTitle(readSession<string>('xrdb-media-title', 'The Dark Knight (2008)'));
      const storedSurfaces = readSession<Record<string, unknown> | null>('xrdb-configs', null);
      if (storedSurfaces) {
        setConfigs(fromStoredConfig({ surfaces: storedSurfaces }));
      } else {
        const legacy = readSession<Partial<ConfigState> | null>('xrdb-config', null);
        setConfigs(legacy ? cloneToAllSurfaces({ ...DEFAULT_CONFIG, ...legacy }) : cloneToAllSurfaces({ ...DEFAULT_CONFIG, language: browserPosterLang() }));
      }
    }
    // Autosave is gated on the loaded profile, so it is restored with the settings.
    const restored = readSession<LoadedProfile | null>('xrdb-loaded-profile', null);
    setLoadedProfile(restored && restored.hasPassword && !restored.password
      ? { ...restored, password: rememberedPassword(restored.id) }
      : restored);
    setRenderKeyState(getRenderKey());
    setRemember(isRemembering());
    try { setFine(localStorage.getItem(FINE_KEY) === '1'); } catch { /* unavailable */ }
    setHydrated(true);
    /* eslint-enable react-hooks/set-state-in-effect */
  }, []);

  const [appliedTemplate, setAppliedTemplate] = useState<string | null>(null);
  const [notice, setNotice] = useState<NoticeState | null>(null);

  const [previewSrc, setPreviewSrc] = useState('');
  const [previewKey, setPreviewKey] = useState(0);
  const [imgLoading, setImgLoading] = useState(false);
  const [imgError, setImgError] = useState(false);
  const [previewNeedsKey, setPreviewNeedsKey] = useState(false);
  // True from the moment a control changes until the debounced render fires.
  const [previewPending, setPreviewPending] = useState(false);
  // When the image on screen finished rendering, for the caption.
  const [renderedAt, setRenderedAt] = useState<number | null>(null);

  const debounceRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const noticeTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [shareState, setShareState] = useState<'idle' | 'copied' | 'failed'>('idle');
  const shareTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  useEffect(() => () => {
    if (shareTimer.current) clearTimeout(shareTimer.current);
    if (noticeTimer.current) clearTimeout(noticeTimer.current);
  }, []);
  // Undo history: every config mutation snapshots the previous surface set.
  const historyRef = useRef<SurfaceConfigs[]>([]);
  const [canUndo, setCanUndo] = useState(false);
  const redoRef = useRef<SurfaceConfigs[]>([]);
  const [canRedo, setCanRedo] = useState(false);
  // A burst of edits to one field collapses into a single undo step.
  const lastEditRef = useRef<{ key: string; t: number } | null>(null);

  useEffect(() => {
    if (!hydrated) return; // don't clobber storage with defaults pre-restore
    try {
      sessionStorage.setItem('xrdb-media-type', JSON.stringify(mediaType));
      sessionStorage.setItem('xrdb-media-id', JSON.stringify(mediaId));
      sessionStorage.setItem('xrdb-media-picked', JSON.stringify(mediaPicked));
      sessionStorage.setItem('xrdb-media-title', JSON.stringify(mediaTitle));
      sessionStorage.setItem('xrdb-configs', JSON.stringify(configs));
      // The password is held for the lifetime of a tab and no longer.
      if (loadedProfile) {
        sessionStorage.setItem('xrdb-loaded-profile', JSON.stringify({ ...loadedProfile, password: '' }));
        rememberPassword(loadedProfile.id, loadedProfile.password);
      } else {
        sessionStorage.removeItem('xrdb-loaded-profile');
      }
    } catch { /* unavailable */ }
  }, [hydrated, mediaType, mediaId, mediaTitle, mediaPicked, configs, loadedProfile]);

  useEffect(() => {
    if (!hydrated) return;
    try { localStorage.setItem(FINE_KEY, fine ? '1' : '0'); } catch { /* unavailable */ }
  }, [hydrated, fine]);

  useEffect(() => { configsRef.current = configs; }, [configs]);

  const buildSrc = useCallback((type: MediaType, id: string, cfg: ConfigState) => (
    // Naming the loaded profile lets the preview apply its stored provider keys.
    renderUrl(type, id || DEFAULT_MEDIA_ID, JSON.stringify(previewPayload(cfg)), renderKey, loadedProfile?.previewToken)
  ), [renderKey, loadedProfile]);

  const applyRenderKey = useCallback((value: string) => {
    setRenderKeyState(value);
    setRenderKey(value);
  }, []);

  const applyRemember = useCallback((on: boolean) => {
    setRemember(on);
    setRemembering(on, renderKey);
    if (on && loadedProfile) rememberPassword(loadedProfile.id, loadedProfile.password);
  }, [renderKey, loadedProfile]);

  // A failed <img> does not say why. A keyed instance answers 401, so ask once.
  const probePreviewKey = useCallback(async (src: string) => {
    try {
      const res = await fetch(src, { method: 'HEAD' });
      setPreviewNeedsKey(res.status === 401);
    } catch (e) {
      console.warn('Could not check why the preview failed', e);
    }
  }, []);

  const triggerPreview = useCallback((type: MediaType, id: string, cfg: ConfigState, immediate = false) => {
    if (debounceRef.current) clearTimeout(debounceRef.current);
    const run = () => {
      setPreviewPending(false);
      setPreviewSrc(buildSrc(type, id, cfg));
      setPreviewKey(k => k + 1);
      setImgError(false);
      setPreviewNeedsKey(false);
      setImgLoading(true);
    };
    if (immediate) { run(); return; }
    setPreviewPending(true);
    debounceRef.current = setTimeout(run, PREVIEW_DEBOUNCE_MS);
  }, [buildSrc]);

  // Thumbnails are episode artwork, so the preview asks for one.
  const previewId = useMemo(() => {
    if (mediaType !== 'thumbnail' || EPISODE_ID_RE.test(mediaId)) return mediaId;
    return `${mediaId}:${previewEpisode.season}:${previewEpisode.episode}`;
  }, [mediaType, mediaId, previewEpisode]);

  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    triggerPreview(mediaType, previewId, config);
    return () => { if (debounceRef.current) clearTimeout(debounceRef.current); };
  }, [mediaType, previewId, config, triggerPreview]);

  const onPreviewLoad = useCallback(() => {
    setImgLoading(false);
    setRenderedAt(Date.now());
  }, []);

  const onPreviewError = useCallback(() => {
    setImgLoading(false);
    setImgError(true);
    void probePreviewKey(previewSrc);
  }, [probePreviewKey, previewSrc]);

  const mediaTypeLabel = t(MEDIA_TYPES.find(m => m.id === mediaType)?.label ?? mediaType);

  const otherSurfaceLabels = useMemo(() => {
    const names = MEDIA_TYPES.filter(m => m.id !== mediaType).map(m => t(m.label));
    if (names.length < 2) return names.join('');
    return t('{list} and {last}', { list: names.slice(0, -1).join(', '), last: names[names.length - 1] });
  }, [mediaType, t]);

  const flash = useCallback<FlashFn>((type, message, opts) => {
    setNotice({ type, message });
    if (noticeTimer.current) clearTimeout(noticeTimer.current);
    // Errors and persistent notices stay until dismissed.
    if (type !== 'error' && !opts?.persist) {
      noticeTimer.current = setTimeout(() => setNotice(null), 5000);
    }
  }, []);

  const pushHistory = useCallback((current: SurfaceConfigs) => {
    const h = historyRef.current;
    h.push(current);
    if (h.length > HISTORY_MAX) h.shift();
    setCanUndo(true);
    if (redoRef.current.length > 0) {
      redoRef.current = [];
      setCanRedo(false);
    }
  }, []);

  const undo = useCallback(() => {
    const prev = historyRef.current.pop();
    if (!prev) return;
    lastEditRef.current = null;
    redoRef.current.push(configsRef.current);
    setConfigs(prev);
    setCanRedo(true);
    setCanUndo(historyRef.current.length > 0);
    setAppliedTemplate(null);
    setNotice(null);
  }, []);

  const redo = useCallback(() => {
    const next = redoRef.current.pop();
    if (!next) return;
    lastEditRef.current = null;
    historyRef.current.push(configsRef.current);
    setConfigs(next);
    setCanUndo(true);
    setCanRedo(redoRef.current.length > 0);
    setAppliedTemplate(null);
    setNotice(null);
  }, []);

  const updateConfig = <K extends keyof ConfigState>(key: K, value: ConfigState[K]) => {
    if (configs[mediaType][key] === value) return;
    const now = Date.now();
    const last = lastEditRef.current;
    if (!last || last.key !== String(key) || now - last.t > 500) {
      pushHistory(configs);
    }
    lastEditRef.current = { key: String(key), t: now };
    setAppliedTemplate(null);
    setConfigs(cs => ({ ...cs, [mediaType]: { ...cs[mediaType], [key]: value } }));
  };

  /** An edit to one named surface, for settings the renderer reads from that surface alone. */
  const updateSurfaceConfig = <K extends keyof ConfigState>(surface: MediaType, key: K, value: ConfigState[K]) => {
    if (configs[surface][key] === value) return;
    const now = Date.now();
    const last = lastEditRef.current;
    const editKey = `${surface}.${String(key)}`;
    if (!last || last.key !== editKey || now - last.t > 500) pushHistory(configs);
    lastEditRef.current = { key: editKey, t: now };
    setAppliedTemplate(null);
    setConfigs(cs => ({ ...cs, [surface]: { ...cs[surface], [key]: value } }));
  };

  /** A whole-step change to the surface being edited: one undo step, no coalescing. */
  const mutateSurface = (fn: (cur: ConfigState) => ConfigState) => {
    lastEditRef.current = null;
    pushHistory(configs);
    setAppliedTemplate(null);
    setConfigs(cs => ({ ...cs, [mediaType]: fn(cs[mediaType]) }));
  };

  const moveRating = (r: string, dir: -1 | 1) => mutateSurface(cur => {
    const i = cur.ratings.indexOf(r);
    const j = i + dir;
    if (i < 0 || j < 0 || j >= cur.ratings.length) return cur;
    const ratings = [...cur.ratings];
    [ratings[i], ratings[j]] = [ratings[j], ratings[i]];
    return { ...cur, ratings };
  });

  const toggleRating = (r: string) => mutateSurface(cur => {
    const ratings = cur.ratings.includes(r) ? cur.ratings.filter(x => x !== r) : [...cur.ratings, r];
    // A tuned weighting is per-source, so changing the sources redistributes it.
    return { ...cur, ratings, ratingProviderWeights: syncShares(ratings, cur.ratingProviderWeights) };
  });

  const toggleBadge = (b: string) => mutateSurface(cur => ({
    ...cur, badges: cur.badges.includes(b) ? cur.badges.filter(x => x !== b) : [...cur.badges, b],
  }));

  const resetSurface = () => mutateSurface(() => ({ ...DEFAULT_CONFIG }));

  const applyTemplate = (tpl: Template) => {
    const parsed = tpl.config as Partial<ConfigState>;
    lastEditRef.current = null;
    pushHistory(configs);
    setConfigs(cs => ({ ...cs, [mediaType]: { ...cs[mediaType], ...parsed } }));
    setAppliedTemplate(tpl.id);
    flash('info', t('Template "{name}" applied to {type}', { name: tpl.name, type: mediaTypeLabel.toLowerCase() }));
  };

  // A profile carries the title it was last worked on. Only fields it names apply.
  const handleLoadPreview = (preview: ProfilePreview) => {
    if (preview.mediaType && MEDIA_TYPES.some(m => m.id === preview.mediaType)) {
      setMediaType(preview.mediaType as MediaType);
    }
    if (preview.id) { setMediaId(preview.id); setMediaPicked(true); }
    if (preview.title) setMediaTitle(preview.title);
  };

  const handleLoadConfigs = (loaded: SurfaceConfigs) => {
    lastEditRef.current = null;
    pushHistory(configs);
    setAppliedTemplate(null);
    setConfigs(loaded);
  };

  const copyToAllSurfaces = () => {
    lastEditRef.current = null;
    pushHistory(configs);
    setAppliedTemplate(null);
    setConfigs(cs => cloneToAllSurfaces(cs[mediaType]));
    flash('success', t('Applied {type} settings to every surface', { type: mediaTypeLabel.toLowerCase() }));
  };

  // Cmd/Ctrl+Z undoes the last config change, but not while typing in a field.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (!(e.metaKey || e.ctrlKey)) return;
      const k = e.key.toLowerCase();
      if (k !== 'z' && k !== 'y') return;
      const el = e.target as HTMLElement | null;
      const tag = el?.tagName;
      if (tag === 'INPUT' || tag === 'TEXTAREA' || el?.isContentEditable) return;
      e.preventDefault();
      if (k === 'y' || (k === 'z' && e.shiftKey)) redo();
      else undo();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [undo, redo]);

  // The release badge only draws a date for a title that has one ahead of it, so
  // the preview opens on an upcoming film while it is still on its own default.
  useEffect(() => {
    if (!hydrated || mediaPicked || !config?.releaseStatus) return;
    let cancelled = false;
    void (async () => {
      try {
        const titles = await upcomingTitles(config.providersCountry ?? '');
        if (cancelled || titles.length === 0) return;
        const pick = titles[0];
        const id = await renderIDFor(pick);
        if (cancelled || !id) return;
        setMediaId(id);
        setMediaTitle(pick.year ? `${pick.title} (${pick.year})` : pick.title);
      } catch (e) {
        console.warn('Could not fetch an upcoming title for the preview; keeping the default', e);
      }
    })();
    return () => { cancelled = true; };
  }, [hydrated, mediaPicked, config?.releaseStatus, config?.providersCountry]);

  const handleMediaSelect = (id: string, title: string) => {
    setMediaId(id);
    setMediaTitle(title);
    setMediaPicked(true);
  };

  const shareLink = () => {
    const fragment = encodeShare({ t: mediaType, id: mediaId, title: mediaTitle, cfgs: configs });
    return `${window.location.origin}${window.location.pathname}#c=${fragment}`;
  };

  const shareLook = async () => {
    const ok = await copyText(shareLink());
    setShareState(ok ? 'copied' : 'failed');
    if (shareTimer.current) clearTimeout(shareTimer.current);
    shareTimer.current = setTimeout(() => setShareState('idle'), 2000);
    if (ok) flash('success', t('Share link copied — anyone who opens it sees this exact look'));
    else flash('error', t('Could not copy the link — your browser blocked clipboard access'));
  };

  // The key a saved config installs under. Watched progress only reaches links
  // that use the profile ID, so the alias is skipped while it is on.
  const configKey = loadedProfile
    ? (configs.poster.watchedProgress ? loadedProfile.id : (loadedProfile.alias || loadedProfile.id))
    : '';

  return {
    hydrated, mediaType, setMediaType, mediaId, mediaTitle, mediaPicked, previewEpisode, setPreviewEpisode,
    configs, config, renderKey, remember, fine, setFine, loadedProfile, setLoadedProfile,
    appliedTemplate, notice, setNotice, flash,
    previewSrc, previewKey, imgLoading, imgError, previewNeedsKey, previewPending, renderedAt,
    onPreviewLoad, onPreviewError,
    shareState, shareLook, shareLink,
    canUndo, canRedo, undo, redo,
    updateConfig, updateSurfaceConfig, moveRating, toggleRating, toggleBadge, resetSurface, applyTemplate,
    handleLoadPreview, handleLoadConfigs, copyToAllSurfaces, handleMediaSelect,
    applyRenderKey, applyRemember, mediaTypeLabel, otherSurfaceLabels, configKey,
  };
}

export type ConfiguratorState = ReturnType<typeof useConfiguratorState>;
