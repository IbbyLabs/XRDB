'use client';

import { useEffect, useId, useRef, useState } from 'react';
import { useT } from '@/lib/i18n';
import { installToAIOM } from '@/lib/api';
import { copyText } from '@/lib/clipboard';
import { BRAND_GITHUB_URL, PUBLIC_INSTANCE_NAME, PUBLIC_INSTANCE_URL } from '@/lib/brand';
import {
  PUBLIC_INSTANCES, aiomPatterns, isValidUrl, maskRenderKey, normaliseOrigin, stremioInstall,
} from '../install-panel';
import { useIsCanonicalHost } from '../public-instance-card';
import type { ConfiguratorState } from '../configurator-state';
import { Card, OnOff, SetRow, F } from './controls';
import { Icon } from './icons';
import { SetByApps } from './set-by-apps';

const PUBLIC_URLS = new Set(PUBLIC_INSTANCES.map(i => normaliseOrigin(i.url)));
const CUSTOM = '__custom__';

/** A value to copy, with the button saying what happened where it was pressed. */
export function CopyRow({ text, shown, label, field, disabled }: {
  text: string; shown?: string; label: string; field?: string; disabled?: boolean;
}) {
  const t = useT();
  const [state, setState] = useState<'idle' | 'copied' | 'failed'>('idle');
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
  useEffect(() => () => { if (timer.current) clearTimeout(timer.current); }, []);
  const copy = async () => {
    const ok = await copyText(text);
    setState(ok ? 'copied' : 'failed');
    if (timer.current) clearTimeout(timer.current);
    timer.current = setTimeout(() => setState('idle'), 2000);
  };
  return (
    <div className={`code-row${disabled ? ' is-off' : ''}`} data-field={field}>
      <code>{shown ?? text}</code>
      <button type="button" className={`btn btn-tint${state === 'copied' ? ' is-copied' : ''}`}
        onClick={() => void copy()} disabled={disabled} aria-label={t('Copy {label}', { label })}>
        <span aria-live="polite">{state === 'copied' ? t('Copied') : state === 'failed' ? t('Copy Failed') : t('Copy')}</span>
      </button>
    </div>
  );
}

