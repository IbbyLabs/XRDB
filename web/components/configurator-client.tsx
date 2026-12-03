'use client';

import { useState, useCallback, useRef, useId, useEffect } from 'react';
import { Settings2, Star, SlidersHorizontal, Film, Rocket, Link2, Maximize2, Undo2, Redo2, Check, X, Save } from 'lucide-react';
import { MEDIA_TYPES } from './configurator-types';
import { useConfiguratorState, EPISODE_ID_RE } from './configurator-state';
import { Notice, DisplayPanel } from './configurator-display';
import { TraktLink } from './trakt-link';
import { TemplateStrip, RatingsPanel } from './configurator-panels';
import { ProfilePanel } from './profile-panel';
import { InstallPanel } from './install-panel';
import { MediaSearch } from './media-search';
import { tablistKeyNav } from './tablist';
import { NuvioFrame } from './nuvio-frame';
import { BRAND_DISCORD_URL } from '@/lib/brand';
import { useInstanceFeatures } from '@/lib/instance-features';
import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';

// Two kinds of destination share one tab row: the first two style the surface
// being previewed, the last two act on the whole saved config.
const SURFACE_TABS = [
  { id: 'display', label: msg('Display'), icon: <Settings2 size={13} aria-hidden /> },
  { id: 'ratings', label: msg('Ratings'), icon: <Star      size={13} aria-hidden /> },
] as const;

const CONFIG_TABS = [
  { id: 'profile', label: msg('Profile'), icon: <Film   size={13} aria-hidden /> },
  { id: 'install', label: msg('Install'), icon: <Rocket size={13} aria-hidden /> },
] as const;

type TabId = (typeof SURFACE_TABS)[number]['id'] | (typeof CONFIG_TABS)[number]['id'];

