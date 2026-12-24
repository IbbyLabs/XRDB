'use client';

import { useId } from 'react';
import { Check, AlertCircle } from 'lucide-react';
import { useT } from '@/lib/i18n';
import type { TFunction } from '@/lib/i18n';
import type { ConfigState, UpdateConfigFn } from './configurator-types';
import {
  ARTWORK_OPTIONS, SIZE_OPTIONS, TEXT_PREF_OPTIONS, LANG_OPTIONS, ORIGINAL_LANGUAGE,
  AGE_POS_OPTIONS, SIX_POS_OPTIONS, GENRE_POS_OPTIONS, QUALITY_BADGE_OPTIONS, TREND_STYLE_OPTIONS, TRENDING_RANK_POS_OPTIONS, WATCHED_SOURCES,
  LOGO_STYLE_OPTIONS, SERVICE_LOGO_OPTIONS,
  OUTPUT_FORMAT_OPTIONS, TOP_RATED_STYLE_OPTIONS, QUALITY_MODE_OPTIONS, QUALITY_BEST_TIERS,
  suppressedQualityBadges,
} from './configurator-types';
import { QualityFine, GenreFine, OutlineFine, AggregateFine, AgeFine, ProvidersFine, TitleLogoFine, ReleaseStatusFine, TrendingFine, ScaleOffsetFields, AwardsBorderFields, hasAnyRatingSource, ColorField, NumField } from './configurator-fine';

// TMDB's names for the major services; matching folds variants such as "with Ads".
export const STREAMING_SERVICES = [
  'Netflix', 'Amazon Prime Video', 'Disney Plus', 'Max', 'Hulu', 'Apple TV Plus',
  'Paramount Plus', 'Peacock', 'Crunchyroll', 'Starz', 'MGM Plus', 'AMC Plus',
  'Shudder', 'MUBI', 'BritBox', 'Discovery Plus', 'Now TV', 'BBC iPlayer', 'ITVX',
  'Channel 4', 'Tubi TV', 'Pluto TV',
];

// An unset position falls back to the top right, matching the renderer.
/** "Portuguese (BR)" for `pt-BR`; a code with no listed language shows as written. */
function langWithRegion(code: string, t: TFunction): string {
  const [base, region] = code.split('-');
  const known = LANG_OPTIONS.find(o => o.id === base.toLowerCase());
  return known && region ? `${t(known.label)} (${region.toUpperCase()})` : code.toUpperCase();
}

function qualityPosLabel(t: TFunction, pos: string): string {
  const id = !pos || pos === 'inherit' ? 'tr' : pos;
  return t('in the {position}', { position: t(SIX_POS_OPTIONS.find(o => o.id === id)?.label ?? 'Top right').toLowerCase() });
}

// ── Notice ────────────────────────────────────────────────────────────────────

export function Notice({
  type, message, onDismiss, actionLabel, onAction,
}: {
  type: 'error' | 'success' | 'info';
  message: string;
  onDismiss?: () => void;
  actionLabel?: string;
  onAction?: () => void;
}) {
  const t = useT();
  return (
    <div
      className={`notice notice-${type}`}
      role={type === 'error' ? 'alert' : 'status'}
      aria-live={type === 'error' ? 'assertive' : 'polite'}
    >
      {type === 'error'
        ? <AlertCircle size={14} aria-hidden />
        : <Check size={14} aria-hidden />}
      <span style={{ flex: 1 }}>{message}</span>
      {actionLabel && onAction && (
        <button onClick={onAction} className="btn btn-ghost btn-sm">
          {actionLabel}
        </button>
      )}
      {onDismiss && (
        <button onClick={onDismiss} className="notice-dismiss" aria-label={t('Dismiss')}>
          <span aria-hidden>×</span>
        </button>
      )}
    </div>
  );
}

// ── Field ─────────────────────────────────────────────────────────────────────

export function Field({ label, hint, htmlFor, children }: {
  label: string; hint?: string; htmlFor?: string; children: React.ReactNode;
}) {
  return (
    <div className="field">
      <label className="label" htmlFor={htmlFor}>{label}</label>
      {children}
      {hint && <span className="hint">{hint}</span>}
    </div>
  );
}

// ── Toggle row ────────────────────────────────────────────────────────────────

function ToggleRow({ label, hint, checked, onChange, disabled, note }: {
  label: string; hint: string; checked: boolean; onChange: () => void;
  disabled?: boolean; note?: string;
}) {
  const id = useId();
  return (
    <div className="toggle-row">
      <div>
        <label className="label" htmlFor={id} style={{ marginBottom: 0 }}>{label}</label>
        <span className="hint" id={`${id}-hint`} style={{ marginTop: 0 }}>{hint}</span>
        {note && <span className="hint hint-warn" style={{ marginTop: 0 }}>{note}</span>}
      </div>
      <button
        id={id}
        type="button"
        role="switch"
        aria-checked={checked}
        aria-describedby={`${id}-hint`}
        disabled={disabled}
        className={`toggle${checked ? ' toggle--on' : ''}`}
        onClick={onChange}
      >
        <span className="toggle-thumb" />
      </button>
    </div>
  );
}

// ── Section ───────────────────────────────────────────────────────────────────

function Section({ title, children }: { title: React.ReactNode; children: React.ReactNode }) {
  const id = useId();
  return (
    <section className="cfg-section" aria-labelledby={id}>
      <h3 id={id} className="cfg-section-label">{title}</h3>
      <div className="cfg-fields">{children}</div>
    </section>
  );
}

