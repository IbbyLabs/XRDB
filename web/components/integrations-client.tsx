'use client';

import { useState, useEffect, useCallback, useId, useRef } from 'react';
import { Check, AlertCircle, X, Plug, Eye, EyeOff, Trash2, ChevronDown, CircleHelp } from 'lucide-react';
import { fetchSettings, setSetting, deleteSetting } from '@/lib/api';
import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';

// ── Provider definitions ──────────────────────────────────────────────────────

export interface Integration {
  id: string;
  name: string;
  description: string;
  docsUrl: string;
  keys: { key: string; label: string; placeholder: string; hint?: string }[];
  accent: string;
}

export const INTEGRATIONS: Integration[] = [
  {
    id: 'tmdb',
    name: 'TMDB',
    description: msg('Artwork, metadata, and ratings — required for most features.'),
    docsUrl: 'https://developer.themoviedb.org/docs/getting-started',
    accent: '#01b4e4',
    keys: [
      {
        key: 'tmdb_read_token',
        label: msg('Read Access Token'),
        placeholder: 'eyJhbGciOiJIUzI1NiJ9…',
        hint: msg('Preferred — longer token starting with eyJ'),
      },
      {
        key: 'tmdb_api_key',
        label: msg('API Key (v3)'),
        placeholder: '8a7bcdef…',
        hint: msg('Legacy key, use the read token when possible'),
      },
    ],
  },
  {
    id: 'mdblist',
    name: 'MDBList',
    description: msg('Aggregated ratings from IMDb, RT, Metacritic, Letterboxd, and more.'),
    docsUrl: 'https://mdblist.com/api/',
    accent: '#8b5cf6',
    keys: [
      {
        key: 'mdblist_api_key',
        label: msg('API Key'),
        placeholder: 'ywgmcfc1…',
      },
    ],
  },
  {
    id: 'omdb',
    name: 'OMDB',
    description: msg('Supplemental ratings and data from the Open Movie Database.'),
    docsUrl: 'https://www.omdbapi.com/apikey.aspx',
    accent: '#f59e0b',
    keys: [
      {
        key: 'omdb_api_key',
        label: msg('API Key'),
        placeholder: 'abcd1234',
      },
    ],
  },
  {
    id: 'fanart',
    name: 'Fanart.tv',
    description: msg('High-quality fan-made artwork: logos, art posters, and thumbs.'),
    docsUrl: 'https://fanart.tv/get-an-api-key/',
    accent: '#10b981',
    keys: [
      {
        key: 'fanart_api_key',
        label: msg('API Key'),
        placeholder: 'a1b2c3d4…',
      },
    ],
  },
  {
    id: 'trakt',
    name: 'Trakt',
    description: msg('Direct Trakt community ratings with automatic IMDb ID lookup.'),
    docsUrl: 'https://trakt.tv/oauth/applications',
    accent: '#ed1c24',
    keys: [
      {
        key: 'trakt_client_id',
        label: msg('Client ID'),
        placeholder: 'abc123def456…',
        hint: msg('From your Trakt API application'),
      },
    ],
  },
  {
    id: 'simkl',
    name: 'SIMKL',
    description: msg('SIMKL community ratings with automatic IMDb ID lookup.'),
    docsUrl: 'https://simkl.com/apps/',
    accent: '#1cb0f6',
    keys: [
      {
        key: 'simkl_client_id',
        label: msg('Client ID'),
        placeholder: 'abc123…',
        hint: msg('From your SIMKL app registration'),
      },
    ],
  },
  {
    id: 'pmdb',
    name: 'PMDB',
    description: msg('PublicMetaDB community ratings.'),
    docsUrl: 'https://publicmetadb.com',
    accent: '#ebebeb',
    keys: [
      {
        key: 'pmdb_api_key',
        label: msg('API Key'),
        placeholder: 'pm-…',
        hint: msg('From your PMDB account settings'),
      },
    ],
  },
];

const TMDB_ONBOARDING_KEY = 'xrdb-integrations-tmdb-onboarding-v1';

// ── Helpers ───────────────────────────────────────────────────────────────────

function normalizeError(e: unknown): string {
  const text = (e as Error).message ?? 'Unknown error';
  if (text.includes('Failed to fetch') || text.includes('NetworkError'))
    return msg('Could not reach the backend.');
  if (text.includes('unauthorized') || text.includes('401'))
    return msg('Admin key required. Set XRDB_ADMIN_KEY on the server.');
  return text;
}

// ── Notice ────────────────────────────────────────────────────────────────────