export function ConfiguratorClient() {
  const t = useT();
  const uid = useId();
  const features = useInstanceFeatures();
  const {
    mediaType, setMediaType, mediaId, mediaTitle, previewEpisode, setPreviewEpisode, configs, config,
    renderKey, remember, fine, setFine, loadedProfile, setLoadedProfile, appliedTemplate, notice, setNotice,
    flash, previewSrc, previewKey, imgLoading, imgError, previewNeedsKey, previewPending, shareState, shareLook,
    canUndo, canRedo, undo, redo, updateConfig, moveRating, toggleRating, toggleBadge, applyTemplate,
    handleLoadPreview, handleLoadConfigs, copyToAllSurfaces, handleMediaSelect, applyRenderKey, applyRemember,
    mediaTypeLabel, otherSurfaceLabels, configKey, onPreviewLoad, onPreviewError, resetSurface,
  } = useConfiguratorState();

  const [activeTab, setActiveTab] = useState<TabId>('display');

  const stageRef = useRef<HTMLDivElement>(null);
  const mediaTabsRef = useRef<HTMLDivElement>(null);
  const [stageScrolledPast, setStageScrolledPast] = useState(false);
  const [footerInView, setFooterInView] = useState(false);
  useEffect(() => {
    const el = stageRef.current;
    if (!el || typeof IntersectionObserver === 'undefined') return;
    const io = new IntersectionObserver(([e]) => {
      setStageScrolledPast(!e.isIntersecting && e.boundingClientRect.top < 0);
    });
    io.observe(el);
    const footer = document.querySelector('.site-footer');
    const fo = new IntersectionObserver(([e]) => setFooterInView(e.isIntersecting));
    if (footer) fo.observe(footer);
    return () => { io.disconnect(); fo.disconnect(); };
  }, []);
  const backToPreview = useCallback(() => {
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    mediaTabsRef.current?.scrollIntoView({ block: 'start', behavior: reduce ? 'auto' : 'smooth' });
    mediaTabsRef.current?.querySelector<HTMLElement>('[aria-selected="true"]')?.focus({ preventScroll: true });
  }, []);

  const aspect = MEDIA_TYPES.find(m => m.id === mediaType)?.aspect ?? '2/3';

  const renderTab = (tab: { id: TabId; label: string; icon: React.ReactNode }) => (
    <button
      key={tab.id}
      id={`${uid}-tab-${tab.id}`}
      role="tab"
      aria-selected={activeTab === tab.id}
      tabIndex={activeTab === tab.id ? 0 : -1}
      aria-controls={`${uid}-panel-${tab.id}`}
      className="tab"
      onClick={() => setActiveTab(tab.id)}
    >
      {tab.icon}
      {t(tab.label)}
    </button>
  );

  return (
    <div className="page-inner">
      <div className="page-head">
        <h1 className="page-title">{t('Configurator')}</h1>
        <p className="page-sub">{t('Pick a template, watch the preview update live, copy the URL.')}</p>
      </div>

      <details className="cfg-help">
        <summary>{t('New to XRDB? How this works')}</summary>
        <ol className="cfg-help-steps">
          <li>{t('Find a title — search by name, or paste an IMDb / TMDB ID.')}</li>
          <li>{t('Adjust the controls; the preview updates live. Undo any change with Ctrl/Cmd+Z.')}</li>
          <li>{t('Each surface (poster, backdrop, thumbnail, logo) is styled on its own — use')} <strong>{t('Copy to all surfaces')}</strong> {t('to match them.')}</li>
          <li>{t('Save a profile to get a config key, then open')} <strong>{t('Install')}</strong> {t('to use it in your media setup.')}</li>
        </ol>
        <p className="hint" style={{ marginTop: 0 }}>
          {t('Full guide in')} <a href="/help">{t('Help')}</a>{t('. Stuck?')}{' '}
          <a href={BRAND_DISCORD_URL} target="_blank" rel="noreferrer">{t('Ask in the Discord')}</a>.
        </p>
      </details>

      {notice && (
        <div style={{ marginBottom: 'var(--sp-4)' }}>
          <Notice
            {...notice}
            onDismiss={() => setNotice(null)}
            actionLabel={canUndo && notice.type === 'info' ? t('Undo') : undefined}
            onAction={canUndo && notice.type === 'info' ? undo : undefined}
          />
        </div>
      )}

      <TemplateStrip appliedId={appliedTemplate} onApply={applyTemplate} />

      <div className="cfg-layout">

        {/* ── Preview column ───────────────────────────────────────── */}
        <div className="cfg-col cfg-col-preview">
          <div ref={mediaTabsRef} role="tablist" aria-label={t('Media type')} className="seg" onKeyDown={tablistKeyNav}>
            {MEDIA_TYPES.map(m => (
              <button
                key={m.id}
                role="tab"
                aria-selected={mediaType === m.id}
                tabIndex={mediaType === m.id ? 0 : -1}
                className="seg-item"
                onClick={() => setMediaType(m.id)}
              >
                {t(m.label)}
              </button>
            ))}
          </div>

          <div
            ref={stageRef}
            className={`preview-stage${previewPending ? ' is-updating' : ''}`}
            style={{
              aspectRatio: aspect,
              height: mediaType === 'poster' ? '560px' : mediaType === 'logo' ? '170px' : '330px',
              maxWidth: '100%',
              alignSelf: 'center',
            }}
          >
            {previewPending && !imgError && (
              <span className="preview-status" aria-hidden="true">{t('Updating…')}</span>
            )}
            {imgError ? (
              previewNeedsKey ? (
                <div className="preview-empty" role="status">
                  <span>{t('This instance needs its API key')}</span>
                  <span className="hint">{t('Enter the key under Install and the preview will load')}</span>
                  <button className="btn btn-primary btn-sm" onClick={() => setActiveTab('install')}>
                    {t('Open Install')}
                  </button>
                </div>
              ) : (
                <div className="preview-empty" role="status">
                  <span>{t('Preview unavailable')}</span>
                  <span className="hint">{t('Check the backend is running')}</span>
                </div>
              )
            ) : (
              <>
                {imgLoading && <div className="skeleton" style={{ position: 'absolute', inset: 0 }} aria-busy="true" aria-label={t('Loading preview')} />}
                {previewSrc && (
                /* eslint-disable-next-line @next/next/no-img-element */
                <img
                  key={previewKey}
                  src={previewSrc}
                  alt={t('{type} preview', { type: mediaTypeLabel.toLowerCase() })}
                  className="preview-img"
                  decoding="async"
                  style={{ opacity: imgLoading ? 0 : 1, transition: 'opacity var(--dur-3) var(--ease-out)' }}
                  onLoad={onPreviewLoad}
                  onError={onPreviewError}
                />
                )}
              </>
            )}
          </div>

          {/* Shown only in the stacked layout, between the preview and the footer. */}
          {previewSrc && !imgError && stageScrolledPast && !footerInView && (
            <button
              type="button"
              className="preview-pin"
              onClick={backToPreview}
              aria-label={t('Back to preview')}
              style={{ aspectRatio: aspect, height: mediaType === 'poster' ? '6rem' : '3.5rem' }}
            >
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img src={previewSrc} alt="" decoding="async" />
            </button>
          )}

          {previewSrc && (
            <div className="preview-actions">
              <a
                className="btn btn-ghost btn-sm"
                href={previewSrc}
                target="_blank"
                rel="noreferrer"
              >
                <Maximize2 size={13} aria-hidden />
                {t('Full size')}
              </a>
              <button
                className={`btn btn-ghost btn-sm${shareState === 'failed' ? ' btn-danger' : ''}`}
                onClick={() => void shareLook()}
              >
                {shareState === 'copied' ? <Check size={13} aria-hidden />
                  : shareState === 'failed' ? <X size={13} aria-hidden />
                  : <Link2 size={13} aria-hidden />}
                {shareState === 'copied' ? t('Link copied')
                  : shareState === 'failed' ? t('Copy failed')
                  : t('Share this look')}
              </button>
              {!loadedProfile && (
                // Save lived only inside the Profile tab, so someone who set up
                // their whole look without opening it had nothing to keep. This
                // sits with the preview, which is where the work happens.
                <button
                  className="btn btn-ghost btn-sm"
                  onClick={() => {
                    setActiveTab('profile');
                    // Switching the tab alone leaves the reader wherever the
                    // page was scrolled, which on a long panel is the middle of
                    // a form they did not ask for.
                    requestAnimationFrame(() => {
                      document.getElementById(`${uid}-panel-profile`)
                        ?.scrollIntoView({ block: 'start', behavior: 'smooth' });
                      // Focus follows, or a keyboard caller is left on the
                      // button they pressed with the panel changed behind them.
                      document.querySelector<HTMLInputElement>('[data-register-username]')?.focus();
                    });
                  }}
                  title={t('Save these settings to a profile')}
                >
                  <Save size={13} aria-hidden />
                  {t('Save')}
                </button>
              )}
              <button
                className="btn btn-ghost btn-sm"
                onClick={undo}
                disabled={!canUndo}
                title={t('Undo the last change (Ctrl/Cmd+Z)')}
              >
                <Undo2 size={13} aria-hidden />
                {t('Undo')}
              </button>
              <button
                className="btn btn-ghost btn-sm"
                onClick={redo}
                disabled={!canRedo}
                title={t('Redo (Ctrl/Cmd+Shift+Z)')}
              >
                <Redo2 size={13} aria-hidden />
                {t('Redo')}
              </button>
            </div>
          )}

          {previewSrc && !imgError && <NuvioFrame mediaType={mediaType} src={previewSrc} />}

          <MediaSearch
            mediaId={mediaId}
            mediaTitle={mediaTitle}
            onSelect={handleMediaSelect}
            onError={message => flash('error', message)}
          />

          {mediaType === 'thumbnail' && !EPISODE_ID_RE.test(mediaId) && (
            <div className="field" style={{ marginTop: 'var(--sp-3)' }}>
              <span className="label" id={`${uid}-ep-label`}>{t('Preview episode')}</span>
              <div style={{ display: 'flex', gap: 'var(--sp-2)', alignItems: 'center' }}
                role="group" aria-labelledby={`${uid}-ep-label`}>
                <label className="hint" htmlFor={`${uid}-ep-season`}>{t('Season')}</label>
                <input
                  id={`${uid}-ep-season`}
                  className="input" type="number" inputMode="numeric"
                  min={0} max={99} value={previewEpisode.season}
                  onChange={e => setPreviewEpisode(p => ({ ...p, season: Math.max(0, Number(e.target.value) || 0) }))}
                  style={{ maxWidth: '5rem' }}
                />
                <label className="hint" htmlFor={`${uid}-ep-episode`}>{t('Episode')}</label>
                <input
                  id={`${uid}-ep-episode`}
                  className="input" type="number" inputMode="numeric"
                  min={1} max={999} value={previewEpisode.episode}
                  onChange={e => setPreviewEpisode(p => ({ ...p, episode: Math.max(1, Number(e.target.value) || 1) }))}
                  style={{ maxWidth: '5rem' }}
                />
              </div>
              <span className="hint" style={{ marginTop: 'var(--sp-2)' }}>
                {t('Thumbnails are episode artwork. A movie falls back to its own artwork.')}
              </span>
            </div>
          )}
        </div>

        {/* ── Controls column ──────────────────────────────────────── */}
        <div className="cfg-col">
          <div className="tabs" role="tablist" aria-label={t('Settings panel')} onKeyDown={tablistKeyNav}>
            {SURFACE_TABS.map(renderTab)}

            {/* Profile and Install act on the whole config rather than the
                surface being styled, so they hold their own row instead of
                wrapping into one by chance. */}
            <span className="tabs-break" aria-hidden="true" />
            <span className="tabs-group" aria-hidden="true">{t('This config')}</span>
            {CONFIG_TABS.map(renderTab)}
          </div>

          {(activeTab === 'display' || activeTab === 'ratings') && (
            <>
              <div className="surface-scope">
                <span className="surface-scope-text">
                  {t('These settings apply to')} <strong>{mediaTypeLabel}</strong> {t('only.')}
                  {' '}{otherSurfaceLabels} {t('keep their own, including which badges show.')}
                </span>
                <button className="btn btn-ghost btn-sm" onClick={copyToAllSurfaces}>
                  {t('Copy to all surfaces')}
                </button>
              </div>

              <div className="fine-bar">
                <div>
                  <label className="fine-bar-label" htmlFor={`${uid}-fine`}>
                    <SlidersHorizontal size={14} aria-hidden />
                    {t('Fine tuning')}
                  </label>
                  <span className="fine-bar-hint" id={`${uid}-fine-hint`}>
                    {t('Scale, offset and colour, shown with the badge itself. Blank fields use the default.')}
                  </span>
                </div>
                <button
                  id={`${uid}-fine`}
                  type="button"
                  role="switch"
                  aria-checked={fine}
                  aria-describedby={`${uid}-fine-hint`}
                  className={`toggle${fine ? ' toggle--on' : ''}`}
                  onClick={() => setFine(v => !v)}
                >
                  <span className="toggle-thumb" />
                </button>
              </div>
            </>
          )}

          {activeTab === 'display' && (
            <div id={`${uid}-panel-display`} role="tabpanel" aria-labelledby={`${uid}-tab-display`} className="tabpanel-enter">
              <h2 className="sr-only">{t('Display settings')}</h2>
              <DisplayPanel uid={uid} mediaType={mediaType} config={config} onUpdate={updateConfig} onToggleBadge={toggleBadge} fine={fine} features={features} traktLink={<TraktLink profileId={loadedProfile?.id} hasPassword={loadedProfile?.hasPassword} password={loadedProfile?.password} />} onReset={resetSurface} />
            </div>
          )}

          {activeTab === 'ratings' && (
            <div id={`${uid}-panel-ratings`} role="tabpanel" aria-labelledby={`${uid}-tab-ratings`} className="tabpanel-enter">
              <h2 className="sr-only">{t('Rating sources')}</h2>
              <RatingsPanel uid={uid} config={config} onUpdate={updateConfig} onToggleRating={toggleRating} onMoveRating={moveRating} fine={fine} mediaType={mediaType} />
            </div>
          )}

          {activeTab === 'profile' && (
            <div id={`${uid}-panel-profile`} role="tabpanel" aria-labelledby={`${uid}-tab-profile`} className="tabpanel-enter">
              <h2 className="sr-only">{t('Profile')}</h2>
              <ProfilePanel
                configs={configs}
                mediaType={mediaType}
                mediaId={mediaId}
                mediaTitle={mediaTitle}
                loaded={loadedProfile}
                setLoaded={setLoadedProfile}
                onLoadConfigs={handleLoadConfigs}
                onLoadPreview={handleLoadPreview}
                flash={flash}
              />
            </div>
          )}

          {activeTab === 'install' && (
            <div id={`${uid}-panel-install`} role="tabpanel" aria-labelledby={`${uid}-tab-install`} className="tabpanel-enter">
              <h2 className="sr-only">{t('Install')}</h2>
              <InstallPanel
                configKey={configKey}
                renderKey={renderKey}
                versionToken={loadedProfile?.versionToken}
                onRenderKeyChange={applyRenderKey}
                remember={remember}
                onRememberChange={applyRemember}
                onNotice={flash}
              />
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
