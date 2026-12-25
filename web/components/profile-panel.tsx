'use client';

import { useState, useEffect, useId, useRef, useCallback } from 'react';
import { forgetPassword, isRemembering } from '@/lib/remember';
import { Save, Download, Upload, FolderOpen, Trash2, LogOut, RefreshCw, History, Wand2, Lock } from 'lucide-react';
import {
  createProfile, getProfile, updateProfile, deleteProfile, exportProfile, importProfiles,
  renderOrigin, type ApiError, type MediaType, type ProfilePreview,
} from '@/lib/api';
import { toStoredConfig, fromStoredConfig, type SurfaceConfigs } from './configurator-types';
import { migrateLegacyConfig, type MigrateResult } from '@/lib/api';
import { CopyButton } from './copy-button';
import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';

const ALIAS_RE = /^[a-z]{3,32}$/;

// ── Recent profiles (this browser only) ────────────────────────────────────

interface RecentProfile {
  key: string;  // alias when set, otherwise id
  name: string;
}

const RECENTS_KEY = 'xrdb-recent-profiles';

function readRecents(): RecentProfile[] {
  try {
    const parsed: unknown = JSON.parse(localStorage.getItem(RECENTS_KEY) ?? '[]');
    if (!Array.isArray(parsed)) return [];
    // Stored data can be corrupted or from an older shape — keep only
    // well-formed entries so consumers can trust .key and .name.
    return parsed.filter((item): item is RecentProfile =>
      typeof item === 'object' && item !== null
      && typeof (item as RecentProfile).key === 'string'
      && typeof (item as RecentProfile).name === 'string');
  } catch { return []; }
}

function writeRecents(list: RecentProfile[]): RecentProfile[] {
  try { localStorage.setItem(RECENTS_KEY, JSON.stringify(list)); } catch { /* unavailable */ }
  return list;
}

function pushRecent(list: RecentProfile[], entry: RecentProfile): RecentProfile[] {
  return writeRecents([entry, ...list.filter(r => r.key !== entry.key)].slice(0, 5));
}

function dropRecent(list: RecentProfile[], ...keys: string[]): RecentProfile[] {
  return writeRecents(list.filter(r => !keys.includes(r.key)));
}

/** Preview tokens last two hours on the server; refresh well inside that. */
const PREVIEW_TOKEN_REFRESH_MS = 90 * 60 * 1000;

/** A profile this browser session has unlocked. */
export interface LoadedProfile {
  id: string;
  alias: string;
  name: string;
  hasPassword: boolean;
  password: string; // held in memory for this session only
  versionToken: string;
  /** Signed token the preview sends so this profile's own keys apply. */
  previewToken?: string;
  /** Providers this profile has its own key for. Names only — the values stay
   *  on the server. */
  keysSet?: string[];
}

export interface ProfilePanelProps {
  configs: SurfaceConfigs;
  mediaType: MediaType;
  mediaId: string;
  mediaTitle: string;
  /** Applies a loaded profile's own preview title, so a profile reopens on the
   *  title it was being worked on rather than the built-in default. */
  onLoadPreview: (preview: ProfilePreview) => void;
  loaded: LoadedProfile | null;
  setLoaded: (p: LoadedProfile | null) => void;
  onLoadConfigs: (configs: SurfaceConfigs) => void;
  flash: (type: 'error' | 'success' | 'info', message: string, opts?: { persist?: boolean }) => void;
  /** Typed provider keys wait for a deliberate save instead of going with the autosave. */
  keysWaitForSave?: boolean;
}

// The providers a profile owner can supply their own credential for. Must stay
// in step with provider.SupportedKeys on the server.
export const PROVIDER_KEY_FIELDS = [
  { id: 'tmdb',    label: 'TMDB' },
  { id: 'mdblist', label: 'MDBList' },
  { id: 'omdb',    label: 'OMDb' },
  { id: 'fanart',  label: 'Fanart.tv' },
  { id: 'trakt',   label: msg('Trakt client ID') },
  { id: 'simkl',   label: msg('SIMKL client ID') },
  { id: 'pmdb',    label: 'PMDB' },
  { id: 'customrating', label: msg('Custom rating URL'), placeholder: 'https://…?id={imdb}&key=…' },
] as const satisfies readonly { id: string; label: string; placeholder?: string }[];

