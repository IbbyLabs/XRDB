'use client';

import { useState, useId } from 'react';
import { Rocket, ExternalLink } from 'lucide-react';
import { installToAIOM, renderOrigin } from '@/lib/api';
import { CopyButton } from './copy-button';
import { PUBLIC_INSTANCE_NAME, PUBLIC_INSTANCE_URL } from '@/lib/brand';
import { useIsCanonicalHost } from './public-instance-card';
import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';

export const PUBLIC_INSTANCES = [
  { label: 'ElfHosted', url: 'https://aiometadata.elfhosted.com' },
  { label: 'Midnight',  url: 'https://aiometadatafortheweebs.midnightignite.me' },
  { label: 'Kuu',       url: 'https://aiometadata.stremio.ru' },
  { label: 'Viren',     url: 'https://aiometadata.viren070.me' },
  { label: 'Yeb',       url: 'https://aiometadata.fortheweak.cloud' },
  { label: 'Nhyira',    url: 'https://aiometadatafortheweak.nhyira.dev' },
  { label: 'Omni',      url: 'https://aiometadata.12312023.xyz' },
  { label: 'ATBP',      url: 'https://aiomd.atbphosting.com' },
  { label: 'Wizaardd',  url: 'https://aiometadata.forthewizards.uk' },
];

export function normaliseOrigin(raw: string): string {
  try {
    return new URL(raw.trim()).origin;
  } catch {
    return raw;
  }
}

export function isValidUrl(raw: string): boolean {
  try {
    const u = new URL(raw);
    return u.protocol === 'http:' || u.protocol === 'https:';
  } catch { return false; }
}

const PUBLIC_URLS = new Set(PUBLIC_INSTANCES.map(i => normaliseOrigin(i.url)));

/** Artwork URL patterns for AIOMetadata's custom-art fields. On a keyed
 *  instance the render key rides along so AIOMetadata's server-side fetches
 *  authenticate. */
/** Hide the render key in a displayed URL. It authenticates the whole instance,
 *  and these patterns get pasted into chat when someone asks for help, so the
 *  copy button carries the real value and the screen never shows it. */
export function maskRenderKey(url: string): string {
  return url.replace(/([?&]key=)[^&]+/, '$1••••••••');
}

export function aiomPatterns(configKey: string, renderKey?: string, versionToken?: string) {
  const origin = renderOrigin();
  const params = new URLSearchParams();
  if (configKey) params.set('config', configKey);
  if (renderKey) params.set('key', renderKey);
  // Stremio holds poster images for 24-48h client-side regardless of the TTL
  // the server sends, so an edited profile only becomes visible if the URL
  // itself changes. The server ignores this parameter when rendering.
  if (versionToken) params.set('v', versionToken);
  const qs = params.toString();
  const suffix = qs ? `?${qs}` : '';
  // {id} is the catalogue item's own id, which is always set. {imdb_id} is
  // empty for anime and TVDB-sourced items, and AIOMetadata drops the whole
  // URL when a placeholder it references has no value, so those titles would
  // silently keep their plain artwork. XRDB reads tt, tmdb:, tvdb:, kitsu:,
  // mal: and anilist: ids.
  return {
    poster:    `${origin}/poster/{id}${suffix}`,
    backdrop:  `${origin}/backdrop/{id}${suffix}`,
    // Wide cards on AIOMetadata's catalogue rows.
    landscape: `${origin}/backdrop/{id}${suffix}`,
    logo:      `${origin}/logo/{id}${suffix}`,
    // Episode thumbnails carry the season/episode so XRDB renders and rates the
    // specific episode. {season}/{episode} are AIOMetadata placeholders.
    thumbnail: `${origin}/thumbnail/{id}:{season}:{episode}${suffix}`,
  };
}

/** Install URLs for XRDB's own Stremio addon, bound to a saved profile.
 *
 *  The manifest URL is the install identity, so it deliberately carries no
 *  version token: the token rides on the artwork URLs inside each meta
 *  response, which Stremio refetches, so an edit lands without reinstalling. */