export function InstallSection({ s, goTo }: { s: ConfiguratorState; goTo: (id: 'profile') => void }) {
  const t = useT();
  const uid = useId();
  const canonicalHost = useIsCanonicalHost();
  const { configKey, renderKey, remember, loadedProfile, configs, flash } = s;
  const [instance, setInstance] = useState(PUBLIC_INSTANCES[0].url);
  const [customUrl, setCustomUrl] = useState('');
  const [uuid, setUuid] = useState('');
  const [password, setPassword] = useState('');
  const [addonPassword, setAddonPassword] = useState('');
  const [installing, setInstalling] = useState(false);
  const [installUrl, setInstallUrl] = useState('');
  const [installedTo, setInstalledTo] = useState('');

  // The share link reads the page origin, which only exists once mounted.
  const shareUrl = s.hydrated ? s.shareLink() : '';

  const isCustom = instance === CUSTOM;
  const baseUrl = isCustom ? customUrl.trim() : instance;
  const isPublic = PUBLIC_URLS.has(normaliseOrigin(baseUrl));
  const customOk = !isCustom || isValidUrl(customUrl.trim());
  const saved = Boolean(configKey);
  const patterns = aiomPatterns(configKey, renderKey, loadedProfile?.versionToken);
  const stremio = stremioInstall(configKey);
  const instanceName = isCustom ? baseUrl : (PUBLIC_INSTANCES.find(i => i.url === instance)?.label ?? baseUrl);

  const install = async () => {
    setInstalling(true);
    setInstallUrl('');
    try {
      const result = await installToAIOM({
        baseUrl,
        userUUID: uuid.trim(),
        password,
        addonPassword: !isPublic && addonPassword ? addonPassword : undefined,
        posterUrlPattern: patterns.poster,
        backgroundUrlPattern: patterns.backdrop,
        landscapeUrlPattern: patterns.landscape,
        logoUrlPattern: patterns.logo,
        episodeThumbnailUrlPattern: patterns.thumbnail,
      });
      setInstallUrl(result.installUrl);
      setInstalledTo(instanceName);
      flash('success', result.message);
    } catch (e) {
      console.error('Install to AIOMetadata failed', e);
      flash('error', (e as Error).message);
    } finally {
      setInstalling(false);
    }
  };

  const needsProfile = !saved && (
    <div className="set stack" data-field="info:needsProfile">
      <div className="notice info">
        <span className="ico"><Icon name="i-info" /></span>
        <div>
          <h3>{t('Save a Profile First')}</h3>
          <p>{t('The install and the artwork links need a saved config key. Without one they carry no styling, and AIOMetadata falls back to its default art.')}</p>
          <div className="acts"><button type="button" onClick={() => goTo('profile')}><Icon name="i-user" />{t('Open Profile')}</button></div>
        </div>
      </div>
    </div>
  );

  return (
    <>
      <section className="panel" aria-labelledby={`${uid}-yours`}>
        <div className="card-head">
          <div>
            <h2 id={`${uid}-yours`}>{t('Your Config')}</h2>
            <p>{saved
              ? t('Saved as {name}. Editing it updates every link below in place.', { name: loadedProfile?.alias || loadedProfile?.name || configKey })
              : t('Not saved yet. The share link below works without a profile.')}</p>
          </div>
          <button type="button" className="btn btn-tint" onClick={() => goTo('profile')}>{t('Profile')}</button>
        </div>
        <SetRow label={t('Config Key')} layout="stack"
          hint={saved
            ? (configs.poster.watchedProgress
              ? t('Watched progress is on, so these links use the profile ID rather than the alias.')
              : loadedProfile?.alias ? t('ID {id} also works.', { id: loadedProfile.id }) : undefined)
            : t('Appears here once this config is saved to a profile.')}>
          <CopyRow field="action:copyConfigKey" text={configKey} shown={configKey || t('Not saved yet')}
            label={t('Config Key')} disabled={!saved} />
        </SetRow>
        <SetRow label={t('Share This Look')} layout="stack" hint={t('A link that opens this exact look, all four surfaces, for anyone.')}>
          <CopyRow field="action:shareLook" text={shareUrl} label={t('Share Link')} disabled={!shareUrl}
            shown={shareUrl.length > 96 ? `${shareUrl.slice(0, 96)}…` : shareUrl} />
        </SetRow>
      </section>

      <Card title={t('Instance')} desc={t('Only some self-hosted instances need a key')}>
        {canonicalHost && (
          <SetRow label={t('Not Saved a Profile Yet?')} layout="stack"
            hint={t('The public instance hosted by {name} has far more capacity than this server. Configure and save there instead; a profile saved here stays here.', { name: PUBLIC_INSTANCE_NAME })}>
            <a className="btn btn-tint start" href={PUBLIC_INSTANCE_URL} target="_blank" rel="noreferrer" data-field="info:publicInstance">
              {t('Open {name}', { name: PUBLIC_INSTANCE_NAME })}
            </a>
          </SetRow>
        )}
        <SetRow label={t('Instance API Key')} layout="stack"
          hint={remember ? t('Needed only when the server sets XRDB_API_KEY. Remembered on this device.') : t('Needed only when the server sets XRDB_API_KEY. Kept in this browser session only.')}>
          <input className="input" type="password" data-field="renderKey" value={renderKey}
            onChange={e => s.applyRenderKey(e.target.value)} placeholder={t('Only if this instance sets XRDB_API_KEY')}
            aria-label={t('Instance API Key')} spellCheck={false} autoComplete="off" />
        </SetRow>
        <SetRow label={t('Remember on This Device')} layout="inline"
          hint={t('Keeps the key and profile passwords after the browser closes. Leave it off on a shared computer.')}>
          <OnOff field="remember" label={t('Remember on This Device')} value={remember} onChange={s.applyRemember} />
        </SetRow>
        <SetRow label={t('Run Your Own Instance')} layout="inline" hint={t('Your own API keys and no shared rate limits.')}>
          <a className="btn btn-plain" href={BRAND_GITHUB_URL} target="_blank" rel="noreferrer" data-field="link:runYourOwn">
            <Icon name="i-gh" />GitHub
          </a>
        </SetRow>
      </Card>

      <Card title={t('AIOMetadata')} desc={t('One-click setup. Writes the XRDB artwork patterns into your AIOMetadata profile.')}>
        {needsProfile}
        <div className="set stack">
          <div className="fgrid flush">
            <F label={t('Instance')}>
              <span className="select boxed" data-field="input:aiomInstance">
                <select aria-label={t('AIOMetadata Instance')} value={instance} onChange={e => setInstance(e.target.value)} disabled={!saved}>
                  {PUBLIC_INSTANCES.map(i => <option key={i.url} value={i.url}>{i.label}</option>)}
                  <option value={CUSTOM}>{t('Custom URL…')}</option>
                </select>
                <Icon name="i-chev" />
              </span>
              {isCustom && (
                <input className="input" type="url" value={customUrl} onChange={e => setCustomUrl(e.target.value)}
                  placeholder="https://your-aiom-instance.example.com" aria-label={t('Custom Instance URL')} spellCheck={false} />
              )}
            </F>
            <F label={t('AIOM Profile UUID')}>
              <input className="input" data-field="input:aiomUuid" value={uuid} onChange={e => setUuid(e.target.value)}
                placeholder={t('e.g. 1f0a4b…')} aria-label={t('AIOM Profile UUID')} spellCheck={false} autoComplete="off" disabled={!saved} />
            </F>
            <F label={t('AIOM Profile Password')}>
              <input className="input" type="password" data-field="input:aiomPassword" value={password}
                onChange={e => setPassword(e.target.value)} aria-label={t('AIOM Profile Password')} autoComplete="off" disabled={!saved} />
            </F>
            <F label={t('Addon Password')} hint={isPublic ? t('Public instances need none.') : t('Only when your instance sets ADDON_PASSWORD.')}>
              <input className="input" type="password" data-field="input:addonPassword" value={addonPassword}
                onChange={e => setAddonPassword(e.target.value)} aria-label={t('Addon Password')} autoComplete="off"
                placeholder={t('Custom instances only')} disabled={!saved || isPublic} />
            </F>
          </div>
          <p className="hint">{t('Your AIOMetadata credentials go straight to the instance you pick.')}</p>
        </div>
        <div className="set stack">
          <button type="button" className="btn btn-ink btn-lg" data-field="action:installToAiom" onClick={() => void install()}
            disabled={installing || !saved || !uuid.trim() || !password || !customOk}>
            <Icon name="i-install" />{installing ? t('Installing…') : t('Install to AIOMetadata')}
          </button>
        </div>
        {installUrl && (
          <div className="set stack">
            <div className="notice info reveal" role="status">
              <span className="ico"><Icon name="i-check" /></span>
              <div>
                <h3>{t('Installed to {name}', { name: installedTo })}</h3>
                <p>{t('Your AIOMetadata profile now draws XRDB artwork. Reinstall it in Stremio with this link.')}</p>
                <CopyRow text={installUrl} label={t('Stremio Install Link')} />
              </div>
            </div>
          </div>
        )}
      </Card>

      <Card title={t('Stremio')} desc={t('XRDB serves its own addon. It adds metadata for a title you open, and no catalog rows of its own.')}>
        {needsProfile}
        <SetRow label={t('Addon Manifest URL')} layout="stack" hint={t('Editing this profile updates the art in place. No need to reinstall.')}>
          <CopyRow field="action:copyManifest" text={stremio.manifest} label={t('Addon Manifest URL')} disabled={!saved} />
          <a className={`btn btn-tint start${saved ? '' : ' is-off'}`} href={saved ? stremio.deepLink : undefined}
            aria-disabled={!saved} data-field="action:openInStremio">
            <Icon name="i-stremio" />{t('Open in Stremio')}
          </a>
        </SetRow>
      </Card>

      <Card title={t('Manual Setup')} desc={t("Paste these into AIOMetadata's custom artwork fields, with the poster provider set to custom.")}>
        {([
          ['action:copyPosterPattern', t('Poster URL Pattern'), patterns.poster],
          ['action:copyBackgroundPattern', t('Background URL Pattern'), patterns.backdrop],
          ['action:copyLandscapePattern', t('Landscape URL Pattern'), patterns.landscape],
          ['action:copyLogoPattern', t('Logo URL Pattern'), patterns.logo],
          ['action:copyThumbnailPattern', t('Episode Thumbnail URL Pattern'), patterns.thumbnail],
        ] as const).map(([field, label, value]) => (
          <SetRow key={field} label={label} layout="stack">
            <CopyRow field={field} text={value} shown={maskRenderKey(value)} label={label} disabled={!saved} />
          </SetRow>
        ))}
      </Card>

      <SetByApps />
    </>
  );
}