/** Sign-in, create, autosave and the rest of a profile session, shared by the classic and v4 configurators. */
export function useProfile({
  configs, mediaType, mediaId, mediaTitle, loaded, setLoaded, onLoadConfigs, onLoadPreview, flash, keysWaitForSave = false,
}: ProfilePanelProps) {
  const t = useT();
  const uid = useId();
  const [alias, setAlias] = useState('');
  const [password, setPassword] = useState('');
  // Typed-in keys only; a saved value is never sent back to the browser.
  const [providerKeys, setProviderKeys] = useState<Record<string, string>>({});
  const loadedId = loaded?.id ?? '';
  const [keysFor, setKeysFor] = useState(loadedId);
  if (keysFor !== loadedId) {
    setKeysFor(loadedId);
    setProviderKeys({});
  }
  const [refused, setRefused] = useState<{ attempt: string; message: string } | null>(null);
  const [busy, setBusy] = useState(false);

  const [legacyInput, setLegacyInput] = useState('');
  const [migrating, setMigrating] = useState(false);
  const [migrateResult, setMigrateResult] = useState<MigrateResult | null>(null);
  const [migrateError, setMigrateError] = useState('');

  const [loadKey, setLoadKey] = useState('');
  const [loadPassword, setLoadPassword] = useState('');
  const [unlockPassword, setUnlockPassword] = useState('');
  // The recent whose chip turned out to need a password, so the form can say so.
  const [needsPasswordFor, setNeedsPasswordFor] = useState('');
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [recents, setRecents] = useState<RecentProfile[]>([]);
  // Serialized configs as last saved to / loaded from the server, so the panel
  // can tell the user when the current edit diverges from the stored profile.
  const [savedSnapshot, setSavedSnapshot] = useState('');
  // The config as it was loaded, created, or last saved by hand. Autosave does
  // not move it, so it stays a checkpoint worth returning to; the snapshot above
  // tracks the autosaved state and is only a fraction of a second behind.
  const [checkpoint, setCheckpoint] = useState('');
  // A profile restored after a page reload comes back without the password it
  // was unlocked with, so it cannot be written to until it is unlocked again.
  const locked = loaded !== null && loaded.hasPassword && !loaded.password;
  // The stored config is unknown until the panel has read it, which is the state
  // a restored profile starts in. Nothing is written while it is unknown.
  const reattaching = loaded !== null && savedSnapshot === '';
  const isDirty = loaded !== null && savedSnapshot !== '' && JSON.stringify(configs) !== savedSnapshot;
  // A refused save holds autosave until the next edit.
  const saveError = refused && refused.attempt === JSON.stringify([configs, providerKeys]) ? refused.message : '';
  // Autosave means there is no unsaved state to warn about, so the useful offer
  // is a way back to the checkpoint rather than a prompt to save.
  const canRevert = loaded !== null && checkpoint !== '' && JSON.stringify(configs) !== checkpoint;

  const handleRevert = () => {
    if (!canRevert) return;
    onLoadConfigs(JSON.parse(checkpoint) as SurfaceConfigs);
    flash('info', t('Settings put back to the last saved version'));
  };

  // Restored after mount — localStorage reads during the first render
  // mismatch the statically prerendered HTML (React #418).
  useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setRecents(readRecents());
  }, []);

  const configKey = loaded ? (loaded.alias || loaded.id) : '';
  // Usernames this browser has opened besides the loaded profile. Edits never reach those.
  const otherUsernames = loaded && !loaded.alias
    ? recents.map(r => r.key).filter(k => k !== configKey && /^[a-z]{3,32}$/.test(k)).slice(0, 3)
    : [];
  const sampleUrl = configKey
    ? `${renderOrigin()}/${mediaType}/${encodeURIComponent(mediaId)}?config=${encodeURIComponent(configKey)}`
      + (loaded?.versionToken ? `&v=${encodeURIComponent(loaded.versionToken)}` : '')
    : '';

  const validateAlias = (value: string): boolean => {
    if (!value) {
      flash('error', t('Pick a username — it is what you sign in with'));
      return false;
    }
    if (!ALIAS_RE.test(value)) {
      flash('error', t('Username must be 3-32 lowercase letters (a-z only)'));
      return false;
    }
    return true;
  };

  const handleCreate = async () => {
    const trimmedAlias = alias.trim().toLowerCase();
    if (!validateAlias(trimmedAlias)) return;
    if (!password) {
      flash('error', t('Choose a password — it protects your profile from edits'));
      return;
    }
    setBusy(true);
    try {
      const created = await createProfile({
        alias: trimmedAlias,
        type: mediaType,
        config: toStoredConfig(configs),
        password,
        preview: { mediaType, id: mediaId, title: mediaTitle },
      });
      setLoaded({
        id: created.id,
        alias: created.alias ?? '',
        name: created.name ?? '',
        hasPassword: true,
        password,
        versionToken: created.versionToken ?? '',
        previewToken: created.previewToken,
      });
      setAlias(''); setPassword('');
      setSavedSnapshot(JSON.stringify(configs));
      setCheckpoint(JSON.stringify(configs));
      setRecents(r => pushRecent(r, {
        key: created.alias || created.id,
        name: created.name || created.alias || created.id,
      }));
      flash('success', t('Profile saved. Your config key is "{key}"', { key: created.alias || created.id }), { persist: true });
    } catch (e) {
      flash('error', (e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const handleLoad = async (keyOverride?: string) => {
    const key = (keyOverride ?? loadKey).trim();
    // A recent chip carries only the key, so a protected profile refuses with no
    // way for the user to see why. Put the key in the form and ask for the
    // password rather than reporting an authorisation failure they cannot act on.
    const fromChip = keyOverride !== undefined;
    if (!key) { flash('error', t('Enter your username, or the profile ID if you made one before usernames')); return; }
    setBusy(true);
    try {
      const p = await getProfile(key, loadPassword || undefined);
      const loadedCfgs = fromStoredConfig(p.config);
      onLoadConfigs(loadedCfgs);
      if (p.preview) onLoadPreview(p.preview);
      setSavedSnapshot(JSON.stringify(loadedCfgs));
      setCheckpoint(JSON.stringify(loadedCfgs));
      setLoaded({
        id: p.id,
        alias: p.alias ?? '',
        name: p.name ?? '',
        hasPassword: !!p.hasPassword,
        password: loadPassword,
        versionToken: p.versionToken ?? '',
        previewToken: p.previewToken,
        keysSet: p.keysSet ?? [],
      });
      setLoadKey(''); setLoadPassword(''); setNeedsPasswordFor('');
      if (p.passwordRequired) promptForPassword(p.id);
      setRecents(r => pushRecent(r, {
        key: p.alias || p.id,
        name: p.name || p.alias || p.id,
      }));
      flash('success', t('Loaded "{name}" — you\'re now editing it', { name: p.name || p.alias || p.id }));
    } catch (e) {
      const text = (e as Error).message;
      if (fromChip && !loadPassword && /unauthorized/i.test(text)) {
        setLoadKey(key);
        setNeedsPasswordFor(key);
        flash('info', t('"{key}" is password-protected — enter its password to open it', { key }));
        requestAnimationFrame(() => document.getElementById(`${uid}-loadpw`)?.focus());
      } else {
        flash('error', text);
      }
    } finally {
      setBusy(false);
    }
  };

  const handleMigrate = async () => {
    setMigrating(true);
    setMigrateError('');
    setMigrateResult(null);
    try {
      const result = await migrateLegacyConfig(legacyInput);
      const cfgs = fromStoredConfig(result.config as Record<string, unknown>);
      onLoadConfigs(cfgs);
      setMigrateResult(result);
      flash('success', result.read === 1
        ? t('Brought 1 setting across. Save it as a profile to keep it.')
        : t('Brought {n} settings across. Save it as a profile to keep it.', { n: result.read }));
    } catch (e) {
      setMigrateError((e as Error).message);
    } finally {
      setMigrating(false);
    }
  };

  const passwordPromptedRef = useRef('');
  const promptForPassword = useCallback((id: string) => {
    if (passwordPromptedRef.current === id) return;
    passwordPromptedRef.current = id;
    flash('info', t('This profile has no password. Set one below so only you can edit it.'), { persist: true });
  }, [flash, t]);

  // Keeps the preview token fresh for a long editing session. A failed refresh
  // leaves the previous token in place.
  const loadedRef = useRef(loaded);
  useEffect(() => { loadedRef.current = loaded; });
  const canRefresh = loaded !== null && !locked;
  const refreshId = loaded?.id;
  useEffect(() => {
    if (!canRefresh || !refreshId) return;
    const timer = setInterval(() => {
      const current = loadedRef.current;
      if (!current || current.id !== refreshId) return;
      getProfile(current.id, current.password || undefined)
        .then(p => {
          const latest = loadedRef.current;
          if (p.previewToken && latest && latest.id === current.id) setLoaded({ ...latest, previewToken: p.previewToken });
        })
        .catch(e => console.warn('Could not refresh the preview token; keeping the current one', e));
    }, PREVIEW_TOKEN_REFRESH_MS);
    return () => clearInterval(timer);
  }, [canRefresh, refreshId, setLoaded]);
  const [newPassword, setNewPassword] = useState('');

  const handleSetPassword = async () => {
    if (!loaded || !newPassword) {
      flash('error', t('Enter the password you want to use'));
      return;
    }
    setBusy(true);
    try {
      const updated = await updateProfile(
        loaded.id,
        {
          name: loaded.name,
          type: mediaType,
          config: toStoredConfig(configs),
          preview: { mediaType, id: mediaId, title: mediaTitle },
          password: newPassword,
        },
        undefined,
      );
      setLoaded({
        ...loaded,
        hasPassword: true,
        password: newPassword,
        versionToken: updated.versionToken ?? '',
        previewToken: updated.previewToken ?? loaded.previewToken,
      });
      setNewPassword('');
      flash('success', t('Password set'));
    } catch (e) {
      flash('error', (e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const handleUpdate = async (silent = false) => {
    if (!loaded) return;
    setBusy(true);
    const attempt = JSON.stringify([configs, providerKeys]);
    const sendsKeys = !(silent && keysWaitForSave);
    const save = (withKeys: boolean) => updateProfile(
      loaded.id,
      {
        name: loaded.name,
        type: mediaType,
        config: toStoredConfig(configs),
        preview: { mediaType, id: mediaId, title: mediaTitle },
        // Only send keys the user actually typed, so an untouched field
        // leaves whatever is stored alone.
        ...(withKeys && sendsKeys && Object.keys(providerKeys).length > 0 ? { providerKeys } : {}),
      },
      loaded.password || undefined,
    );
    try {
      let updated;
      let keysDropped = false;
      try {
        updated = await save(true);
      } catch (e) {
        if ((e as ApiError).code !== 'secrets_unavailable' || Object.keys(providerKeys).length === 0) throw e;
        updated = await save(false);
        keysDropped = true;
      }
      // Adopt the new token so the install URLs shown from here on point at the
      // edited profile rather than the revision the client already handed out.
      setLoaded({
        ...loaded,
        versionToken: updated.versionToken ?? '',
        previewToken: updated.previewToken ?? loaded.previewToken,
        keysSet: updated.keysSet ?? loaded.keysSet,
      });
      if (updated.passwordRequired) promptForPassword(loaded.id);
      if (sendsKeys) setProviderKeys({});
      setRefused(null);
      setSavedSnapshot(JSON.stringify(configs));
      // Only a deliberate save moves the checkpoint; the autosave must not, or
      // there would be nothing left to revert to.
      if (!silent) setCheckpoint(JSON.stringify(configs));
      if (keysDropped) flash('info', t('Your changes are saved, but this server cannot store API keys, so the key you entered was not kept.'));
      else if (!silent) flash('success', t('Profile updated'));
    } catch (e) {
      setRefused({ attempt, message: (e as Error).message });
      flash('error', (e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  // A loaded profile saves itself: editing it is the intent, so there is
  // nothing to press. The write is debounced so dragging a slider stores one
  // revision rather than one per frame, and stays quiet so the panel does not
  // flash on every edit. Creating a profile still needs the button, because
  // that takes a name.
  // Reading the stored config back is what lets autosave resume: it is the
  // comparison isDirty needs, and the edits made before the reload are written
  // by the save that follows. The loaded config is deliberately not applied —
  // that would replace the work this exists to rescue.
  const reattachedRef = useRef('');
  useEffect(() => {
    if (!loaded || !reattaching || locked || busy) return;
    if (reattachedRef.current === loaded.id) return;
    reattachedRef.current = loaded.id;
    void (async () => {
      try {
        const p = await getProfile(loaded.id, loaded.password || undefined);
        const stored = JSON.stringify(fromStoredConfig(p.config));
        setSavedSnapshot(stored);
        setCheckpoint(stored);
        if (p.previewToken) setLoaded({ ...loaded, previewToken: p.previewToken });
        if (p.passwordRequired) promptForPassword(loaded.id);
      } catch (e) {
        reattachedRef.current = '';
        if (loaded.hasPassword) { forgetPassword(loaded.id); setLoaded({ ...loaded, password: '' }); }
        flash('error', t('Could not reattach to "{name}" — {error}', { name: loaded.name || loaded.id, error: (e as Error).message }));
      }
    })();
  }, [loaded, reattaching, locked, busy, flash, setLoaded, t, promptForPassword]);

  const autoSave = useRef(handleUpdate);
  useEffect(() => { autoSave.current = handleUpdate; });
  useEffect(() => {
    if (!isDirty || busy || locked || saveError) return;
    const timer = setTimeout(() => { void autoSave.current(true); }, 1500);
    return () => clearTimeout(timer);
  }, [isDirty, busy, locked, saveError, configs]);

  const handleDelete = async () => {
    if (!loaded) return;
    if (!confirmDelete) { setConfirmDelete(true); return; }
    setBusy(true);
    try {
      await deleteProfile(loaded.id, loaded.password || undefined);
      setRecents(r => dropRecent(r, loaded.id, loaded.alias));
      setLoaded(null);
      setConfirmDelete(false);
      flash('success', t('Profile deleted'));
    } catch (e) {
      flash('error', (e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const handleExport = async () => {
    if (!loaded) return;
    try {
      const envelope = await exportProfile(loaded.id, loaded.password || undefined);
      const blob = new Blob([JSON.stringify(envelope, null, 2)], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `xrdb-profile-${loaded.id}.json`;
      // Anchor must be in the DOM for the click to register in some browsers
      // (notably mobile), and the object URL must outlive the click — revoking
      // it synchronously cancels the download.
      a.style.display = 'none';
      document.body.appendChild(a);
      a.click();
      setTimeout(() => { document.body.removeChild(a); URL.revokeObjectURL(url); }, 0);
      flash('success', t('Profile exported'));
    } catch (e) {
      flash('error', (e as Error).message);
    }
  };

  const fileInputRef = useRef<HTMLInputElement>(null);

  const handleImportFile = async (file: File) => {
    if (!password) {
      flash('error', t('Enter a password above first. Imported profiles are protected with it'));
      return;
    }
    setBusy(true);
    try {
      const envelope = JSON.parse(await file.text());
      const result = await importProfiles(envelope, password);
      const parts = [result.imported === 1
        ? t('Imported 1 profile')
        : t('Imported {n} profiles', { n: result.imported })];
      if (result.skipped) parts.push(t('{n} skipped', { n: result.skipped }));
      flash(result.imported > 0 ? 'success' : 'info', parts.join(', ') + t('. Load one by its ID or alias.'));
    } catch (e) {
      const reason = e instanceof SyntaxError ? t('not a valid XRDB profile file') : (e as Error).message;
      flash('error', t('Import failed — {reason}', { reason }));
    } finally {
      setBusy(false);
    }
  };

  return {
    t, uid, alias, setAlias, password, setPassword, providerKeys, setProviderKeys, refused, setRefused, busy, setBusy, legacyInput, setLegacyInput, migrating, setMigrating, migrateResult, setMigrateResult, migrateError, setMigrateError, loadKey, setLoadKey, loadPassword, setLoadPassword, unlockPassword, setUnlockPassword, needsPasswordFor, setNeedsPasswordFor, confirmDelete, setConfirmDelete, recents, setRecents, savedSnapshot, setSavedSnapshot, checkpoint, setCheckpoint, locked, reattaching, isDirty, saveError, canRevert, handleRevert, configKey, otherUsernames, sampleUrl, validateAlias, handleCreate, handleLoad, handleMigrate, passwordPromptedRef, promptForPassword, loadedRef, canRefresh, refreshId, newPassword, setNewPassword, handleSetPassword, handleUpdate, reattachedRef, autoSave, handleDelete, handleExport, fileInputRef, handleImportFile,
  };
}

export type ProfileSession = ReturnType<typeof useProfile>;

export function ProfilePanel(props: ProfilePanelProps) {
  const { loaded, setLoaded } = props;
  const {
    t, uid, alias, setAlias, password, setPassword, providerKeys, setProviderKeys, busy, legacyInput, setLegacyInput, migrating, migrateResult, migrateError, setMigrateError, loadKey, setLoadKey, loadPassword, setLoadPassword, unlockPassword, setUnlockPassword, needsPasswordFor, confirmDelete, setConfirmDelete, recents, locked, reattaching, isDirty, saveError, canRevert, handleRevert, configKey, otherUsernames, sampleUrl, handleCreate, handleLoad, handleMigrate, newPassword, setNewPassword, handleSetPassword, handleUpdate, handleDelete, handleExport, fileInputRef, handleImportFile,
  } = useProfile(props);
  // ── Editing an unlocked profile ─────────────────────────────────────────
  if (loaded) {
    return (
      <div className="panel">
        <div className="panel-body cfg-fields">
          <div className="profile-banner">
            <span className="profile-banner-name">
              {loaded.name || loaded.alias || loaded.id}
              {isDirty && <span className="profile-dirty">{saveError ? ` · ${t('Not saved')}` : ` · ${t('Saving…')}`}</span>}
              {locked && <span className="profile-locked"> · {t('Locked')}</span>}
            </span>
            <span className="hint" style={{ marginTop: 0 }} role="status">
              {locked
                ? t('Nothing is being saved. {reason}', { reason: isRemembering() ? t('Enter the password once and this device remembers it.') : t('Your password is not kept after a page reload.') })
                : reattaching
                  ? t('Reconnecting to this profile…')
                  : isDirty && saveError
                    ? t('Not saved: {error} Edit anything to try again.', { error: saveError.replace(/\.?$/, '.') })
                  : isDirty
                    ? t('Storing your changes to “{key}”.', { key: configKey })
                    : t('Saving to “{key}” as you edit. Only artwork URLs with config={key} change.', { key: configKey })}
            </span>
            {otherUsernames.length > 0 && !locked && (
              <div className="notice notice-warn" role="note" style={{ flexDirection: 'column', alignItems: 'flex-start' }}>
                <span>
                  {t('This profile has no username. If your addon’s artwork URL says')}
                  {' '}config={otherUsernames.join(` ${t('or')} config=`)}{t(', that is a different profile and these edits do not reach it.')}
                </span>
                <div style={{ display: 'flex', gap: 'var(--sp-2)', flexWrap: 'wrap' }}>
                  {otherUsernames.map(k => (
                    <button key={k} type="button" className="btn btn-ghost btn-sm" disabled={busy}
                      onClick={() => void handleLoad(k)}>
                      {t('Open {name}', { name: k })}
                    </button>
                  ))}
                </div>
              </div>
            )}
            {locked && (
              <form
                className="notice notice-warn profile-unlock"
                onSubmit={e => { e.preventDefault(); if (unlockPassword) setLoaded({ ...loaded, password: unlockPassword }); setUnlockPassword(''); }}
              >
                <Lock size={14} aria-hidden />
                <div className="field" style={{ flex: 1, minWidth: 0 }}>
                  <label className="label" htmlFor={`${uid}-unlock`}>
                    {t('Password for “{name}”', { name: loaded.name || loaded.alias || loaded.id })}
                  </label>
                  <input
                    id={`${uid}-unlock`}
                    className="input"
                    type="password"
                    value={unlockPassword}
                    onChange={e => setUnlockPassword(e.target.value)}
                    autoComplete="current-password"
                  />
                  <span className="hint">
                    {t('Enter it to carry on where you left off. The edits you have made since are saved as soon as it unlocks.')}
                  </span>
                </div>
                <button type="submit" className="btn btn-primary btn-sm" disabled={busy || !unlockPassword}>
                  {t('Unlock')}
                </button>
              </form>
            )}
            {canRevert && (
              <button
                type="button"
                className="btn btn-ghost btn-sm"
                onClick={handleRevert}
                disabled={busy}
                title={t('Put the settings back to how they were when you opened this profile')}
              >
                <History size={13} aria-hidden />
                {t('Revert changes')}
              </button>
            )}
          </div>

          <div className="field">
            <span className="label">{t('Config key')}</span>
            <div className="urlbar">
              <code className="urlbar-code">{configKey}</code>
              <CopyButton text={configKey} label={t('Copy config key')} />
            </div>
            {loaded.alias && (
              <span className="hint">{t('Alias “{alias}” — ID {id} also works', { alias: loaded.alias, id: loaded.id })}</span>
            )}
          </div>

          <div className="field">
            <span className="label">{t('Artwork URL for this title')}</span>
            <div className="urlbar">
              <code className="urlbar-code" title={sampleUrl}>{sampleUrl}</code>
              <CopyButton text={sampleUrl} label={t('Copy artwork URL')} />
            </div>
            <span className="hint">
              {t('One example image, for previewing or sharing. This is not the value your addon wants — that is the config key above.')}
            </span>
          </div>

          {!loaded.hasPassword && (
            <div className="field" style={{ borderTop: '1px solid var(--border)', paddingTop: 'var(--sp-4)' }}>
              <label className="label" htmlFor={`${uid}-setpw`}>{t('Set a Password')}</label>
              <input
                id={`${uid}-setpw`}
                className="input"
                type="password"
                value={newPassword}
                onChange={e => setNewPassword(e.target.value)}
                autoComplete="new-password"
              />
              <span className="hint">{t('This profile has no password, so anyone who knows its username can change or delete it. Set one to lock it.')}</span>
              <button className="btn btn-primary" onClick={() => void handleSetPassword()} disabled={busy || !newPassword}>
                <Save size={13} aria-hidden />
                {t('Set Password')}
              </button>
            </div>
          )}

          <div className="field" style={{ borderTop: '1px solid var(--border)', paddingTop: 'var(--sp-4)' }}>
            <span className="label">{t('Your own API keys')}</span>
            {!loaded.hasPassword ? (
              <div className="notice notice-warn" role="note">
                <span>
                  {t('Set a password on this profile before adding your own API keys. Without one, anyone who knows the profile ID can read it — and that would include your keys.')}
                </span>
              </div>
            ) : (
              <>
                <span className="hint" style={{ marginTop: 0, marginBottom: 'var(--sp-2)' }}>
                  {t('Optional. A key here is used for this profile instead of the server’s, which gets you your own rate limits. Leave a field blank to keep using the server’s key. Saved keys are never shown again and never leave the server.')}
                </span>
                {PROVIDER_KEY_FIELDS.map(f => (
                  <div className="field" key={f.id} style={{ marginBottom: 'var(--sp-2)' }}>
                    <label className="label" htmlFor={`${uid}-key-${f.id}`}>
                      {t(f.label)}
                      {loaded.keysSet?.includes(f.id) && (
                        <span className="hint" style={{ marginLeft: 'var(--sp-2)' }}>{t('saved')}</span>
                      )}
                    </label>
                    <input
                      id={`${uid}-key-${f.id}`}
                      className="input"
                      type="password"
                      value={providerKeys[f.id] ?? ''}
                      onChange={e => setProviderKeys({ ...providerKeys, [f.id]: e.target.value })}
                      placeholder={loaded.keysSet?.includes(f.id) ? t('Saved — type to replace') : ('placeholder' in f ? f.placeholder : t('Using the server key'))}
                      spellCheck={false}
                      autoComplete="new-password"
                    />
                  </div>
                ))}
                <span className="hint">
                  {t('Removing the password removes the stored keys with it.')}
                </span>
              </>
            )}
          </div>

          <div className="cfg-actions">
            <button className="btn btn-primary" onClick={() => void handleUpdate()} disabled={busy}>
              <RefreshCw size={13} aria-hidden />
              {t('Update profile')}
            </button>
            <button className="btn btn-ghost" onClick={handleExport} disabled={busy} aria-label={t('Export profile as JSON')}>
              <Download size={13} aria-hidden />
              {t('Export')}
            </button>
          </div>

          <div className="cfg-actions">
            <button
              className="btn btn-ghost"
              onClick={() => { setLoaded(null); setConfirmDelete(false); }}
              disabled={busy}
            >
              <LogOut size={13} aria-hidden />
              {t('Close')}
            </button>
            <button className="btn btn-danger" onClick={handleDelete} disabled={busy}>
              <Trash2 size={13} aria-hidden />
              {confirmDelete ? t('Press again to delete') : t('Delete')}
            </button>
          </div>
          {confirmDelete && (
            <span className="hint hint-error" role="alert">
              {t('Deleting removes this profile permanently — every URL using it stops working.')}
            </span>
          )}
        </div>
      </div>
    );
  }

  // ── Create new / load existing ──────────────────────────────────────────
  return (
    <div className="panel">
      <div className="panel-body cfg-fields">
        <h3 className="label" style={{ margin: 0 }}>{t('Sign in')}</h3>
        <div className="field">
          <label className="label" htmlFor={`${uid}-loadkey`}>{t('Username')}</label>
          <span className="hint" style={{ marginTop: 0, marginBottom: 'var(--sp-1)' }}>
            {t('A profile made before usernames signs in with its ID.')}
          </span>
          <input
            id={`${uid}-loadkey`}
            className="input"
            value={loadKey}
            onChange={e => setLoadKey(e.target.value)}
            onKeyDown={e => { if (e.key === 'Enter') void handleLoad(); }}
            placeholder={t('username or profile ID')}
            spellCheck={false}
            autoComplete="username"
          />
        </div>
        <div className="field">
          <label className="label" htmlFor={`${uid}-loadpw`}>
            {t('Password')}{needsPasswordFor && needsPasswordFor === loadKey.trim() ? ` ${t('— required for this profile')}` : ''}
          </label>
          <input
            id={`${uid}-loadpw`}
            className="input"
            type="password"
            value={loadPassword}
            onChange={e => setLoadPassword(e.target.value)}
            onKeyDown={e => { if (e.key === 'Enter') void handleLoad(); }}
            autoComplete="current-password"
          />
        </div>
        <button className="btn btn-ghost" onClick={() => void handleLoad()} disabled={busy}>
          <FolderOpen size={13} aria-hidden />
          {busy ? t('Signing in…') : t('Sign in')}
        </button>

        <div style={{ borderTop: '1px solid var(--border)', paddingTop: 'var(--sp-4)' }}>
          <h3 className="label" style={{ margin: 0 }}>{t('New here?')}</h3>
          <span className="hint" style={{ marginTop: 'var(--sp-1)', display: 'block' }}>
            {t('Pick a username and a password, and the settings you have now are saved under them.')}
          </span>
        </div>

        <div className="field">
          <label className="label" htmlFor={`${uid}-alias`}>{t('Username')}</label>
          <input
            id={`${uid}-alias`}
            data-register-username
            className="input"
            value={alias}
            onChange={e => setAlias(e.target.value.toLowerCase())}
            placeholder={t('myposters')}
            spellCheck={false}
            autoComplete="username"
          />
          <span className="hint">
            {t('Three to thirty-two lowercase letters. This is what you sign in with and what your config key becomes.')}
          </span>
        </div>

        <div className="field">
          <label className="label" htmlFor={`${uid}-pw`}>{t('Password')}</label>
          <input
            id={`${uid}-pw`}
            className="input"
            type="password"
            value={password}
            onChange={e => setPassword(e.target.value)}
            autoComplete="new-password"
          />
          <span className="hint">{t('Required. Protects your profile from edits, and any profile you import')}</span>
        </div>

        <button className="btn btn-primary" onClick={handleCreate} disabled={busy}>
          <Save size={13} aria-hidden />
          {busy ? t('Creating…') : t('Create profile')}
        </button>

        <div className="field" style={{ borderTop: '1px solid var(--border)', paddingTop: 'var(--sp-4)' }}>
          <label className="label" htmlFor={`${uid}-legacy`}>{t('Coming from v2?')}</label>
          <span className="hint" style={{ marginTop: 0, marginBottom: 'var(--sp-2)' }}>
            {t('Paste an old artwork URL, its query string, or the config JSON. Your settings are translated into this configurator, then you can save them as a profile.')}
          </span>
          <textarea
            id={`${uid}-legacy`}
            className="input"
            style={{ minHeight: '4.5rem', resize: 'vertical', fontFamily: 'var(--font-mono-stack)', fontSize: 'var(--text-xs)' }}
            value={legacyInput}
            onChange={e => { setLegacyInput(e.target.value); setMigrateError(''); }}
            placeholder="https://old-host/poster/imdb:tt0816692.jpg?posterRatings=imdb,tomatoes&lang=en"
            spellCheck={false}
            autoComplete="off"
            aria-describedby={migrateError ? `${uid}-legacy-error` : undefined}
            aria-invalid={migrateError ? true : undefined}
          />
          {migrateError && (
            <span className="hint hint-error" id={`${uid}-legacy-error`} role="alert">
              {migrateError}{' '}{t('Copy the whole URL from your media app, including everything after the question mark (?).')}
            </span>
          )}
          {migrateResult && !migrateError && (
            <span className="hint" role="status">
              {migrateResult.read === 1 ? t('Brought 1 setting across.') : t('Brought {n} settings across.', { n: migrateResult.read })}
              {migrateResult.carriedUntouched?.length
                ? ` ${t('{n} had no match here and were left off: {list}.', { n: migrateResult.carriedUntouched.length, list: migrateResult.carriedUntouched.join(', ') })}`
                : ` ${t('Everything had a match here.')}`}
              {' '}{t('Check the preview, then save it as a profile below.')}
            </span>
          )}
          <button
            className="btn btn-ghost"
            style={{ marginTop: 'var(--sp-2)' }}
            onClick={() => void handleMigrate()}
            disabled={migrating || !legacyInput.trim()}
          >
            <Wand2 size={13} aria-hidden />
            {migrating ? t('Converting…') : t('Convert to v3')}
          </button>
        </div>


        <input
          ref={fileInputRef}
          type="file"
          accept="application/json,.json"
          style={{ display: 'none' }}
          onChange={e => {
            const file = e.target.files?.[0];
            if (file) void handleImportFile(file);
            e.target.value = ''; // allow re-importing the same file
          }}
        />
        <button
          className="btn btn-ghost"
          onClick={() => fileInputRef.current?.click()}
          disabled={busy}
          aria-label={t('Import a profile from a JSON file')}
        >
          <Upload size={13} aria-hidden />
          {t('Import from file')}
        </button>

        {recents.length > 0 && (
          <div className="field">
            <span className="label">
              <History size={12} aria-hidden style={{ verticalAlign: '-2px', marginRight: 'var(--sp-1)' }} />
              {t('Recent on this browser')}
            </span>
            <div className="pin-row">
              {recents.map(r => (
                <button
                  key={r.key}
                  className="chip"
                  onClick={() => void handleLoad(r.key)}
                  disabled={busy}
                  title={t('Load "{name}" ({key})', { name: r.name, key: r.key })}
                >
                  {r.name}
                </button>
              ))}
            </div>
            <span className="hint">
              {t('Password-protected profiles still need their password above.')}
            </span>
          </div>
        )}
      </div>
    </div>
  );
}