export function stremioInstall(configKey: string) {
  const manifest = `${renderOrigin()}/stremio/c/${encodeURIComponent(configKey)}/manifest.json`;
  return {
    manifest,
    // stremio:// hands the URL to the desktop or mobile app directly.
    deepLink: manifest.replace(/^https?:\/\//, 'stremio://'),
  };
}

interface InstallPanelProps {
  /** Saved profile key (alias preferred, else ID); empty = unsaved config. */
  configKey: string;
  /** Instance render key (XRDB_API_KEY) the operator entered, if any. */
  renderKey: string;
  /** Profile revision token, folded into the emitted URLs. */
  versionToken?: string;
  onRenderKeyChange: (value: string) => void;
  remember: boolean;
  onRememberChange: (on: boolean) => void;
  onNotice: (type: 'error' | 'success' | 'info', message: string) => void;
}

export function InstallPanel({ configKey, renderKey, versionToken, onRenderKeyChange, remember, onRememberChange, onNotice }: InstallPanelProps) {
  const t = useT();
  const canonicalHost = useIsCanonicalHost();
  const uid = useId();
  const [selectedInstance, setSelectedInstance] = useState(PUBLIC_INSTANCES[0].url);
  const [customUrl, setCustomUrl] = useState('');
  const isCustom = selectedInstance === '__custom__';
  const baseUrl = isCustom ? customUrl.trim() : selectedInstance;
  const isPublic = PUBLIC_URLS.has(normaliseOrigin(baseUrl));
  const customUrlIsValid = !isCustom || isValidUrl(customUrl.trim());
  const [userUUID, setUserUUID] = useState('');
  const [password, setPassword] = useState('');
  const [addonPassword, setAddonPassword] = useState('');
  const [installing, setInstalling] = useState(false);
  const [installUrl, setInstallUrl] = useState('');

  const patterns = aiomPatterns(configKey, renderKey, versionToken);
  const stremio = stremioInstall(configKey);

  const handleInstall = async () => {
    setInstalling(true);
    setInstallUrl('');
    try {
      const result = await installToAIOM({
        baseUrl,
        userUUID: userUUID.trim(),
        password,
        addonPassword: !isPublic && addonPassword ? addonPassword : undefined,
        posterUrlPattern: patterns.poster,
        backgroundUrlPattern: patterns.backdrop,
        landscapeUrlPattern: patterns.landscape,
        logoUrlPattern: patterns.logo,
        episodeThumbnailUrlPattern: patterns.thumbnail,
      });
      setInstallUrl(result.installUrl);
      onNotice('success', result.message);
    } catch (e) {
      onNotice('error', (e as Error).message);
    } finally {
      setInstalling(false);
    }
  };

  return (
    <div className="panel">
      <div className="panel-body cfg-fields">
        {canonicalHost && (
        <div className="field">
          <span className="label">{t('Not saved a profile yet?')}</span>
          <span className="hint" style={{ marginTop: 0 }}>
            {t('The public instance at')}{' '}
            <a href={PUBLIC_INSTANCE_URL} target="_blank" rel="noreferrer">xrdb.elfhosted.com</a>
            {t(', hosted by {name}, has far more capacity than this server. Configure and save there instead. Profiles do not carry across: one saved here stays here.', { name: PUBLIC_INSTANCE_NAME })}
          </span>
        </div>
        )}
        <div className="field">
          <label className="label" htmlFor={`${uid}-instance-key`}>{t('Instance API key')}</label>
          <input
            id={`${uid}-instance-key`}
            className="input"
            type="password"
            value={renderKey}
            onChange={e => onRenderKeyChange(e.target.value)}
            placeholder={t('Only if this instance sets XRDB_API_KEY')}
            spellCheck={false}
            autoComplete="off"
            aria-label={t('Instance API key')}
          />
          <span className="hint">
            {t('Needed only when the server sets')} <code>XRDB_API_KEY</code>
            {t(". It's woven into the preview, image URLs, and the patterns below, and lets you save profiles.")} {remember ? t('Remembered on this device.') : t('Kept in this browser session only.')}
          </span>
        </div>

        <div className="toggle-row">
          <div>
            <span className="label" style={{ marginBottom: 0 }} id={`${uid}-remember-label`}>{t('Remember on this device')}</span>
            <span className="hint" style={{ marginTop: 0 }}>
              {t('Keeps the instance API key and profile passwords in this browser after it closes. Leave it off on a shared computer. Turning it off forgets them.')}
            </span>
          </div>
          <button
            type="button"
            role="switch"
            aria-checked={remember}
            aria-labelledby={`${uid}-remember-label`}
            className={`toggle${remember ? ' toggle--on' : ''}`}
            onClick={() => onRememberChange(!remember)}
          >
            <span className="toggle-thumb" />
          </button>
        </div>

        <p className="hint" style={{ marginTop: 0 }}>
          {t('XRDB can also run on your own machine, with your own API keys and no shared rate limits.')}{' '}
          <a href="https://github.com/IbbyLabs/XRDB" target="_blank" rel="noreferrer">
            {t('Run your own instance')}
          </a>.
        </p>

        {!configKey && (
          <p className="hint" style={{ marginTop: 0 }}>
            {t('Save a profile first in the')} <strong>{t('Profile')}</strong>
            {t(' tab. The one-click install and the artwork URL patterns both need a saved config key — without one the links carry no styling and AIOMetadata falls back to default art.')}
          </p>
        )}

        {configKey && (<>
        <div className="field">
          <span className="label">{t('AIOMetadata — one-click setup')}</span>
          <span className="hint" style={{ marginTop: 0 }}>
            {t('Writes the XRDB artwork patterns into your AIOMetadata profile. Your AIOM credentials go directly to your chosen instance.')}
          </span>
        </div>

        <div className="field">
          <label className="label" htmlFor={`${uid}-base`}>{t('Instance')}</label>
          <select
            id={`${uid}-base`}
            className="select"
            value={selectedInstance}
            onChange={e => setSelectedInstance(e.target.value)}
          >
            {PUBLIC_INSTANCES.map(i => (
              <option key={i.url} value={i.url}>{i.label}</option>
            ))}
            <option value="__custom__">{t('Custom URL…')}</option>
          </select>
          {isCustom && (
            <input
              type="url"
              className="input"
              style={{ marginTop: 'var(--sp-2)' }}
              value={customUrl}
              onChange={e => setCustomUrl(e.target.value)}
              placeholder="https://your-aiom-instance.example.com"
              spellCheck={false}
              required
              aria-label={t('Custom instance URL')}
            />
          )}
        </div>

        <div className="field">
          <label className="label" htmlFor={`${uid}-uuid`}>{t('AIOM profile UUID')}</label>
          <input
            id={`${uid}-uuid`}
            className="input"
            value={userUUID}
            onChange={e => setUserUUID(e.target.value)}
            placeholder={t('e.g. 1f0a4b…')}
            spellCheck={false}
            autoComplete="off"
          />
        </div>

        <div className="field">
          <label className="label" htmlFor={`${uid}-pw`}>{t('AIOM profile password')}</label>
          <input
            id={`${uid}-pw`}
            className="input"
            type="password"
            value={password}
            onChange={e => setPassword(e.target.value)}
            autoComplete="off"
          />
        </div>

        {!isPublic && (
          <div className="field">
            <label className="label" htmlFor={`${uid}-apw`}>{t('Addon password')}</label>
            <input
              id={`${uid}-apw`}
              className="input"
              type="password"
              value={addonPassword}
              onChange={e => setAddonPassword(e.target.value)}
              autoComplete="off"
            />
            <span className="hint">{t('Only needed when your instance sets ADDON_PASSWORD')}</span>
          </div>
        )}

        <button
          className="btn btn-primary"
          onClick={handleInstall}
          disabled={installing || !configKey || !userUUID.trim() || !password || !customUrlIsValid}
        >
          <Rocket size={14} aria-hidden />
          {installing ? t('Installing…') : t('Install to AIOMetadata')}
        </button>

        {installUrl && (
          <div className="field">
            <span className="label">{t('Stremio install link')}</span>
            <div className="urlbar">
              <code className="urlbar-code" title={installUrl}>{installUrl}</code>
              <CopyButton text={installUrl} label={t('Copy install link')} />
              <a className="btn btn-ghost btn-sm" href={installUrl} target="_blank" rel="noreferrer" aria-label={t('Open install link')}>
                <ExternalLink size={13} aria-hidden />
              </a>
            </div>
          </div>
        )}

        <div className="field" style={{ borderTop: '1px solid var(--border)', paddingTop: 'var(--sp-4)' }}>
          <span className="label">{t('Stremio — install this profile directly')}</span>
          <span className="hint" style={{ marginTop: 0 }}>
            {t('XRDB serves its own addon, so Stremio can use this profile without AIOMetadata. It supplies metadata for a title you open and no catalogue rows of its own, so rows and your library keep the posters their own source supplied. AIOMetadata above serves the rows itself, which is what puts badges on them, along with logos, episode thumbnails and full metadata.')}
          </span>
        </div>

        <div className="field">
          <span className="label">{t('Addon manifest URL')}</span>
          <div className="urlbar">
            <code className="urlbar-code" title={stremio.manifest}>
              {stremio.manifest}
            </code>
            <CopyButton text={stremio.manifest} label={t('Copy addon manifest URL')} />
            <a
              className="btn btn-ghost btn-sm"
              href={stremio.deepLink}
              aria-label={t('Open in Stremio')}
              title={t('Open in Stremio')}
            >
              <ExternalLink size={13} aria-hidden />
            </a>
          </div>
          <span className="hint">
            {t('Editing this profile updates the art in place — no need to reinstall.')}
          </span>
        </div>
        {canonicalHost && (
        <span className="hint" style={{ marginTop: 0 }}>
          {t('Already on {name}? Save your profile on the public instance and use the manifest it gives you.', { name: PUBLIC_INSTANCE_NAME })}
        </span>
        )}

        <div className="field" style={{ borderTop: '1px solid var(--border)', paddingTop: 'var(--sp-4)' }}>
          <span className="label">{t('Manual setup')}</span>
          <span className="hint" style={{ marginTop: 0 }}>
            {t("Prefer doing it yourself? Paste these into AIOMetadata's custom artwork fields (set poster provider to “custom”).")}
          </span>
        </div>

        {([
          [msg('Poster URL pattern'), patterns.poster],
          [msg('Background URL pattern'), patterns.backdrop],
          [msg('Landscape URL pattern'), patterns.landscape],
          [msg('Logo URL pattern'), patterns.logo],
          [msg('Episode thumbnail URL pattern'), patterns.thumbnail],
        ] as const).map(([label, value]) => (
          <div className="field" key={label}>
            <span className="label">{t(label)}</span>
            <div className="urlbar">
              <code className="urlbar-code" title={maskRenderKey(value)}>{maskRenderKey(value)}</code>
              <CopyButton text={value} label={t('Copy {label}', { label: t(label).toLowerCase() })} />
            </div>
          </div>
        ))}
        </>)}
      </div>
    </div>
  );
}