// ── DisplayPanel ──────────────────────────────────────────────────────────────

interface DisplayPanelProps {
  uid: string;
  mediaType: string;
  config: ConfigState;
  onUpdate: UpdateConfigFn;
  onToggleBadge: (b: string) => void;
  onReset: () => void;
  /** Reveals the per-badge scale, offset and colour controls in place. */
  fine: boolean;
  /** From the instance's healthz; undefined when unread or unreadable. */
  features?: Record<string, boolean>;
  /** The Trakt link control, shown under the watched progress toggle. */
  traktLink?: React.ReactNode;
}

export function DisplayPanel({ uid, mediaType, config, onUpdate, onToggleBadge, onReset, fine, features, traktLink }: DisplayPanelProps) {
  const t = useT();
  const tOpt = (text?: string) => (text ? t(text) : undefined);
  const mediaTypeWord = t(mediaType.charAt(0).toUpperCase() + mediaType.slice(1)).toLowerCase();
  // Greyed only on an explicit false: an older instance omits the key and a
  // failed read leaves the control live. An inline config in a URL carries
  // topRated regardless of what this shows.
  const topRatedOff = features?.imdbTopRated === false;
  const suppressed = suppressedQualityBadges(config.badges);
  const supersededLabels = Object.keys(suppressed)
    .map(id => QUALITY_BADGE_OPTIONS.find(o => o.id === id)?.label)
    .filter((l): l is string => Boolean(l));
  return (
    <div className="panel">
      <div className="panel-body cfg-fields">

        <Section title={t('Artwork')}>
          <Field
            label={t('Artwork source')}
            htmlFor={`${uid}-artwork`}
            hint={tOpt(ARTWORK_OPTIONS.find(o => o.id === config.artworkSource)?.desc)}
          >
            <select
              id={`${uid}-artwork`}
              className="select"
              value={config.artworkSource}
              onChange={e => onUpdate('artworkSource', e.target.value)}
            >
              {ARTWORK_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
            </select>
          </Field>

          <fieldset style={{ border: '1px solid var(--border)', borderRadius: 'var(--radius)', padding: 'var(--sp-3)', margin: 0 }}>
            <legend style={{ padding: '0 var(--sp-1)' }}><h4 className="label group-heading">{t('Per type artwork source')}</h4></legend>
            <div className="cfg-fields">
              <Field label={t('Movies')} htmlFor={`${uid}-artwork-movie`} hint={t('Overrides the artwork source for films.')}>
                <select id={`${uid}-artwork-movie`} className="select" value={config.artworkSourceMovie}
                  onChange={e => onUpdate('artworkSourceMovie', e.target.value)}>
                  <option value="">{t('Same as default')}</option>
                  {ARTWORK_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
              <Field label={t('Series')} htmlFor={`${uid}-artwork-series`} hint={t('Overrides the artwork source for TV.')}>
                <select id={`${uid}-artwork-series`} className="select" value={config.artworkSourceSeries}
                  onChange={e => onUpdate('artworkSourceSeries', e.target.value)}>
                  <option value="">{t('Same as default')}</option>
                  {ARTWORK_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
              <Field label={t('Anime')} htmlFor={`${uid}-artwork-anime`} hint={t('Overrides the artwork source for anime.')}>
                <select id={`${uid}-artwork-anime`} className="select" value={config.artworkSourceAnime}
                  onChange={e => onUpdate('artworkSourceAnime', e.target.value)}>
                  <option value="">{t('Same as default')}</option>
                  {ARTWORK_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
            </div>
          </fieldset>

          {config.artworkSource === 'random' && (
            <fieldset style={{ border: '1px solid var(--border)', borderRadius: 'var(--radius)', padding: 'var(--sp-3)', margin: 0 }}>
              <legend style={{ padding: '0 var(--sp-1)' }}><h4 className="label group-heading">{t('Random filters')}</h4></legend>
              <div className="cfg-fields">
                <Field label={t('Text')} htmlFor={`${uid}-rp-text`}>
                  <select id={`${uid}-rp-text`} className="select" value={config.randomPosterText}
                    onChange={e => onUpdate('randomPosterText', e.target.value)} style={{ maxWidth: '10rem' }}>
                    <option value="any">{t('Any')}</option>
                    <option value="text">{t('With text')}</option>
                    <option value="textless">{t('Textless')}</option>
                  </select>
                </Field>
                <Field label={t('Language')} htmlFor={`${uid}-rp-lang`}>
                  <select id={`${uid}-rp-lang`} className="select" value={config.randomPosterLanguage}
                    onChange={e => onUpdate('randomPosterLanguage', e.target.value)} style={{ maxWidth: '10rem' }}>
                    <option value="any">{t('Any')}</option>
                    <option value="requested">{t('Requested only')}</option>
                  </select>
                </Field>
                <div style={{ display: 'flex', gap: 'var(--sp-2)', flexWrap: 'wrap' }}>
                  <Field label={t('Min votes')} htmlFor={`${uid}-rp-vc`}>
                    <input id={`${uid}-rp-vc`} className="input" type="number" inputMode="numeric" min={0}
                      value={config.randomPosterMinVoteCount || ''} placeholder="0" style={{ maxWidth: '7rem' }}
                      onChange={e => onUpdate('randomPosterMinVoteCount', e.target.value === '' ? 0 : Number(e.target.value))} />
                  </Field>
                  <Field label={t('Min score')} htmlFor={`${uid}-rp-va`}>
                    <input id={`${uid}-rp-va`} className="input" type="number" inputMode="decimal" min={0} max={10} step={0.5}
                      value={config.randomPosterMinVoteAverage || ''} placeholder="0" style={{ maxWidth: '7rem' }}
                      onChange={e => onUpdate('randomPosterMinVoteAverage', e.target.value === '' ? 0 : Number(e.target.value))} />
                  </Field>
                </div>
                <div style={{ display: 'flex', gap: 'var(--sp-2)', flexWrap: 'wrap' }}>
                  <Field label={t('Min width')} htmlFor={`${uid}-rp-w`}>
                    <input id={`${uid}-rp-w`} className="input" type="number" inputMode="numeric" min={0}
                      value={config.randomPosterMinWidth || ''} placeholder="0" style={{ maxWidth: '7rem' }}
                      onChange={e => onUpdate('randomPosterMinWidth', e.target.value === '' ? 0 : Number(e.target.value))} />
                  </Field>
                  <Field label={t('Min height')} htmlFor={`${uid}-rp-h`}>
                    <input id={`${uid}-rp-h`} className="input" type="number" inputMode="numeric" min={0}
                      value={config.randomPosterMinHeight || ''} placeholder="0" style={{ maxWidth: '7rem' }}
                      onChange={e => onUpdate('randomPosterMinHeight', e.target.value === '' ? 0 : Number(e.target.value))} />
                  </Field>
                </div>
                <Field label={t('Fallback')} htmlFor={`${uid}-rp-fb`} hint={t('When nothing passes the filters.')}>
                  <select id={`${uid}-rp-fb`} className="select" value={config.randomPosterFallback}
                    onChange={e => onUpdate('randomPosterFallback', e.target.value)} style={{ maxWidth: '10rem' }}>
                    <option value="best">{t('Best rated')}</option>
                    <option value="original">{t('Original pick')}</option>
                  </select>
                </Field>
              </div>
            </fieldset>
          )}

          {(mediaType === 'thumbnail' || mediaType === 'backdrop') && (
            <Field
              label={t('Episode artwork')}
              htmlFor={`${uid}-episode-art`}
              hint={t('What a TV episode uses: its own still, the series artwork, or the streaming thumbnail.')}
            >
              <select
                id={`${uid}-episode-art`}
                className="select"
                value={config.episodeArtworkMode}
                onChange={e => onUpdate('episodeArtworkMode', e.target.value)}
              >
                <option value="still">{t('Episode still')}</option>
                <option value="series">{t('Series artwork')}</option>
                <option value="streaming">{t('Streaming thumbnail')}</option>
              </select>
            </Field>
          )}

          <Field
            label={t('Language')}
            htmlFor={`${uid}-lang`}
            hint={config.language === ORIGINAL_LANGUAGE
              ? t('Artwork in whichever language each title was made in')
              : config.fallbackLanguage
                ? t('Preferred language for artwork, then the fallback below')
                : t('Preferred language for artwork, falling back to English')}
          >
            <select
              id={`${uid}-lang`}
              className="select"
              value={config.language}
              onChange={e => onUpdate('language', e.target.value)}
            >
              {/* The renderer accepts any code, so one set by hand has to appear
                  here too, or the select shows blank and overwrites it. */}
              {!LANG_OPTIONS.some(o => o.id === config.language) && config.language && (
                <option value={config.language}>{langWithRegion(config.language, t)}</option>
              )}
              {LANG_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
            </select>
          </Field>

          <Field
            label={t('Fallback language')}
            htmlFor={`${uid}-fallback-lang`}
            hint={t('Tried when a title has no artwork in the language above, before English.')}
          >
            <select
              id={`${uid}-fallback-lang`}
              className="select"
              value={config.fallbackLanguage}
              onChange={e => onUpdate('fallbackLanguage', e.target.value)}
            >
              <option value="">{t('None')}</option>
              {LANG_OPTIONS.filter(o => o.id !== ORIGINAL_LANGUAGE).map(o => (
                <option key={o.id} value={o.id}>{t(o.label)}</option>
              ))}
            </select>
          </Field>

          <ToggleRow
            label={t('Logos: this country only')}
            hint={t('Only use a logo in your language if it was made for your country (the provider country, or the region in the language). Otherwise the fallback language, then English, then a textless logo.')}
            checked={config.logoCountryOnly}
            onChange={() => onUpdate('logoCountryOnly', !config.logoCountryOnly)}
          />

          <Field
            label={t('Text on poster')}
            htmlFor={`${uid}-text`}
            hint={tOpt(TEXT_PREF_OPTIONS.find(o => o.id === config.textPreference)?.desc)}
          >
            <select
              id={`${uid}-text`}
              className="select"
              value={config.textPreference}
              onChange={e => onUpdate('textPreference', e.target.value)}
            >
              {TEXT_PREF_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
            </select>
          </Field>

          {mediaType === 'poster' && (
            <ToggleRow
              label={t('Use backdrop as poster')}
              hint={t('Center-crop the backdrop image instead of the standard poster')}
              checked={config.backdropAsPoster}
              onChange={() => onUpdate('backdropAsPoster', !config.backdropAsPoster)}
            />
          )}

          <ToggleRow
            label={t('Backdrop logo')}
            hint={t('Overlay the title logo on the backdrop')}
            checked={config.backdropLogo}
            onChange={() => onUpdate('backdropLogo', !config.backdropLogo)}
          />

          {/* The title logo is drawn on a backdrop-as-poster and on clean artwork,
              so its controls appear on exactly the surfaces that carry one. */}
          {fine && (
            (mediaType === 'poster' && (config.backdropAsPoster || config.textPreference === 'clean'))
            || (mediaType === 'backdrop' && config.textPreference === 'clean')
          ) && (
            <TitleLogoFine uid={uid} config={config} onUpdate={onUpdate} />
          )}

          {mediaType === 'logo' && (
            <Field
              label={t('Logo background')}
              htmlFor={`${uid}-logo-bg`}
              hint={t('A dark panel fills the transparent canvas so a light wordmark reads on a pale background.')}
            >
              <select
                id={`${uid}-logo-bg`}
                className="select"
                value={config.logoBackground}
                onChange={e => onUpdate('logoBackground', e.target.value)}
              >
                <option value="transparent">{t('Transparent')}</option>
                <option value="dark">{t('Dark panel')}</option>
              </select>
            </Field>
          )}
        </Section>

        <Section title={t('Output')}>
          <Field
            label={t('Resolution')}
            htmlFor={`${uid}-size`}
            hint={t("Small is the default, and the only tier under Stremio's 100 KB poster limit")}
          >
            <select
              id={`${uid}-size`}
              className="select"
              value={config.size}
              onChange={e => onUpdate('size', e.target.value)}
            >
              {SIZE_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
            </select>
          </Field>

          <Field label={t('Format')} htmlFor={`${uid}-output-format`} hint={t('Auto picks the best encoding for the artwork.')}>
            <select id={`${uid}-output-format`} className="select" value={config.outputFormat}
              onChange={e => onUpdate('outputFormat', e.target.value)} style={{ maxWidth: '10rem' }}>
              {OUTPUT_FORMAT_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
            </select>
          </Field>
          <Field label={t('JPEG quality')} htmlFor={`${uid}-output-quality`} hint={t('40–100. Blank keeps the default.')}>
            <input id={`${uid}-output-quality`} className="input" type="number" inputMode="numeric" min={40} max={100}
              value={config.outputQuality || ''} placeholder={t('default')} style={{ maxWidth: '7rem' }}
              onChange={e => onUpdate('outputQuality', e.target.value === '' ? 0 : Number(e.target.value))} />
          </Field>
        </Section>

        <Section title={t('Badges')}>
          {/* Governs every badge rather than the ones on this tab, so it is gated on
              fine tuning alone. Anything narrower — the badge-style block, say —
              disappears when ratings are off while still governing genre badges. */}
          {fine && (
            <ToggleRow
              label={t('Badge drop shadows')}
              hint={t('Applies to every badge, not just the ones on this tab. Off leaves them flat against the artwork.')}
              checked={config.badgeShadow}
              onChange={() => onUpdate('badgeShadow', !config.badgeShadow)}
            />
          )}

          <ToggleRow
            label={t('Age rating badge')}
            hint={t('Show content rating in corner')}
            checked={config.ageRating}
            onChange={() => onUpdate('ageRating', !config.ageRating)}
          />

          {config.ageRating && (
            <>
              <Field label={t('Age badge position')} htmlFor={`${uid}-agepos`}>
                <select
                  id={`${uid}-agepos`}
                  className="select"
                  value={config.ageRatingPos}
                  onChange={e => onUpdate('ageRatingPos', e.target.value)}
                >
                  {AGE_POS_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
              {fine && <AgeFine uid={uid} config={config} onUpdate={onUpdate} />}
            </>
          )}

          <ToggleRow
            label={t('Genre badge')}
            hint={t('Show primary genres on the artwork')}
            checked={config.genre}
            onChange={() => onUpdate('genre', !config.genre)}
          />

          {config.genre && (
            <>
              <Field label={t('Genre position')} htmlFor={`${uid}-genrepos`}>
                <select
                  id={`${uid}-genrepos`}
                  className="select"
                  value={config.genrePos}
                  onChange={e => onUpdate('genrePos', e.target.value)}
                >
                  {GENRE_POS_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
              {fine && <GenreFine uid={uid} config={config} onUpdate={onUpdate} />}
            </>
          )}

          <ToggleRow
            label={t('Release status badge')}
            hint={t('Mark films that are in cinemas or out on digital')}
            checked={config.releaseStatus}
            onChange={() => onUpdate('releaseStatus', !config.releaseStatus)}
          />

          {config.releaseStatus && (
            <Field label={t('Release badge position')} htmlFor={`${uid}-relpos`}>
              <select
                id={`${uid}-relpos`}
                className="select"
                value={config.releaseStatusPos}
                onChange={e => onUpdate('releaseStatusPos', e.target.value)}
              >
                {SIX_POS_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
              </select>
            </Field>
          )}

          {config.releaseStatus && fine && <ReleaseStatusFine uid={uid} config={config} onUpdate={onUpdate} />}

          <ToggleRow
            label={t('Top rated badge')}
            hint={t('Mark films in the top-rated ranking. Needs the IMDb dataset with XRDB_IMDB_TOP_RATED enabled on the server.')}
            checked={config.topRated}
            onChange={() => onUpdate('topRated', !config.topRated)}
            disabled={topRatedOff}
            note={topRatedOff ? t('Not enabled on this instance. Whoever runs it can switch it on with XRDB_IMDB_TOP_RATED and the IMDb dataset.') : undefined}
          />

          {config.topRated && !topRatedOff && (
            <Field label={t('Top rated badge position')} htmlFor={`${uid}-toppos`}>
              <select
                id={`${uid}-toppos`}
                className="select"
                value={config.topRatedPos}
                onChange={e => onUpdate('topRatedPos', e.target.value)}
              >
                {SIX_POS_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
              </select>
            </Field>
          )}

          {config.topRated && !topRatedOff && fine && (
            <>
              <Field label={t('Top rated badge style')} htmlFor={`${uid}-topstyle`}>
                <select
                  id={`${uid}-topstyle`}
                  className="select"
                  value={config.topRatedBadgeStyle}
                  onChange={e => onUpdate('topRatedBadgeStyle', e.target.value)}
                >
                  {TOP_RATED_STYLE_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
              {config.topRatedBadgeStyle !== 'plain' && (
                <Field label={config.topRatedBadgeStyle === 'tile' ? t('Top rated tile color') : t('Top rated border color')} htmlFor={`${uid}-toptile`}>
                  <input
                    id={`${uid}-toptile`}
                    type="color"
                    value={config.topRatedTileColor || '#3355ff'}
                    onChange={e => onUpdate('topRatedTileColor', e.target.value)}
                    className="color-swatch"
                  />
                </Field>
              )}
              <ScaleOffsetFields uid={uid} config={config} onUpdate={onUpdate}
                scaleKey="topRatedScale" offXKey="topRatedOffsetX" offYKey="topRatedOffsetY" />
            </>
          )}

          <ToggleRow
            label={t('Awards badge')}
            hint={t('Oscar/Emmy win or nomination')}
            checked={config.awards}
            onChange={() => onUpdate('awards', !config.awards)}
          />

          {config.awards && (
            <Field label={t('Awards badge position')} htmlFor={`${uid}-awardspos`}>
              <select
                id={`${uid}-awardspos`}
                className="select"
                value={config.awardsPos}
                onChange={e => onUpdate('awardsPos', e.target.value)}
              >
                {SIX_POS_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
              </select>
            </Field>
          )}

          {config.awards && fine && (
            <>
              <ScaleOffsetFields uid={uid} config={config} onUpdate={onUpdate}
                scaleKey="awardsScale" offXKey="awardsOffsetX" offYKey="awardsOffsetY" />
              <AwardsBorderFields uid={uid} config={config} onUpdate={onUpdate} />
            </>
          )}

          <ToggleRow
            label={t('Stinger badge')}
            hint={t('After/during-credits scene')}
            checked={config.stinger}
            onChange={() => onUpdate('stinger', !config.stinger)}
          />

          {config.stinger && (
            <Field label={t('Stinger badge position')} htmlFor={`${uid}-stingerpos`}>
              <select
                id={`${uid}-stingerpos`}
                className="select"
                value={config.stingerPos}
                onChange={e => onUpdate('stingerPos', e.target.value)}
              >
                {SIX_POS_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
              </select>
            </Field>
          )}

          {config.stinger && fine && (
            <ScaleOffsetFields uid={uid} config={config} onUpdate={onUpdate}
              scaleKey="stingerScale" offXKey="stingerOffsetX" offYKey="stingerOffsetY" />
          )}

          <ToggleRow
            label={t('Studio badge')}
            hint={t('The logo of the studio behind a movie, or the network behind a show')}
            checked={config.studio}
            onChange={() => onUpdate('studio', !config.studio)}
          />

          {config.studio && (
            <>
              <Field label={t('Studio badge position')} htmlFor={`${uid}-studiopos`}>
                <select id={`${uid}-studiopos`} className="select" value={config.studioPos}
                  onChange={e => onUpdate('studioPos', e.target.value)}>
                  {SIX_POS_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
              <Field label={t('Studio badge style')} htmlFor={`${uid}-studiostyle`}>
                <select id={`${uid}-studiostyle`} className="select" value={config.studioStyle}
                  onChange={e => onUpdate('studioStyle', e.target.value)}>
                  {LOGO_STYLE_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
              <ToggleRow
                label={t('Show two studios')}
                hint={t('Adds a second studio or network when there is one.')}
                checked={config.studioMax === 2}
                onChange={() => onUpdate('studioMax', config.studioMax === 2 ? 0 : 2)}
              />
            </>
          )}

          {config.studio && fine && (
            <ScaleOffsetFields uid={uid} config={config} onUpdate={onUpdate}
              scaleKey="studioScale" offXKey="studioOffsetX" offYKey="studioOffsetY" />
          )}

          <ToggleRow
            label={t('Trending badge')}
            hint={t('Show a trending badge in the top-left corner')}
            checked={config.trending}
            onChange={() => onUpdate('trending', !config.trending)}
          />
          <ToggleRow
            label={t('Trending rank')}
            hint={t("A tab at the top of the artwork with the title's place in today's trending list, like #9 Today. Films not yet out on digital are skipped. No tab when the title is not on the list.")}
            checked={config.trendingRank}
            onChange={() => onUpdate('trendingRank', !config.trendingRank)}
          />
          {config.trendingRank && !config.trending && fine && <TrendingFine uid={uid} config={config} onUpdate={onUpdate} rankOnly />}
          {config.trendingRank && (
            <Field label={t('Trending rank position')} htmlFor={`${uid}-trending-rank-pos`}>
              <select id={`${uid}-trending-rank-pos`} className="select" value={config.trendingRankPos}
                onChange={e => onUpdate('trendingRankPos', e.target.value)}>
                {TRENDING_RANK_POS_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
              </select>
            </Field>
          )}
          {config.trendingRank && (
            <Field label={t('Trending rank size (%)')} htmlFor={`${uid}-trending-rank-scale`}
              hint={t('50–200. At 100 the tab is half the artwork wide; the pill fits its text. Blank keeps the default.')}>
              <input id={`${uid}-trending-rank-scale`} className="input" type="number" inputMode="numeric"
                min={50} max={200} step={5} value={config.trendingRankScale || ''} placeholder={t('default')}
                style={{ maxWidth: '7rem' }}
                onChange={e => onUpdate('trendingRankScale', e.target.value === '' ? 0 : Number(e.target.value))} />
            </Field>
          )}

          {config.trending && (
            <>
              <Field label={t('Trending style')} htmlFor={`${uid}-trendstyle`}>
                <select
                  id={`${uid}-trendstyle`}
                  className="select"
                  value={config.trendingStyle}
                  onChange={e => onUpdate('trendingStyle', e.target.value)}
                >
                  {TREND_STYLE_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
              {fine && <TrendingFine uid={uid} config={config} onUpdate={onUpdate} />}
            </>
          )}

          {fine && <OutlineFine uid={uid} config={config} onUpdate={onUpdate} />}
        </Section>

        <Section title={t('Placeholders')}>
          {config.ageRating && (
            <ToggleRow
              label={t('Placeholder certificate')}
              hint={t('Draw NR where a title has no rating, so a grid keeps its shape')}
              checked={config.ageRatingPlaceholder}
              onChange={() => onUpdate('ageRatingPlaceholder', !config.ageRatingPlaceholder)}
            />
          )}

          <ToggleRow
            label={t('Placeholder genre badge')}
            hint={t('Draw the media type where a title has no genres')}
            checked={config.genrePlaceholder}
            onChange={() => onUpdate('genrePlaceholder', !config.genrePlaceholder)}
          />

          <ToggleRow
            label={t('Placeholder rating ring')}
            hint={t('Draw an empty ring where a title has no ratings')}
            checked={config.ratingRingPlaceholder}
            onChange={() => onUpdate('ratingRingPlaceholder', !config.ratingRingPlaceholder)}
          />

          {(config.genrePlaceholder || config.ageRatingPlaceholder || config.ratingRingPlaceholder) && (
            <Field label={t('Placeholder style')} htmlFor={`${uid}-phstyle`}>
              <select
                id={`${uid}-phstyle`}
                className="select"
                value={config.placeholderStyle || 'value'}
                onChange={e => onUpdate('placeholderStyle', e.target.value)}
              >
                <option value="value">{t('Fill the gap (ANIME, NR, an empty ring)')}</option>
                <option value="marker">{t('Mark it as nothing (hatched N/A)')}</option>
              </select>
            </Field>
          )}
        </Section>

        {mediaType === 'poster' && (
          <Section title={t('Watched progress')}>
            <ToggleRow
              label={t('Show watched progress on posters')}
              hint={t('A bar along the bottom of posters, filled to how far you are through the movie or series')}
              note={config.watchedProgress ? t('Only shows on install links that use your profile ID. Your alias and shared links never show it.') : undefined}
              checked={config.watchedProgress}
              onChange={() => onUpdate('watchedProgress', !config.watchedProgress)}
            />
            {config.watchedProgress && (
              <Field label={t('Progress From')} htmlFor={`${uid}-watchedsource`}>
                <select
                  id={`${uid}-watchedsource`}
                  className="select"
                  value={config.watchedSource}
                  onChange={e => onUpdate('watchedSource', e.target.value)}
                >
                  {WATCHED_SOURCES.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
            )}
            {config.watchedProgress && (
              <>
                <ColorField id={`${uid}-watched-color`} label={t('Bar Color')} value={config.watchedBarColor}
                  onChange={v => onUpdate('watchedBarColor', v)} fallback="#ffffff" resetLabel={t('Auto')} />
                <NumField id={`${uid}-watched-scale`} label={t('Bar thickness (%)')} value={config.watchedBarScale}
                  onChange={v => onUpdate('watchedBarScale', v)} min={25} max={400} placeholder="100" />
              </>
            )}
            {config.watchedProgress && (config.watchedSource === 'mdblist'
              ? <p className="hint">{t('Add your own MDBList API key to this profile. The server’s key cannot see what you have watched.')}</p>
              : traktLink)}
          </Section>
        )}

        <Section title={t('Ratings')}>
          <ToggleRow
            label={t('Hide Cinemeta rating')}
            hint={t('Serve Cinemeta metadata without its own rating')}
            checked={config.hideCinemetaRating}
            onChange={() => onUpdate('hideCinemetaRating', !config.hideCinemetaRating)}
          />

          {hasAnyRatingSource(config) && (
            <>
              <ToggleRow
                label={t('Aggregate bar')}
                hint={t('Score bar across the image edge')}
                checked={config.aggregateBar}
                onChange={() => onUpdate('aggregateBar', !config.aggregateBar)}
              />

              {config.aggregateBar && (
                <>
                  <Field label={t('Bar position')} htmlFor={`${uid}-barpos`}>
                    <select
                      id={`${uid}-barpos`}
                      className="select"
                      value={config.aggregateBarPos}
                      onChange={e => onUpdate('aggregateBarPos', e.target.value)}
                    >
                      <option value="bottom">{t('Bottom')}</option>
                      <option value="top">{t('Top')}</option>
                    </select>
                  </Field>
                  {fine && <AggregateFine uid={uid} config={config} onUpdate={onUpdate} />}
                </>
              )}
            </>
          )}
        </Section>

        <Section title={t('Where to watch')}>
          <ToggleRow
            label={t('Where to watch')}
            hint={t('Show streaming provider chips (Netflix, Prime…)')}
            checked={config.providers}
            onChange={() => onUpdate('providers', !config.providers)}
          />

          {(config.providers || config.releaseStatus) && (
            <Field
              label={t('Provider country')}
              htmlFor={`${uid}-provider-country`}
              hint={t("ISO country code (e.g. US, GB). Picks the streaming services shown, which region's release date the badge reads, and which regional artwork is preferred. Blank uses the default.")}
            >
              <input
                id={`${uid}-provider-country`}
                className="input"
                value={config.providersCountry}
                onChange={e => onUpdate('providersCountry', e.target.value.toUpperCase().slice(0, 2))}
                placeholder={t('default')}
                maxLength={2}
                style={{ maxWidth: '6rem', textTransform: 'uppercase' }}
              />
            </Field>
          )}

          {config.providers && (
            <>
              <div className="field">
                <span className="label" id={`${uid}-provider-allow`}>{t('Services to show')}</span>
                <div role="group" aria-labelledby={`${uid}-provider-allow`} style={{ display: 'flex', flexWrap: 'wrap', gap: 'var(--sp-2)' }}>
                  {STREAMING_SERVICES.map(name => {
                    const rank = config.providersAllow.indexOf(name);
                    return (
                      <button
                        key={name}
                        type="button"
                        className={`opt-btn${rank >= 0 ? ' opt-btn--active' : ''}`}
                        aria-pressed={rank >= 0}
                        onClick={() => onUpdate('providersAllow', rank >= 0
                          ? config.providersAllow.filter(n => n !== name)
                          : [...config.providersAllow, name])}
                      >
                        {rank >= 0 ? `${rank + 1}. ${name}` : name}
                      </button>
                    );
                  })}
                </div>
                <span className="hint">
                  {t('None picked shows every service. Picked ones show in the order you pick them, so pick the one you care about most first.')}
                </span>
              </div>
              <Field label={t('Service logos')} htmlFor={`${uid}-provider-logos`}>
                <select id={`${uid}-provider-logos`} className="select" value={config.providersLogos}
                  onChange={e => onUpdate('providersLogos', e.target.value)}>
                  {SERVICE_LOGO_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
              <Field label={t('Service logo style')} htmlFor={`${uid}-provider-style`}>
                <select id={`${uid}-provider-style`} className="select" value={config.providersStyle}
                  onChange={e => onUpdate('providersStyle', e.target.value)}>
                  {LOGO_STYLE_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
                </select>
              </Field>
              <Field label={t('Most services shown')} htmlFor={`${uid}-provider-max`} hint={t('1 to 5. Blank shows up to 5.')}>
                <input id={`${uid}-provider-max`} className="input" type="number" inputMode="numeric"
                  min={1} max={5} step={1} value={config.providersMax || ''} placeholder="5"
                  style={{ maxWidth: '6rem' }}
                  onChange={e => onUpdate('providersMax', e.target.value === '' ? 0 : Math.max(1, Math.min(5, Number(e.target.value))))} />
              </Field>
              <ToggleRow
                label={t('Subscriptions only')}
                hint={t('Leave out services that only rent the title')}
                checked={config.providersSubscriptionOnly}
                onChange={() => onUpdate('providersSubscriptionOnly', !config.providersSubscriptionOnly)}
              />
              <div className="field">
                <label className="label" htmlFor={`${uid}-network-tile`}>{t('Chip tile color')}</label>
                <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--sp-2)' }}>
                  <input
                    id={`${uid}-network-tile`}
                    type="color"
                    value={config.networkTileColor || '#14161a'}
                    onChange={e => onUpdate('networkTileColor', e.target.value)}
                    className="color-swatch"
                  />
                  <button
                    className={`opt-btn${!config.networkTileColor ? ' opt-btn--active' : ''}`}
                    onClick={() => onUpdate('networkTileColor', '')}
                    aria-pressed={!config.networkTileColor}
                    style={{ flex: 1 }}
                  >
                    {t('Default')}
                  </button>
                </div>
              </div>
              {fine && <ProvidersFine uid={uid} config={config} onUpdate={onUpdate} />}
            </>
          )}
        </Section>

        <Section
          title={<>
            {t('Quality badges')}
            {config.badges.length > 0 && (
              <span className="count-pill">{config.badges.length}</span>
            )}
          </>}
        >
          {/* A release format belongs to a file, not to a title, so no metadata
              source carries it. Checking means asking a stream addon, which the
              instance either has or does not. */}
          <span className="hint" style={{ marginBottom: 'var(--sp-2)' }}>
            {t('Pick the formats you care about. Each one is drawn on a title only when that title is actually available in it.')}
          </span>
          <ToggleRow
            label={t('Show quality badges')}
            hint={t('Turn them all off without losing which ones you picked')}
            checked={!config.qualityBadgesHidden}
            onChange={() => onUpdate('qualityBadgesHidden', !config.qualityBadgesHidden)}
          />
          <div className="chip-row" style={config.qualityBadgesHidden ? { opacity: 0.45 } : undefined}>
            {QUALITY_BADGE_OPTIONS.map(b => {
              const active = config.badges.includes(b.id);
              const supersededBy = suppressed[b.id];
              const label = QUALITY_BADGE_OPTIONS.find(o => o.id === supersededBy)?.label;
              return (
                <button
                  key={b.id}
                  className={`chip${active ? ' chip--active' : ''}${supersededBy ? ' chip--superseded' : ''}`}
                  onClick={() => onToggleBadge(b.id)}
                  aria-pressed={active}
                  title={supersededBy ? t('{covering} already covers {badge}, so it is not drawn', { covering: label ?? '', badge: b.label }) : undefined}
                >
                  {b.label}
                </button>
              );
            })}
          </div>
          <Field label={t('Show')} htmlFor={`${uid}-quality-mode`}>
            <select
              id={`${uid}-quality-mode`}
              className="select"
              value={config.qualityBadgesMode}
              onChange={e => {
                const mode = e.target.value;
                if (mode === 'best') {
                  const missing = QUALITY_BEST_TIERS.filter(tier => !config.badges.includes(tier));
                  if (missing.length > 0) onUpdate('badges', [...config.badges, ...missing]);
                }
                onUpdate('qualityBadgesMode', mode);
              }}
            >
              {QUALITY_MODE_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
            </select>
          </Field>
          <span className="hint" style={{ marginTop: 'var(--sp-2)' }}>
            {config.qualityBadgesMode === 'best' && `${t('Only the highest resolution available is drawn; HDR, Dolby Vision and audio badges still show if picked. CAM appears only when nothing better exists.')} `}
            {t('Rendered {position}. Corner positions stack into a column; the centre ones form a row.', { position: qualityPosLabel(t, config.qualityBadgesPos) })}
            {supersededLabels.length > 0 &&
              ` ${supersededLabels.length > 1
                ? t('{list} are already covered by a higher format you picked, so they are not drawn.', { list: supersededLabels.join(` ${t('and')} `) })
                : t('{list} is already covered by a higher format you picked, so it is not drawn.', { list: supersededLabels.join(` ${t('and')} `) })}`}
          </span>
          {fine && !config.qualityBadgesHidden && config.badges.length > 0 && (
            <QualityFine uid={uid} config={config} onUpdate={onUpdate} />
          )}
        </Section>

        <Section title={t('Info line')}>
          <ToggleRow
            label={t('Info line')}
            hint={t('Age rating, year and genre on one line at the foot of the artwork')}
            checked={config.metaLine}
            onChange={() => onUpdate('metaLine', !config.metaLine)}
          />

          {config.metaLine && (
            <>
              <ToggleRow
                label={t('Age rating in the info line')}
                hint={t('Off leaves the year and genre. Separate from the age rating badge, so the line can carry the certificate instead of a badge.')}
                checked={config.metaLineAgeRating}
                onChange={() => onUpdate('metaLineAgeRating', !config.metaLineAgeRating)}
              />
              <ToggleRow
                label={t('Genre in the info line')}
                hint={t('Off leaves the age rating and year. Separate from the genre badge, so the genre need not show twice.')}
                checked={config.metaLineGenre}
                onChange={() => onUpdate('metaLineGenre', !config.metaLineGenre)}
              />
              <Field label={t('Info line scale (%)')} htmlFor={`${uid}-metaline-scale`}
                hint={t('60–200. Blank keeps the default size.')}>
                <input id={`${uid}-metaline-scale`} className="input" type="number" inputMode="numeric"
                  min={60} max={200} step={5} value={config.metaLineScale || ''} placeholder={t('default')}
                  style={{ maxWidth: '7rem' }}
                  onChange={e => onUpdate('metaLineScale', e.target.value === '' ? 0 : Number(e.target.value))} />
              </Field>
              <Field label={t('Info line offset X')} htmlFor={`${uid}-metaline-ox`}
                hint={t('-1200 to 1200. Blank stays centred.')}>
                <input id={`${uid}-metaline-ox`} className="input" type="number" inputMode="numeric"
                  min={-1200} max={1200} value={config.metaLineOffsetX || ''} placeholder="0"
                  style={{ maxWidth: '7rem' }}
                  onChange={e => onUpdate('metaLineOffsetX', e.target.value === '' ? 0 : Number(e.target.value))} />
              </Field>
              <Field label={t('Info line offset Y')} htmlFor={`${uid}-metaline-oy`}
                hint={t('-1200 to 1200. Blank stays at the foot.')}>
                <input id={`${uid}-metaline-oy`} className="input" type="number" inputMode="numeric"
                  min={-1200} max={1200} value={config.metaLineOffsetY || ''} placeholder="0"
                  style={{ maxWidth: '7rem' }}
                  onChange={e => onUpdate('metaLineOffsetY', e.target.value === '' ? 0 : Number(e.target.value))} />
              </Field>
            </>
          )}
        </Section>

        <div>
          <button
            className="btn btn-ghost btn-sm"
            style={{ alignSelf: 'flex-start' }}
            onClick={onReset}
            title={t('Reset every setting for the {type} surface, including ratings and fine tuning', { type: mediaTypeWord })}
          >
            {t('Reset {type} to defaults', { type: mediaTypeWord })}
          </button>
          <span className="hint" style={{ marginTop: 'var(--sp-2)' }}>
            {t('Resets all {type} settings, including anything set under fine tuning. Undoable with Ctrl/Cmd+Z.', { type: mediaTypeWord })}
          </span>
        </div>
      </div>
    </div>
  );
}