function Notice({
  type, message, onDismiss, actionLabel, onAction,
}: { type: 'error' | 'success' | 'info'; message: string; onDismiss?: () => void; actionLabel?: string; onAction?: () => void }) {
  const t = useT();
  return (
    <div
      className={`notice flat ${type === 'error' ? 'down' : type === 'success' ? 'ok' : 'info'}`}
      role={type === 'error' ? 'alert' : 'status'}
      aria-live={type === 'error' ? 'assertive' : 'polite'}
    >
      {type === 'error' ? <AlertCircle size={14} aria-hidden /> : <Check size={14} aria-hidden />}
      <span style={{ flex: 1 }}>{message}</span>
      {actionLabel && onAction && (
        <button onClick={onAction} className="btn btn-tint">
          {actionLabel}
        </button>
      )}
      {onDismiss && (
        <button onClick={onDismiss} className="notice-dismiss" aria-label={t('Dismiss')}>
          <X size={12} aria-hidden />
        </button>
      )}
    </div>
  );
}

// ── Key input row ─────────────────────────────────────────────────────────────

function KeyRow({
  keyDef, isSet, source, onSave, onDelete,
}: {
  keyDef: Integration['keys'][0];
  isSet: boolean;
  source?: string;
  onSave: (value: string) => Promise<void>;
  onDelete: () => Promise<void>;
}) {
  const t = useT();
  const fromEnv = source === 'environment';
  const uid = useId();
  const [value, setValue] = useState('');
  const [show, setShow]   = useState(false);
  const [saving, setSaving]   = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [localError, setLocalError] = useState('');

  const handleSave = async () => {
    if (!value.trim()) { setLocalError(t('Enter a value to save')); return; }
    setSaving(true);
    setLocalError('');
    try {
      await onSave(value.trim());
      setValue('');
    } catch (e) {
      setLocalError(t(normalizeError(e)));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="field">
      <label className="label" htmlFor={uid}>
        {t(keyDef.label)}
        {isSet && <span className="sr-only"> {t('(configured)')}</span>}
      </label>
      {keyDef.hint && <span className="hint" style={{ marginTop: 0 }}>{t(keyDef.hint)}</span>}
      <div className="key-row" style={{ marginTop: 'var(--s1)' }}>
        <div className="key-input-wrap">
          <input
            id={uid}
            className="input"
            type={show ? 'text' : 'password'}
            value={value}
            onChange={e => { setValue(e.target.value); setLocalError(''); }}
            onKeyDown={e => { if (e.key === 'Enter') handleSave(); }}
            placeholder={
              fromEnv
                ? t('••••••••  (set in the environment — saving here overrides it)')
                : isSet
                  ? t('••••••••  (set — enter new value to replace)')
                  : keyDef.placeholder
            }
            autoComplete="off"
            spellCheck={false}
          />
          <button
            className="key-show-btn"
            type="button"
            onClick={() => setShow(v => !v)}
            aria-label={show ? t('Hide key') : t('Show key')}
          >
            {show ? <EyeOff size={13} aria-hidden /> : <Eye size={13} aria-hidden />}
          </button>
        </div>
        <button
          className="btn btn-ink"
          onClick={handleSave}
          disabled={saving || !value.trim()}
          style={{ flexShrink: 0 }}
        >
          {saving ? t('Saving…') : t('Save')}
        </button>
        {/* Nothing is stored for an environment value, so Remove would report
            success and change nothing. */}
        {isSet && !fromEnv && (
          <button
            className={`btn${confirmDelete ? ' btn-danger' : ' btn-tint'}`}
            onClick={async () => {
              if (deleting) return;
              // First click arms the confirm so a stray click can't wipe a key
              // the operator may not have stored anywhere else.
              if (!confirmDelete) { setConfirmDelete(true); return; }
              setDeleting(true);
              setLocalError('');
              try { await onDelete(); setConfirmDelete(false); }
              catch (e) { setLocalError(t(normalizeError(e))); }
              finally { setDeleting(false); }
            }}
            disabled={saving || deleting}
            aria-label={confirmDelete ? t('Confirm removing {label}', { label: t(keyDef.label) }) : t('Remove {label}', { label: t(keyDef.label) })}
            style={{ flexShrink: 0 }}
          >
            <Trash2 size={13} aria-hidden />
            {confirmDelete ? ` ${t('Confirm')}` : ''}
          </button>
        )}
      </div>
      {fromEnv && (
        <span className="hint" style={{ marginTop: 'var(--s1)' }}>
          {t('Set in the environment. Change it where the environment is defined, or save a value here to override it.')}
        </span>
      )}
      {localError && (
        <span className="hint hint-error" role="alert">{localError}</span>
      )}
    </div>
  );
}

// ── Provider row (progressive disclosure) ─────────────────────────────────────

function ProviderRow({
  integration, statuses, sources, statusKnown, onSave, onDelete, defaultOpen, rowId,
}: {
  integration: Integration;
  statuses: Record<string, boolean>;
  sources: Record<string, string>;
  statusKnown: boolean;
  onSave: (key: string, value: string) => Promise<void>;
  onDelete: (key: string) => Promise<void>;
  defaultOpen: boolean;
  rowId?: string;
}) {
  const t = useT();
  const uid = useId();
  const [open, setOpen] = useState(defaultOpen);
  const anySet = integration.keys.some(k => statuses[k.key]);

  return (
    <div className={`provider${open ? ' provider--open' : ''}`} id={rowId}>
      <button
        className="provider-summary"
        onClick={() => setOpen(v => !v)}
        aria-expanded={open}
        aria-controls={`${uid}-detail`}
      >
        <span className="provider-dot" style={{ background: integration.accent }} aria-hidden />
        <span className="provider-name">{integration.name}</span>
        <span className="provider-blurb">{t(integration.description)}</span>
        <span
          className={`provider-state${statusKnown && anySet ? ' provider-state--on' : ''}`}
        >
          {!statusKnown ? (
            <><CircleHelp size={10} aria-hidden /> {t('Status unavailable')}</>
          ) : anySet ? (
            <><Check size={10} aria-hidden /> {t('Connected')}</>
          ) : (
            <><Plug size={10} aria-hidden /> {t('Not connected')}</>
          )}
        </span>
        <ChevronDown size={14} className="provider-chevron" aria-hidden />
      </button>

      {/* inert (not hidden) keeps the collapse animation while removing the
          collapsed content from the tab order and the a11y tree, so
          aria-expanded="false" no longer hides reachable inputs. */}
      <div className="provider-detail" id={`${uid}-detail`} inert={!open}>
        <div className="provider-detail-inner">
          <div className="provider-detail-pad">
            <p className="hint provider-desc" style={{ marginTop: 0 }}>{t(integration.description)}</p>
            {integration.keys.map(k => (
              <KeyRow
                key={k.key}
                keyDef={k}
                isSet={!!statuses[k.key]}
                source={sources[k.key]}
                onSave={(value) => onSave(k.key, value)}
                onDelete={() => onDelete(k.key)}
              />
            ))}
            <a
              href={integration.docsUrl}
              className="docs-link"
              target="_blank"
              rel="noopener noreferrer"
            >
              {t('Get an API key →')}
            </a>
          </div>
        </div>
      </div>
    </div>
  );
}

// ── Main component ────────────────────────────────────────────────────────────

// embedded drops the page heading and outer width: inside the admin tabs the
// panel already has both, and a second page title reads as a nested page.
export function IntegrationsClient({ embedded = false }: { embedded?: boolean } = {}) {
  const t = useT();
  const [statuses, setStatuses] = useState<Record<string, boolean>>({});
  const [sources, setSources] = useState<Record<string, string>>({});
  const [loading, setLoading]   = useState(true);
  const [settingsUnauthorized, setSettingsUnauthorized] = useState(false);
  const [settingsLoadFailed, setSettingsLoadFailed] = useState(false);
  const [notice, setNotice]     = useState<{ type: 'error' | 'success' | 'info'; message: string } | null>(null);
  const [showTmdbPrompt, setShowTmdbPrompt] = useState(false);
  const noticeTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  const tmdbConfigured = !!statuses.tmdb_api_key || !!statuses.tmdb_read_token;

  const focusTmdbRow = useCallback(() => {
    const row = document.getElementById('integrations-tmdb');
    if (!row) return;
    const summary = row.querySelector<HTMLButtonElement>('.provider-summary');
    if (summary?.getAttribute('aria-expanded') === 'false') {
      summary.click();
    }
    row.scrollIntoView({ block: 'start', behavior: 'smooth' });
    const input = row.querySelector<HTMLInputElement>('input');
    window.setTimeout(() => input?.focus(), 0);
  }, []);

  const flash = useCallback((type: 'error' | 'success' | 'info', message: string) => {
    setNotice({ type, message });
    if (noticeTimer.current) clearTimeout(noticeTimer.current);
    if (type !== 'error') {
      noticeTimer.current = setTimeout(() => setNotice(null), 4000);
    }
  }, []);

  const loadStatuses = useCallback(async () => {
    try {
      const data = await fetchSettings();
      const map: Record<string, boolean> = {};
      const src: Record<string, string> = {};
      for (const s of data) {
        map[s.key] = s.set;
        if (s.source) src[s.key] = s.source;
      }
      setStatuses(map);
      setSources(src);
      setSettingsUnauthorized(false);
      setSettingsLoadFailed(false);
    } catch (e) {
      // 401 is expected when no admin key is set — show non-blocking info
      const text = normalizeError(e);
      if (text.includes('Admin key')) {
        setSettingsUnauthorized(true);
        setSettingsLoadFailed(false);
        flash('info', t('Admin key required to view/edit integration settings. Set XRDB_ADMIN_KEY in your environment.'));
      } else {
        setSettingsUnauthorized(false);
        setSettingsLoadFailed(true);
        flash('error', t(text));
      }
    } finally {
      setLoading(false);
    }
  }, [flash, t]);

  // eslint-disable-next-line react-hooks/set-state-in-effect
  useEffect(() => { loadStatuses(); }, [loadStatuses]);

  // Clear a pending notice timer on unmount so it can't setState after teardown.
  useEffect(() => () => { if (noticeTimer.current) clearTimeout(noticeTimer.current); }, []);

  useEffect(() => {
    if (loading) return;
    if (settingsLoadFailed) {
      // eslint-disable-next-line react-hooks/set-state-in-effect
      setShowTmdbPrompt(false);
      return;
    }
    if (settingsUnauthorized) {
      setShowTmdbPrompt(false);
      return;
    }
    if (tmdbConfigured) {
      setShowTmdbPrompt(false);
      try { localStorage.setItem(TMDB_ONBOARDING_KEY, 'seen'); } catch { /* unavailable */ }
      return;
    }
    try {
      setShowTmdbPrompt(localStorage.getItem(TMDB_ONBOARDING_KEY) !== 'seen');
    } catch {
      setShowTmdbPrompt(true);
    }
  }, [loading, tmdbConfigured, settingsUnauthorized, settingsLoadFailed]);

  const dismissTmdbPrompt = () => {
    setShowTmdbPrompt(false);
    try { localStorage.setItem(TMDB_ONBOARDING_KEY, 'seen'); } catch { /* unavailable */ }
  };

  const handleSave = async (key: string, value: string) => {
    await setSetting(key, value);
    setStatuses(s => ({ ...s, [key]: true }));
    setSources(s => ({ ...s, [key]: 'stored' }));
    flash('success', t('Key saved'));
  };

  const handleDelete = async (key: string) => {
    await deleteSetting(key);
    setStatuses(s => ({ ...s, [key]: false }));
    setSources(s => { const next = { ...s }; delete next[key]; return next; });
    flash('success', t('Key removed'));
    // A stored key can be sitting on top of an environment one, and only the
    // server knows what is left underneath it.
    await loadStatuses();
  };

  // When the settings fetch failed or was unauthorized, `statuses` is empty for
  // reasons unrelated to whether keys are set — so don't assert "not connected"
  // or a count the UI couldn't actually verify.
  const statusKnown = !settingsLoadFailed && !settingsUnauthorized;
  const connectedCount = INTEGRATIONS.filter(int =>
    int.keys.some(k => statuses[k.key]),
  ).length;

  return (
    <div className={embedded ? '' : 'pg'} style={embedded ? undefined : { maxWidth: '920px' }}>
      {!embedded && (
        <div className="page-head">
          <h1 className="page-title">{t('Integrations')}</h1>
          <p className="page-sub">
            {t('Connect third-party services. Keys are stored in the database and override environment variables.')}
            {!loading && statusKnown && ` ${t('{connected}/{total} configured.', { connected: connectedCount, total: INTEGRATIONS.length })}`}
          </p>
        </div>
      )}

      {!loading && !settingsLoadFailed && !settingsUnauthorized && showTmdbPrompt && !tmdbConfigured && (
        <div style={{ marginBottom: 'var(--s4)' }}>
          <Notice
            type="info"
            message={t('Shuffle and search need TMDB. Add that key first so the rest of the app works out of the box.')}
            actionLabel={t('Set up TMDB')}
            onAction={focusTmdbRow}
            onDismiss={dismissTmdbPrompt}
          />
        </div>
      )}

      {notice && (
        <div style={{ marginBottom: 'var(--s4)' }}>
          <Notice {...notice} onDismiss={() => setNotice(null)} />
        </div>
      )}

      {loading ? (
        <div className="provider-list" aria-busy="true">
          {[0, 1, 2, 3, 4, 5].map(i => (
            <div key={i} className="sk-block" style={{ height: '3.6rem', borderRadius: 'var(--r-panel)' }} />
          ))}
        </div>
      ) : (
        <div className="provider-list">
          {INTEGRATIONS.map((int, i) => (
            <ProviderRow
              key={int.id}
              integration={int}
              statuses={statuses}
              sources={sources}
              statusKnown={statusKnown}
              onSave={handleSave}
              onDelete={handleDelete}
              defaultOpen={i === 0 && statusKnown && connectedCount === 0}
              rowId={int.id === 'tmdb' ? 'integrations-tmdb' : undefined}
            />
          ))}
        </div>
      )}
    </div>
  );
}
