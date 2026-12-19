'use client';

import { useEffect, useState } from 'react';
import type { ConfigState, UpdateConfigFn } from './configurator-types';
import { useT, tOr } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';
import {
  RATING_OPTIONS, SIX_POS_OPTIONS, QUALITY_STYLE_OPTIONS, GENRE_STYLE_OPTIONS,
  AGE_STYLE_OPTIONS, GENRE_MODE_OPTIONS, ANIME_GROUPING_OPTIONS,
  GENRE_ACCENT_OPTIONS, GENRE_LABEL_OPTIONS, GENRE_BORDER_OPTIONS,
  GENRE_CASE_OPTIONS, GENRE_COUNT_OPTIONS, RING_CENTER_OPTIONS, RING_SHAPE_OPTIONS,
  AGGREGATE_SOURCE_OPTIONS, AGGREGATE_ACCENT_MODE_OPTIONS, SCOREBAR_STYLE_OPTIONS,
  BADGE_FONT_OPTIONS, RATING_PRESENTATION_OPTIONS, RATING_VALUE_MODE_OPTIONS, RELEASE_STATUS_STYLE_OPTIONS,
  RELEASE_CASE_OPTIONS, RELEASE_DATE_FORMAT_OPTIONS,
  ICON_SHAPE_OPTIONS, TREND_TAG_STYLE_OPTIONS, ACCENT_SHAPE_OPTIONS,
  LOGO_SHADOW_STYLE_OPTIONS,
  DEFAULT_CRITICS_PRIORITY, DEFAULT_AUDIENCE_PRIORITY,
} from './configurator-types';
import { resolveShares, rebalance } from '@/lib/shares';
import { fetchGenreFamilies, type GenreFamily } from '@/lib/api';
import { fetchIconPack, isIconUrl } from './icon-pack';

// The sources a vote minimum can act on. The rest either report no count or
// count reviewing publications, where a minimum means nothing.
export const MIN_VOTE_SOURCES = [
  { id: 'imdb', label: 'IMDb' },
  { id: 'letterboxd', label: 'Letterboxd' },
  { id: 'metacriticuser', label: 'Metacritic User' },
  { id: 'trakt', label: 'Trakt' },
  { id: 'tmdb', label: 'TMDB' },
  { id: 'simkl', label: 'SIMKL' },
];

/**
 * The fine-tuning controls for one badge: scale, position, offset, opacity and
 * colour. They live directly beneath the badge they style, so a badge is
 * configured in one place rather than split across a basic and an advanced
 * destination. Every group is gated on the configurator's fine-tuning switch.
 */

interface GroupProps {
  uid: string;
  config: ConfigState;
  onUpdate: UpdateConfigFn;
}

/**
 * The shell every fine-tuning group shares: a bordered box with the group's name
 * as a legend, matching the other panel sections so the fine groups read as
 * distinct rather than one long column. The legend is the accessible name too,
 * so a screen reader announces the boundary a sighted user now also sees.
 */
function FineGroup({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <fieldset className="fine-group">
      <legend className="fine-group-legend label">{label}</legend>
      {children}
    </fieldset>
  );
}

// ── Field primitives ──────────────────────────────────────────────────────────

/**
 * A labelled numeric field paired with a range slider so the valid range is
 * visible and values can be scrubbed against the live preview, not just typed.
 * Zero renders the number as the "default" placeholder. For most fields 0 is a
 * "use the default" sentinel below the real range; pass `zeroIsDefault={false}`
 * for fields where 0 is a genuine value (e.g. a centred offset).
 *
 * The placeholder carries the "this is the default" signal on its own — spelling
 * it out per field stacked the same sentence under a dozen controls at once.
 */
export function NumField({
  id, label, value, onChange, min, max, step = 1, placeholder = 'default', hint, zeroIsDefault = true,
}: {
  id: string; label: string; value: number; onChange: (v: number) => void;
  min: number; max: number; step?: number; placeholder?: string; hint?: string; zeroIsDefault?: boolean;
}) {
  const t = useT();
  const isDefault = zeroIsDefault && value === 0;
  // When the value is the default sentinel the slider rests at min; otherwise it
  // mirrors the current value, clamped so a stale out-of-range value still shows.
  const sliderValue = isDefault ? min : Math.max(min, Math.min(max, value));
  return (
    <div className="field">
      <label className="label" htmlFor={id}>{label}</label>
      <div className="numfield-row">
        <input
          id={id}
          className="input numfield-num"
          type="number"
          inputMode="numeric"
          min={min}
          max={max}
          step={step}
          value={isDefault ? '' : value}
          placeholder={t(placeholder)}
          onChange={e => {
            const n = e.target.value === '' ? 0 : Number(e.target.value);
            onChange(Number.isFinite(n) ? n : 0);
          }}
          onBlur={() => {
            // Snap an out-of-range entry back into [min, max] on commit. 0 is the
            // "default" sentinel and is always allowed through.
            if (value === 0) return;
            const clamped = Math.max(min, Math.min(max, value));
            if (clamped !== value) onChange(clamped);
          }}
        />
        <input
          type="range"
          className="numfield-range"
          min={min}
          max={max}
          step={step}
          value={sliderValue}
          onChange={e => onChange(Number(e.target.value))}
          aria-label={t('{label} slider', { label })}
        />
      </div>
      {hint && <span className="hint" style={{ marginTop: 'var(--sp-1)' }}>{hint}</span>}
    </div>
  );
}

/** A labelled color field with an "auto/none" reset when a fallback exists. */
export type ScoreStop = { id: number; score: number; color: string };

const STOP_HEX_RE = /^#(?:[0-9a-f]{3}|[0-9a-f]{6})$/i;

/**
 * The renderer's own rules: comma-separated `score:#hex`, score 0-100, and a
 * part it cannot read is dropped rather than failing the whole string.
 */
export function parseScoreStops(raw: string): { score: number; color: string }[] {
  return (raw || '').split(',').flatMap(part => {
    const at = part.indexOf(':');
    if (at < 0) return [];
    const score = Number(part.slice(0, at).trim());
    const color = part.slice(at + 1).trim();
    if (!Number.isFinite(score) || score < 0 || score > 100) return [];
    if (!STOP_HEX_RE.test(color)) return [];
    return [{ score, color }];
  });
}

export function serializeScoreStops(rows: ScoreStop[]): string {
  return rows.map(r => `${Number(r.score.toFixed(2))}:${r.color}`).join(',');
}

/** The ramp as CSS, which is the same interpolation the renderer does. */
export function stopsGradient(rows: ScoreStop[]): string {
  const sorted = [...rows].sort((a, b) => a.score - b.score);
  if (sorted.length === 0) return '';
  if (sorted.length === 1) return sorted[0].color;
  return `linear-gradient(to right, ${sorted.map(r => `${r.color} ${r.score}%`).join(', ')})`;
}

export function seedStops(raw: string, start: number) {
  const parsed = parseScoreStops(raw);
  return {
    rows: parsed.map((s, i) => ({ ...s, id: start + i })),
    nextId: start + parsed.length,
    written: raw,
  };
}

/**
 * Colour stops as rows rather than as the string they are stored in. The format
 * is unchanged, so an existing config still loads and a shared link still works.
 *
 * The preview bar is the point of it: one stop per band reads as correct and
 * renders a gradient, and the bar shows that before a render does.
 */
function ScoreStopsField({ uid, value, onChange }: {
  uid: string; value: string; onChange: (v: string) => void;
}) {
  const t = useT();
  const [state, setState] = useState(() => seedStops(value, 0));
  // A preset, an undo or a shared link replaces the string from outside. React
  // allows adjusting state during render for exactly this, and it avoids the
  // round trip an effect would add.
  if (value !== state.written) setState(seedStops(value, state.nextId));

  const { rows } = state;
  const commit = (next: ScoreStop[], nextId = state.nextId) => {
    const raw = serializeScoreStops(next);
    setState({ rows: next, nextId, written: raw });
    onChange(raw);
  };
  const lastScore = rows.length ? rows[rows.length - 1].score : -10;
  const nextScore = Math.min(100, Math.max(0, lastScore + 10));
  const addStops = (added: { score: number; color: string }[]) =>
    commit(
      [...rows, ...added.map((s, i) => ({ ...s, id: state.nextId + i }))],
      state.nextId + added.length,
    );

  const gradient = stopsGradient(rows);
  return (
    <div className="field" role="group" aria-labelledby={`${uid}-stops-label`}>
      <span className="label" id={`${uid}-stops-label`}>{t('Colour stops')}</span>
      {rows.length > 0 && (
        <div
          className="stops-preview"
          style={gradient.startsWith('linear-gradient') ? { backgroundImage: gradient } : { background: gradient }}
          aria-hidden="true"
        />
      )}
      {rows.map((row, i) => (
        <div className="stops-row" key={row.id}>
          <input
            className="input stops-score"
            type="number"
            inputMode="numeric"
            min={0}
            max={100}
            step={1}
            value={row.score}
            aria-label={t('Stop {n} score', { n: i + 1 })}
            onChange={e => {
              const n = Number(e.target.value);
              commit(rows.map(r => (r.id === row.id
                ? { ...r, score: Number.isFinite(n) ? Math.min(100, Math.max(0, n)) : 0 }
                : r)));
            }}
          />
          <input
            className="color-swatch"
            type="color"
            value={row.color}
            aria-label={t('Stop {n} colour', { n: i + 1 })}
            onChange={e => commit(rows.map(r => (r.id === row.id ? { ...r, color: e.target.value } : r)))}
          />
          <button
            type="button"
            className="opt-btn stops-remove"
            aria-label={t('Remove stop {n}', { n: i + 1 })}
            onClick={() => commit(rows.filter(r => r.id !== row.id))}
          >
            {t('Remove')}
          </button>
        </div>
      ))}
      <div className="stops-actions">
        <button
          type="button"
          className="opt-btn"
          onClick={() => addStops([{ score: nextScore, color: '#3355ff' }])}
        >
          {t('Add stop')}
        </button>
        <button
          type="button"
          className="opt-btn"
          onClick={() => addStops([
            { score: nextScore, color: '#3355ff' },
            { score: Math.min(100, nextScore + 9), color: '#3355ff' },
          ])}
        >
          {t('Add flat band')}
        </button>
      </div>
      <p className="hint">
        {t('Score to colour, on a 0–100 scale, so 4 out of 10 is 40. Colours blend between stops: a band of one flat colour needs the same colour at both ends, which is what Add flat band does. Blank uses the built-in bands.')}
      </p>
    </div>
  );
}

export function ColorField({
  id, label, value, onChange, fallback = '#3355ff', resetLabel,
}: {
  id: string; label: string; value: string; onChange: (v: string) => void;
  fallback?: string; resetLabel?: string;
}) {
  return (
    <div className="field">
      <label className="label" htmlFor={id}>{label}</label>
      <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--sp-2)' }}>
        <input
          id={id}
          type="color"
          value={value || fallback}
          onChange={e => onChange(e.target.value)}
          className="color-swatch"
        />
        {resetLabel && (
          <button
            className={`opt-btn${!value ? ' opt-btn--active' : ''}`}
            onClick={() => onChange('')}
            aria-pressed={!value}
            style={{ flex: 1 }}
          >
            {resetLabel}
          </button>
        )}
      </div>
    </div>
  );
}

/** The typeface picker the genre and rating badges share. */
function FontSelect({
  id, label, value, onChange,
}: { id: string; label: string; value: string; onChange: (v: string) => void }) {
  const t = useT();
  return (
    <div className="field">
      <label className="label" htmlFor={id}>{label}</label>
      <select id={id} className="select" value={value} onChange={e => onChange(e.target.value)} style={{ maxWidth: '12rem' }}>
        {BADGE_FONT_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
      </select>
    </div>
  );
}

/** A labelled on/off switch, matching the display panel's toggle rows. */
function ToggleField({ id, label, hint, checked, onChange }: {
  id: string; label: string; hint?: string; checked: boolean; onChange: (v: boolean) => void;
}) {
  return (
    <div className="toggle-row">
      <div>
        <span className="label" style={{ marginBottom: 0 }} id={`${id}-label`}>{label}</span>
        {hint ? <span className="hint" style={{ marginTop: 0 }}>{hint}</span> : null}
      </div>
      <button
        role="switch"
        aria-checked={checked}
        aria-labelledby={`${id}-label`}
        className={`toggle${checked ? ' toggle--on' : ''}`}
        onClick={() => onChange(!checked)}
      >
        <span className="toggle-thumb" />
      </button>
    </div>
  );
}

/** A six-position picker backed by a native select for compactness. */
function PosSelect({
  id, label, value, onChange,
}: { id: string; label: string; value: string; onChange: (v: string) => void }) {
  const t = useT();
  return (
    <div className="field">
      <label className="label" htmlFor={id}>{label}</label>
      <select id={id} className="select" value={value} onChange={e => onChange(e.target.value)} style={{ maxWidth: '12rem' }}>
        {SIX_POS_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
      </select>
    </div>
  );
}

/** An option grid of mutually exclusive styles, the shape most groups repeat. */
function StyleGrid({
  id, label, options, value, onChange, columns = 3, hint,
}: {
  id: string; label: string; options: readonly { id: string; label: string }[];
  value: string; onChange: (v: string) => void; columns?: number; hint?: React.ReactNode;
}) {
  const t = useT();
  return (
    <div className="field">
      <span className="label" id={id}>{label}</span>
      <div
        className="opt-grid"
        style={{ gridTemplateColumns: `repeat(${columns}, 1fr)` }}
        role="group"
        aria-labelledby={id}
      >
        {options.map(o => (
          <button
            key={o.id}
            className={`opt-btn${value === o.id ? ' opt-btn--active' : ''}`}
            onClick={() => onChange(o.id)}
            aria-pressed={value === o.id}
          >
            {t(o.label)}
          </button>
        ))}
      </div>
      {hint && <p className="hint">{hint}</p>}
    </div>
  );
}

// ── Ratings groups ────────────────────────────────────────────────────────────

/**
 * ProviderOverrides lets each selected rating source use a custom accent colour
 * instead of its brand default. Only the sources currently in the poster show
 * up here, so the list tracks the Sources selection.
 */
function ProviderOverrides({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  const selected = RATING_OPTIONS.filter(r => config.ratings.includes(r.id));
  if (selected.length === 0) return null;

  const setOverride = (id: string, hex: string) => {
    onUpdate('ratingProviderOverrides', { ...config.ratingProviderOverrides, [id]: hex });
  };
  const clearOverride = (id: string) => {
    const next = { ...config.ratingProviderOverrides };
    delete next[id];
    onUpdate('ratingProviderOverrides', next);
  };
  const setScale = (id: string, pct: number) => {
    const next = { ...config.ratingProviderIconScale };
    if (pct === 100 || !pct) delete next[id];
    else next[id] = pct;
    onUpdate('ratingProviderIconScale', next);
  };

  return (
    <details className="adv-details">
      <summary>
        {t('Per-provider colors')}
      </summary>
      <div className="cfg-fields" style={{ marginTop: 'var(--sp-2)' }}>
        <p className="hint" style={{ marginTop: 0 }}>
          {t("Override a source's accent colour and mark size. Sources left alone keep their brand colour at full size.")}
        </p>
        {selected.map(r => {
          const override = config.ratingProviderOverrides[r.id];
          return (
            <div className="field" key={r.id}>
              <label className="label" htmlFor={`${uid}-provover-${r.id}`}>{r.label}</label>
              <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--sp-2)' }}>
                <input
                  id={`${uid}-provover-${r.id}`}
                  type="color"
                  value={override || r.accent}
                  onChange={e => setOverride(r.id, e.target.value)}
                  className="color-swatch"
                />
                <button
                  className={`opt-btn${!override ? ' opt-btn--active' : ''}`}
                  onClick={() => clearOverride(r.id)}
                  aria-pressed={!override}
                  style={{ flex: 1 }}
                >
                  {t('Brand default')}
                </button>
              </div>
              <NumField id={`${uid}-provscale-${r.id}`} label={t('{label} mark size (%)', { label: r.label })}
                value={config.ratingProviderIconScale[r.id] ?? 0}
                onChange={v => setScale(r.id, v)} min={50} max={150} step={5} placeholder="100" />
            </div>
          );
        })}
      </div>
    </details>
  );
}

/** One source's custom mark URL, committed on blur or Enter. Keyed on the value, so a pack import resets the draft. */
function IconUrlField({ id, label, value, onCommit }: {
  id: string; label: string; value: string; onCommit: (url: string) => void;
}) {
  const t = useT();
  const [draft, setDraft] = useState(value);
  const trimmed = draft.trim();
  const invalid = trimmed !== '' && !isIconUrl(trimmed);
  const commit = () => {
    if (!invalid && trimmed !== value) onCommit(trimmed);
  };
  return (
    <div className="field">
      <label className="label" htmlFor={id}>{label}</label>
      <input
        id={id}
        type="url"
        className="input"
        value={draft}
        placeholder={t('Bundled icon')}
        spellCheck={false}
        aria-invalid={invalid}
        onChange={e => setDraft(e.target.value)}
        onBlur={commit}
        onKeyDown={e => { if (e.key === 'Enter') commit(); }}
      />
      {invalid && <span className="hint" style={{ marginTop: 'var(--sp-1)' }}>{t('Use an http(s) link to a PNG, JPEG, WebP or GIF.')}</span>}
    </div>
  );
}

/**
 * ProviderIcons swaps a source's bundled mark for an image the user links to,
 * one at a time or from a Fusion-format icon pack.
 */
function ProviderIcons({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  const [packUrl, setPackUrl] = useState('');
  const [status, setStatus] = useState<{ ok: boolean; text: string } | null>(null);
  const [busy, setBusy] = useState(false);
  const selected = RATING_OPTIONS.filter(r => config.ratings.includes(r.id));
  if (selected.length === 0) return null;

  const icons = config.ratingProviderIconUrl;
  const setIcon = (id: string, url: string) => {
    const next = { ...icons };
    if (url) next[id] = url;
    else delete next[id];
    onUpdate('ratingProviderIconUrl', next);
  };
  const importPack = async () => {
    setBusy(true);
    setStatus(null);
    try {
      const { icons: all, skipped } = await fetchIconPack(packUrl.trim());
      const found = Object.fromEntries(Object.entries(all).filter(([id]) => config.ratings.includes(id)));
      const count = Object.keys(found).length;
      if (count === 0) {
        setStatus({ ok: false, text: t('No icons in that pack matched a selected rating source.') });
        return;
      }
      onUpdate('ratingProviderIconUrl', { ...icons, ...found });
      const extra = skipped > 0
        ? ` ${skipped === 1 ? t('1 entry was not recognised.') : t('{n} entries were not recognised.', { n: skipped })}`
        : '';
      setStatus({ ok: true, text: `${count === 1 ? t('Imported 1 icon.') : t('Imported {n} icons.', { n: count })}${extra}` });
    } catch (e) {
      setStatus({ ok: false, text: e instanceof Error ? t(e.message) : t('The pack could not be imported.') });
    } finally {
      setBusy(false);
    }
  };
  const customCount = Object.keys(icons).length;

  return (
    <details className="adv-details">
      <summary>
        {t('Custom icons')}
      </summary>
      <div className="cfg-fields" style={{ marginTop: 'var(--sp-2)' }}>
        <p className="hint" style={{ marginTop: 0 }}>
          {t("Link an image to use instead of a source's bundled icon. PNG, JPEG, WebP or GIF, up to 1 MB. A link that fails to load falls back to the bundled icon.")}
        </p>
        <div className="field">
          <label className="label" htmlFor={`${uid}-iconpack`}>{t('Import an icon pack')}</label>
          <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--sp-2)' }}>
            <input
              id={`${uid}-iconpack`}
              type="url"
              className="input"
              style={{ flex: 1 }}
              value={packUrl}
              placeholder="https://…/icon-pack.json"
              spellCheck={false}
              onChange={e => setPackUrl(e.target.value)}
              onKeyDown={e => { if (e.key === 'Enter' && packUrl.trim()) void importPack(); }}
            />
            <button type="button" className="opt-btn" onClick={() => void importPack()} disabled={busy || !packUrl.trim()}>
              {busy ? t('Importing…') : t('Import')}
            </button>
          </div>
          <span className="hint" style={{ marginTop: 'var(--sp-1)' }}>
            {t('Fusion-format packs work: a JSON list of names and links, such as "IMDb (IM)".')}
          </span>
          {status && (
            <span className="hint" role="status" style={{ marginTop: 'var(--sp-1)' }}>{status.text}</span>
          )}
        </div>
        {selected.map(r => (
          <IconUrlField
            key={`${r.id}:${icons[r.id] ?? ''}`}
            id={`${uid}-provicon-${r.id}`}
            label={t('{label} icon', { label: r.label })}
            value={icons[r.id] ?? ''}
            onCommit={url => setIcon(r.id, url)}
          />
        ))}
        {icons.rt && selected.some(r => r.id === 'rt') && (
          <ToggleField id={`${uid}-keep-rt-marks`} label={t("Keep RT's Certified Fresh and Rotten marks")}
            checked={config.customIconKeepRtMarks}
            onChange={v => onUpdate('customIconKeepRtMarks', v)}
            hint={t('Use your Rotten Tomatoes icon only for a plain Fresh score, and the bundled marks for Certified Fresh and Rotten.')} />
        )}
        {customCount > 0 && (
          <button type="button" className="opt-btn" onClick={() => { onUpdate('ratingProviderIconUrl', {}); setStatus(null); }}>
            {t('Use bundled icons for every source')}
          </button>
        )}
      </div>
    </details>
  );
}

/**
 * ProviderWeights splits 100% between the selected sources, deciding how much
 * each one counts wherever XRDB combines several into one number: the rating
 * ring, the aggregate bar, and the averaged presentations. It changes those
 * scores, never the individual badges.
 *
 * Moving one source moves the others, so the split always totals 100 and there
 * is no invalid state to warn about or correct.
 */
function ProviderWeights({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  const selected = RATING_OPTIONS.filter(r => config.ratings.includes(r.id));
  if (selected.length === 0) return null;

  const ids = selected.map(r => r.id);
  const shares = resolveShares(ids, config.ratingProviderWeights);
  const isEven = Object.keys(config.ratingProviderWeights).length === 0;

  const setShare = (id: string, share: number) => {
    onUpdate('ratingProviderWeights', rebalance(ids, shares, id, share));
  };

  return (
    <details className="adv-details">
      <summary>
        {t('Source weighting')}
      </summary>
      <div className="cfg-fields" role="group" aria-label={t('Source weighting')} style={{ marginTop: 'var(--sp-2)' }}>
        <p className="hint" style={{ marginTop: 0 }}>
          {t('How the ring, the score bar and the averaged presentations divide their score between sources. Moving one adjusts the rest to keep the total at 100%. A source on 0% stops counting but keeps its own badge, and one with no rating for a title hands its share to the others.')}
        </p>
        {selected.map(r => (
          <NumField
            key={r.id}
            id={`${uid}-weight-${r.id}`}
            label={t('{label} (%)', { label: r.label })}
            value={shares[r.id] ?? 0}
            onChange={v => setShare(r.id, v)}
            min={0}
            max={100}
            step={1}
            zeroIsDefault={false}
          />
        ))}
        <div className="share-total">
          <span>{t('Total')}</span>
          <span className="share-total-value">
            {ids.reduce((sum, id) => sum + (shares[id] ?? 0), 0)}%
          </span>
        </div>
        <button
          className={`opt-btn${isEven ? ' opt-btn--active' : ''}`}
          onClick={() => onUpdate('ratingProviderWeights', {})}
          aria-pressed={isEven}
        >
          {t('Even split')}
        </button>
      </div>
    </details>
  );
}

// The presentations that draw score pills rather than the badge strip, so they
// are the ones the pill placement reaches.
export const PILL_PRESENTATIONS: string[] = ['minimal', 'average', 'dual', 'dual-minimal'];

// Every element that reads the score colours. The group has to render when any
// of them can draw: gating it on one consumer is what made the colours
// unreachable for a ring with no badges, and hid them behind the aggregate bar
// before that. Add a reader here when one starts consuming the stops.
export function scoreColoursHaveAReader(config: ConfigState): boolean {
  return config.ratingsLayout !== 'none'
    || PILL_PRESENTATIONS.includes(config.ratingPresentation)
    || config.aggregateBar
    || config.ratingRing;
}

// Every element that reads the score stops themselves, as opposed to the group
// that contains them. The ring reads them whatever the accent mode says, so the
// field has to render for it. Add a reader here when one starts consuming them.
export function scoreStopsHaveAReader(config: ConfigState): boolean {
  return config.ratingRing;
}

// Only the standard presentation draws the badge strip. Every other one puts
// something else in its place, and the strip's own controls stop reaching the
// image, so they are not offered.
export const drawsBadgeStrip = (presentation: string) =>
  presentation === '' || presentation === 'standard';

// A rating source can be chosen on the general list or on any of the per-type
// lists, and the renderer reads all four. A control gated on the general list
// alone disappears for a config the backend supports, with nothing on screen
// saying why. Go answers this with RatingsCandidates; this is the same question.
export const hasAnyRatingSource = (config: ConfigState) =>
  config.ratings.length > 0 ||
  config.ratingsMovie.length > 0 ||
  config.ratingsSeries.length > 0 ||
  config.ratingsAnime.length > 0;

// Of those, the ones whose pills carry no label, so an accent colour has no
// rail to fill and marks the capsule itself.
export const LABELLESS_PRESENTATIONS: string[] = ['minimal', 'dual-minimal'];

// A stored width doubles as an off switch at -1 and a hairline at 0, which a box
// labelled in pixels does not suggest. The picker names the three states and
// reveals the number only when one is being chosen. Shared by both badge
// families so they read the same.
// -1 is an invisible centre and 0 is unset, so the two states a number field
// cannot express get named instead.
function ringCenterMode(opacity: number): string {
  if (opacity < 0) return 'invisible';
  if (opacity === 0) return 'default';
  return 'custom';
}

function genreBorderMode(width: number): string {
  if (width < 0) return 'off';
  if (width === 0) return 'hairline';
  return 'custom';
}

export function RatingBadgesFine({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  const strip = drawsBadgeStrip(config.ratingPresentation);
  const pills = PILL_PRESENTATIONS.includes(config.ratingPresentation);
  return (
    <FineGroup label={t('Rating badges')}>
      <StyleGrid
        id={`${uid}-rating-pres-label`}
        label={t('Presentation')}
        options={RATING_PRESENTATION_OPTIONS}
        value={config.ratingPresentation}
        onChange={v => onUpdate('ratingPresentation', v)}
        hint={tOr(t, RATING_PRESENTATION_OPTIONS.find(o => o.id === config.ratingPresentation)?.desc)}
      />
      {PILL_PRESENTATIONS.includes(config.ratingPresentation) && (
        <PosSelect id={`${uid}-aggregate-pill-pos`} label={t('Pill position')}
          value={config.aggregatePillPos}
          onChange={v => onUpdate('aggregatePillPos', v)} />
      )}
      {config.ratingPresentation !== 'scorebar' && (
        <StyleGrid
          id={`${uid}-rating-value-mode-label`}
          label={t('Value scale')}
          options={RATING_VALUE_MODE_OPTIONS}
          value={config.ratingValueMode}
          onChange={v => onUpdate('ratingValueMode', v)}
          hint={tOr(t, RATING_VALUE_MODE_OPTIONS.find(o => o.id === config.ratingValueMode)?.desc)}
        />
      )}
      <FontSelect id={`${uid}-rating-font`} label={t('Rating badge font')}
        value={config.ratingBadgeFont}
        onChange={v => onUpdate('ratingBadgeFont', v)} />
      {strip && (
        <StyleGrid
          id={`${uid}-icon-shape-label`}
          label={t('Icon shape')}
          options={ICON_SHAPE_OPTIONS}
          value={config.iconShape}
          onChange={v => onUpdate('iconShape', v)}
          columns={4}
          hint={t("Trim each provider's mark to a shape. Original keeps its own outline.")}
        />
      )}
      {strip && (
        <ToggleField id={`${uid}-icon-plate-filled`} label={t("Fill the mark's plate")}
          checked={config.iconPlateFilled}
          onChange={v => onUpdate('iconPlateFilled', v)}
          hint={t("Fills the shape behind each provider mark with that site's own colour. Needs an icon shape other than Original.")} />
      )}
      {(strip || pills) && (
        <NumField id={`${uid}-rating-scale`} label={t('Scale (%)')} value={config.ratingBadgeScale}
          onChange={v => onUpdate('ratingBadgeScale', v)} min={70} max={600} step={5}
          hint={t('70–600. Blank keeps the default size.')} />
      )}
      {strip && (
        <>
          <ToggleField id={`${uid}-rating-hide-icon`} label={t('Hide provider marks')}
            checked={config.ratingIconHidden}
            onChange={v => onUpdate('ratingIconHidden', v)}
            hint={t("Show the score on its own, without the provider's logo.")} />
          <ToggleField id={`${uid}-stacked-line`} label={t('Hide the stacked accent bar')}
            checked={config.stackedLineHidden}
            onChange={v => onUpdate('stackedLineHidden', v)}
            hint={t('Drops the coloured bar above the mark in the stacked style.')} />
          <ToggleField id={`${uid}-rating-accent-bar`} label={t('Hide the accent stripe')}
            checked={config.ratingAccentBarHidden}
            onChange={v => onUpdate('ratingAccentBarHidden', v)}
            hint={t('Drops the coloured stripe down the left edge, keeping the badge shape.')} />
          <NumField id={`${uid}-ratings-max`} label={t('Max badges')} value={config.ratingsMax}
            onChange={v => onUpdate('ratingsMax', v)} min={0} max={20} placeholder={t('no cap')}
            hint={t('0 shows all selected sources that have data.')} />
        </>
      )}
      {(strip || pills) && (
        <div className="numfield-pair">
          <NumField id={`${uid}-rating-ox`} label={t('Offset X')} value={config.ratingBadgeOffsetX}
            onChange={v => onUpdate('ratingBadgeOffsetX', v)} min={-1200} max={1200} zeroIsDefault={false} />
          <NumField id={`${uid}-rating-oy`} label={t('Offset Y')} value={config.ratingBadgeOffsetY}
            onChange={v => onUpdate('ratingBadgeOffsetY', v)} min={-1200} max={1200} zeroIsDefault={false} />
        </div>
      )}
      {strip && (
        <>
          <ToggleField id={`${uid}-vote-counts`} label={t('Show vote counts')}
            checked={config.ratingVoteCounts}
            onChange={v => onUpdate('ratingVoteCounts', v)}
            hint={t('Append the number of votes to each score. Only IMDb, MDBList and TMDB report one; other sources show the score alone.')} />
          <ToggleField id={`${uid}-hide-native-scale`} label={t("Hide the score's scale")}
            checked={config.hideNativeScale}
            onChange={v => onUpdate('hideNativeScale', v)}
            hint={t('Draw a five- or four-point score bare, so Letterboxd reads 4.6 rather than 4.6/5. The scale is what stops a high five-point score being read as a low ten-point one, so leave it on unless every source in your row shares a scale.')} />
          <ToggleField id={`${uid}-mal-episode-only`} label={t('Episode-only MAL scores')}
            checked={config.malEpisodeOnly}
            onChange={v => onUpdate('malEpisodeOnly', v)}
            hint={t('On episode artwork, hide the series MAL score when that episode has no score of its own.')} />
          <ToggleField id={`${uid}-min-votes`} label={t('Hide thin ratings')}
            checked={config.ratingMinVotes}
            onChange={v => onUpdate('ratingMinVotes', v)}
            hint={t("Hide a score resting on too few votes to mean anything. Applies to IMDb, Letterboxd, Trakt, TMDB, SIMKL and Metacritic's user score. Metacritic, Rotten Tomatoes and Popcorn are never hidden: their counts measure how many critics reviewed a title, not how confident the score is. A source that reports no count is left alone.")} />
          {config.ratingMinVotes && (
            <details className="adv-details">
              <summary>{t('Minimum votes per source')}</summary>
              <div className="cfg-fields" style={{ marginTop: 'var(--sp-2)' }}>
                <p className="hint" style={{ marginTop: 0 }}>
                  {t('Leave a source empty to follow the built-in minimum, or set 0 to stop hiding that source.')}
                </p>
                {MIN_VOTE_SOURCES.map(src => (
                  <NumField key={src.id} id={`${uid}-minvotes-${src.id}`} label={src.label}
                    value={config.ratingMinVotesBySource[src.id] ?? 0}
                    onChange={v => {
                      const next = { ...config.ratingMinVotesBySource };
                      if (v === 0) delete next[src.id]; else next[src.id] = v;
                      onUpdate('ratingMinVotesBySource', next);
                    }}
                    min={0} max={1000000} zeroIsDefault />
                ))}
              </div>
            </details>
          )}
          <ToggleField id={`${uid}-bottom-row`} label={t('Single row')}
            checked={config.bottomRatingsRow}
            onChange={v => onUpdate('bottomRatingsRow', v)}
            hint={t('Keep every badge on one row instead of wrapping. The row follows the ratings layout.')} />
          <ToggleField id={`${uid}-unavailable-mark`} label={t('Mark a rating hidden for too few votes')}
            checked={config.ratingUnavailableMark}
            onChange={v => onUpdate('ratingUnavailableMark', v)}
            hint={t('Draw a dash where a rating would go when the minimum vote count hid it, so the source keeps its place in the row. Needs the minimum turned on. A source we could not reach is never marked.')} />
          <ToggleField id={`${uid}-uniform-width`} label={t('Match badge widths')}
            checked={config.ratingsUniformWidth}
            onChange={v => onUpdate('ratingsUniformWidth', v)}
            hint={t('Pad every badge to the widest so they share one edge. Marks differ in width, so matching the value scale alone will not line them up. Costs a little width in a row.')} />
          <ToggleField id={`${uid}-ratings-anchored`} label={t('Anchor badges to the edge')}
            checked={config.ratingsAnchored}
            onChange={v => onUpdate('ratingsAnchored', v)}
            hint={t('Row flush to the poster edge with squared corners.')} />
          <NumField id={`${uid}-edge-offset`} label={t('Edge inset (px)')} value={config.posterEdgeOffset}
            onChange={v => onUpdate('posterEdgeOffset', v)} min={0} max={80}
            hint={t('Push the strip further in from the edge it sits against.')} />
          <details className="adv-details">
            <summary>{t('Per-style nudges')}</summary>
            <div className="cfg-fields" style={{ marginTop: 'var(--sp-2)' }}>
              <p className="hint">{t('A nudge kept separately for each badge style, so switching style keeps both positions.')}</p>
              <div className="numfield-pair">
                <NumField id={`${uid}-off-x-glass`} label={t('Other styles X')} value={config.ratingXOffsetPillGlass}
                  onChange={v => onUpdate('ratingXOffsetPillGlass', v)} min={-1200} max={1200} zeroIsDefault={false} />
                <NumField id={`${uid}-off-y-glass`} label={t('Other styles Y')} value={config.ratingYOffsetPillGlass}
                  onChange={v => onUpdate('ratingYOffsetPillGlass', v)} min={-1200} max={1200} zeroIsDefault={false} />
              </div>
              <div className="numfield-pair">
                <NumField id={`${uid}-off-x-square`} label={t('Square X')} value={config.ratingXOffsetSquare}
                  onChange={v => onUpdate('ratingXOffsetSquare', v)} min={-1200} max={1200} zeroIsDefault={false} />
                <NumField id={`${uid}-off-y-square`} label={t('Square Y')} value={config.ratingYOffsetSquare}
                  onChange={v => onUpdate('ratingYOffsetSquare', v)} min={-1200} max={1200} zeroIsDefault={false} />
              </div>
            </div>
          </details>
        </>
      )}
      <NumField id={`${uid}-badge-density`} label={t('Badge density (%)')} value={config.ratingBadgeDensity}
        onChange={v => onUpdate('ratingBadgeDensity', v)} min={60} max={140} step={5}
        hint={t('Padding inside each badge and the gap to its logo. Lower hugs the contents.')} />
      <NumField id={`${uid}-badge-gap`} label={t('Space between badges (%)')} value={config.ratingBadgeGap}
        onChange={v => onUpdate('ratingBadgeGap', v)} min={20} max={300} step={10}
        hint={t('The gap between rating badges and between their rows. Blank keeps the default.')} />
      <NumField id={`${uid}-icon-gap`} label={t('Space between logo and score (%)')} value={config.ratingIconGap}
        onChange={v => onUpdate('ratingIconGap', v)} min={10} max={300} step={10}
        hint={t("The gap between each badge's logo and its score. Blank keeps the default.")} />
      <ColorField id={`${uid}-rating-value`} label={t('Score text colour')} value={config.ratingValueColor}
        onChange={v => onUpdate('ratingValueColor', v)} fallback="#ffffff" resetLabel={t('Style default')} />
      <div className="field">
        <label className="label" htmlFor={`${uid}-badge-border`}>{t('Badge outline')}</label>
        <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--sp-2)' }}>
          <input
            id={`${uid}-badge-border`}
            type="color"
            value={config.ratingBadgeBorderColor || '#ffffff'}
            onChange={e => onUpdate('ratingBadgeBorderColor', e.target.value)}
            className="color-swatch"
          />
          <button
            className={`opt-btn${!config.ratingBadgeBorderColor ? ' opt-btn--active' : ''}`}
            onClick={() => onUpdate('ratingBadgeBorderColor', '')}
            aria-pressed={!config.ratingBadgeBorderColor}
            style={{ flex: 1 }}
          >
            {t('Per style')}
          </button>
        </div>
        <span className="hint" style={{ marginTop: 'var(--sp-1)' }}>
          {t('Traces the capsule itself, so it reads as a defined chip.')}
        </span>
      </div>
      <ToggleField id={`${uid}-badge-border-tint`} label={t("Outline in each rating site's colour")}
        hint={t("Draws every badge's outline in that site's own colour. On the Tile style this gives the classic outlined chip; on Glass it's a floating coloured ring.")}
        checked={config.ratingBadgeBorderSourceTint}
        onChange={() => onUpdate('ratingBadgeBorderSourceTint', !config.ratingBadgeBorderSourceTint)} />
      <ToggleField id={`${uid}-badge-border-glow`} label={t('Bloom the badge outline')}
        hint={t('Fades the outline outward instead of a hard edge, so a source-tinted border reads as a halo around the badge.')}
        checked={config.ratingBadgeBorderGlow}
        onChange={() => onUpdate('ratingBadgeBorderGlow', !config.ratingBadgeBorderGlow)} />
      {config.ratingBadgeBorderGlow && (
        <NumField id={`${uid}-badge-border-glow-strength`} label={t('Bloom strength (%)')}
          value={config.ratingBadgeBorderGlowStrength}
          onChange={v => onUpdate('ratingBadgeBorderGlowStrength', v)}
          min={5} max={100} step={5} placeholder={t('default')}
          hint={t('How far the bloom reaches and how strongly it reads. Blank keeps the default.')} />
      )}
      <NumField id={`${uid}-badge-border-op`} label={t('Badge outline opacity (%)')} value={config.ratingBadgeBorderOpacity}
        onChange={v => onUpdate('ratingBadgeBorderOpacity', v)} min={5} max={100} step={5} placeholder={t('solid')} />
      <StyleGrid
        id={`${uid}-badge-border-mode-label`}
        label={t('Badge border')}
        options={GENRE_BORDER_OPTIONS}
        value={genreBorderMode(config.ratingBadgeBorderWidth)}
        onChange={v => onUpdate('ratingBadgeBorderWidth', v === 'off' ? -1 : v === 'hairline' ? 0 : 2)}
      />
      {genreBorderMode(config.ratingBadgeBorderWidth) === 'custom' && (
        <NumField id={`${uid}-badge-border-w`} label={t('Badge border width (px)')} value={config.ratingBadgeBorderWidth}
          onChange={v => onUpdate('ratingBadgeBorderWidth', v)} min={1} max={6} zeroIsDefault={false} />
      )}
      <NumField id={`${uid}-badge-bg-op`} label={t('Badge background opacity (%)')} value={config.ratingBadgeBackgroundOpacity}
        onChange={v => onUpdate('ratingBadgeBackgroundOpacity', v)} min={5} max={100} step={5} placeholder={t('per style')}
        hint={t('How much artwork shows through the badge body. Blank keeps what the style and theme picked.')} />
      <ProviderOverrides uid={uid} config={config} onUpdate={onUpdate} />
      <ProviderIcons uid={uid} config={config} onUpdate={onUpdate} />
      <ProviderWeights uid={uid} config={config} onUpdate={onUpdate} />
    </FineGroup>
  );
}

/** The value/fill sources a ring can read, beyond the individual providers. */
export const RING_SOURCE_OPTIONS = [
  { id: 'overall',           label: msg('Overall average') },
  { id: 'critics',           label: msg('Critics average') },
  { id: 'audience',          label: msg('Audience average') },
  { id: 'priority-critics',  label: msg('Top critic') },
  { id: 'priority-audience', label: msg('Top audience') },
  { id: 'highest',           label: msg('Highest score') },
] as const;

function RingSourceSelect({
  id, label, value, onChange,
}: { id: string; label: string; value: string; onChange: (v: string) => void }) {
  const t = useT();
  return (
    <div className="field">
      <label className="label" htmlFor={id}>{label}</label>
      <select id={id} className="select" value={value} onChange={e => onChange(e.target.value)} style={{ maxWidth: '12rem' }}>
        {RING_SOURCE_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
        {RATING_OPTIONS.map(o => <option key={o.id} value={o.id}>{o.label}</option>)}
      </select>
    </div>
  );
}

const sourceLabel = (id: string) => RATING_OPTIONS.find(o => o.id === id)?.label ?? id;

/**
 * PriorityList orders the sources a "top critic" / "top audience" ring walks:
 * the first one this title actually has a score for is the one shown. The list
 * starts on the built-in order and only stores an order of its own once it is
 * rearranged, so leaving it alone keeps whatever the default becomes.
 */
function PriorityList({
  label, hint, order, fallback, onChange,
}: {
  label: string; hint: string; order: string[]; fallback: string[];
  onChange: (next: string[]) => void;
}) {
  const t = useT();
  const effective = order.length > 0 ? order : fallback;
  const swap = (i: number, j: number) => {
    if (j < 0 || j >= effective.length) return;
    const next = [...effective];
    [next[i], next[j]] = [next[j], next[i]];
    onChange(next);
  };

  return (
    <div className="field" role="group" aria-label={label}>
      <span className="label">{label}</span>
      <span className="hint" style={{ marginTop: 0, marginBottom: 'var(--sp-1)' }}>{hint}</span>
      <ol className="priority-list">
        {effective.map((id, i) => (
          <li key={id} className="priority-row">
            <span className="priority-rank" aria-hidden>{i + 1}</span>
            <span className="priority-name">{sourceLabel(id)}</span>
            <button
              className="opt-btn priority-move"
              onClick={() => swap(i, i - 1)}
              disabled={i === 0}
              aria-label={t('Move {label} up', { label: sourceLabel(id) })}
            >
              ↑
            </button>
            <button
              className="opt-btn priority-move"
              onClick={() => swap(i, i + 1)}
              disabled={i === effective.length - 1}
              aria-label={t('Move {label} down', { label: sourceLabel(id) })}
            >
              ↓
            </button>
          </li>
        ))}
      </ol>
      <button
        className={`opt-btn${order.length === 0 ? ' opt-btn--active' : ''}`}
        onClick={() => onChange([])}
        aria-pressed={order.length === 0}
        style={{ marginTop: 'var(--sp-1)' }}
      >
        {t('Default order')}
      </button>
    </div>
  );
}

export function RatingRingFine({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  const isRing = !config.ringShape || config.ringShape === 'ring';
  return (
    <FineGroup label={t('Rating ring')}>
      <NumField id={`${uid}-ring-scale`} label={t('Ring size (%)')} value={config.ringScale}
        onChange={v => onUpdate('ringScale', v)} min={70} max={250} step={5}
        hint={t('Size of the ring and the number inside it. Blank keeps the default.')} />
      <StyleGrid
        id={`${uid}-ring-shape-label`}
        label={t('Shape')}
        options={RING_SHAPE_OPTIONS}
        value={config.ringShape || 'ring'}
        onChange={v => onUpdate('ringShape', v)}
      />
      {isRing && <StyleGrid
        id={`${uid}-ring-center-mode-label`}
        label={t('Center disc')}
        options={RING_CENTER_OPTIONS}
        value={ringCenterMode(config.ringCenterOpacity)}
        onChange={v => onUpdate('ringCenterOpacity', v === 'invisible' ? -1 : v === 'default' ? 0 : 50)}
      />}
      {isRing && ringCenterMode(config.ringCenterOpacity) === 'custom' && (
        <NumField id={`${uid}-ring-center-op`} label={t('Center opacity (%)')} value={config.ringCenterOpacity}
          onChange={v => onUpdate('ringCenterOpacity', v)} min={5} max={100} step={5} zeroIsDefault={false}
          hint={t("Opacity of the disc behind the ring's number.")} />
      )}
      <div className="numfield-pair">
        <NumField id={`${uid}-ring-ox`} label={t('Offset X (px)')} value={config.ringOffsetX}
          onChange={v => onUpdate('ringOffsetX', v)} min={-1200} max={1200} zeroIsDefault={false} />
        <NumField id={`${uid}-ring-oy`} label={t('Offset Y (px)')} value={config.ringOffsetY}
          onChange={v => onUpdate('ringOffsetY', v)} min={-1200} max={1200} zeroIsDefault={false} />
      </div>
      <RingSourceSelect id={`${uid}-ring-value-src`} label={t('Value source')}
        value={config.ringValueSource} onChange={v => onUpdate('ringValueSource', v)} />
      <RingSourceSelect id={`${uid}-ring-prog-src`} label={t('Fill source')}
        value={config.ringProgressSource} onChange={v => onUpdate('ringProgressSource', v)} />
      <ToggleField id={`${uid}-ring-per-source`} label={t('One ring per source')}
        checked={config.ringPerSource}
        onChange={v => onUpdate('ringPerSource', v)}
        hint={t("A ring for each selected rating source, coloured by its own score, with the source's logo.")} />
      {config.ringPerSource && (
        <div className="field">
          <label className="label" htmlFor={`${uid}-ring-logo-pos`}>{t('Logo position')}</label>
          <select id={`${uid}-ring-logo-pos`} className="select" value={config.ringLogoPosition}
            onChange={e => onUpdate('ringLogoPosition', e.target.value as 'below' | 'above')} style={{ maxWidth: '12rem' }}>
            <option value="below">{t('Below the ring')}</option>
            <option value="above">{t('Above the ring')}</option>
          </select>
        </div>
      )}
      {isRing && <ToggleField id={`${uid}-ring-glow`} label={t('Glow')}
        checked={config.ringGlow}
        onChange={v => onUpdate('ringGlow', v)}
        hint={t('Soft halo around the progress arc.')} />}
      <details className="adv-details">
        <summary>
          {t('Top critic / top audience order')}
        </summary>
        <div className="cfg-fields" style={{ marginTop: 'var(--sp-2)' }}>
          <PriorityList
            label={t('Critics')}
            hint={t('Used by the Top critic source.')}
            order={config.ringCriticsPriority}
            fallback={DEFAULT_CRITICS_PRIORITY}
            onChange={v => onUpdate('ringCriticsPriority', v)}
          />
          <PriorityList
            label={t('Audience')}
            hint={t('Used by the Top audience source.')}
            order={config.ringAudiencePriority}
            fallback={DEFAULT_AUDIENCE_PRIORITY}
            onChange={v => onUpdate('ringAudiencePriority', v)}
          />
        </div>
      </details>
    </FineGroup>
  );
}

// ── Display groups ────────────────────────────────────────────────────────────

export function QualityFine({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  return (
    <FineGroup label={t('Quality badges')}>
      <PosSelect id={`${uid}-quality-pos`} label={t('Position')} value={config.qualityBadgesPos}
        onChange={v => onUpdate('qualityBadgesPos', v)} />
      <NumField id={`${uid}-quality-scale`} label={t('Scale (%)')} value={config.qualityBadgeScale}
        onChange={v => onUpdate('qualityBadgeScale', v)} min={70} max={400} step={5} />
      <NumField id={`${uid}-quality-max`} label={t('Max badges')} value={config.qualityBadgesMax}
        onChange={v => onUpdate('qualityBadgesMax', v)} min={0} max={12} placeholder={t('all')}
        hint={t('0 shows every badge you selected.')} />
      <div className="numfield-pair">
        <NumField id={`${uid}-quality-ox`} label={t('Offset X')} value={config.qualityBadgeOffsetX}
          onChange={v => onUpdate('qualityBadgeOffsetX', v)} min={-1200} max={1200} zeroIsDefault={false} />
        <NumField id={`${uid}-quality-oy`} label={t('Offset Y')} value={config.qualityBadgeOffsetY}
          onChange={v => onUpdate('qualityBadgeOffsetY', v)} min={-1200} max={1200} zeroIsDefault={false} />
      </div>
      <StyleGrid
        id={`${uid}-quality-style-label`}
        label={t('Style')}
        options={QUALITY_STYLE_OPTIONS}
        value={config.qualityBadgesStyle}
        onChange={v => onUpdate('qualityBadgesStyle', v)}
      />
      <ColorField id={`${uid}-quality-tile-color`}
        label={config.qualityBadgesStyle === 'tile' ? t('Tile color') : t('Accent color')}
        value={config.qualityBadgesTileAccentColor}
        onChange={v => onUpdate('qualityBadgesTileAccentColor', v)}
        fallback="#3355ff" resetLabel={t('Default')}
      />
    </FineGroup>
  );
}

export function GenreFine({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  return (
    <FineGroup label={t('Genre badge')}>
      <StyleGrid
        id={`${uid}-genre-mode-label`}
        label={t('Display')}
        options={GENRE_MODE_OPTIONS}
        value={config.genreBadgeMode}
        onChange={v => onUpdate('genreBadgeMode', v)}
        hint={config.genreBadgeMode === 'default'
          ? t('Lists up to three genre names.')
          : t('Shows a glyph for the title’s main genre. The Clean and Tile styles stay text-only.')}
      />
      <div className="field">
        <label className="label" htmlFor={`${uid}-anime-grouping`}>{t('Anime')}</label>
        <select
          id={`${uid}-anime-grouping`}
          className="select"
          value={config.genreBadgeAnimeGrouping}
          onChange={e => onUpdate('genreBadgeAnimeGrouping', e.target.value)}
        >
          {ANIME_GROUPING_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
        </select>
        <p className="hint">
          {tOr(t, ANIME_GROUPING_OPTIONS.find(o => o.id === config.genreBadgeAnimeGrouping)?.desc)}
        </p>
      </div>
      <StyleGrid
        id={`${uid}-genre-style-label`}
        label={t('Style')}
        options={GENRE_STYLE_OPTIONS}
        value={config.genreBadgeStyle}
        onChange={v => onUpdate('genreBadgeStyle', v)}
      />
      <FontSelect id={`${uid}-genre-font`} label={t('Genre badge font')}
        value={config.genreBadgeFont}
        onChange={v => onUpdate('genreBadgeFont', v)} />
      {config.genreBadgeStyle !== 'plain' && (
        <ColorField id={`${uid}-genre-tile-color`}
          label={config.genreBadgeStyle === 'tile' ? t('Tile colour') : t('Border/accent colour')}
          value={config.genreBadgeTileAccentColor}
          onChange={v => onUpdate('genreBadgeTileAccentColor', v)}
          fallback="#3355ff" resetLabel={t('Auto')} />
      )}
      <div className="field">
        <label className="label" htmlFor={`${uid}-genre-accent`}>{t('Accent stripe')}</label>
        <select
          id={`${uid}-genre-accent`}
          className="select"
          value={config.genreBadgeAccent}
          onChange={e => onUpdate('genreBadgeAccent', e.target.value)}
        >
          {GENRE_ACCENT_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
        </select>
        <p className="hint">
          {tOr(t, GENRE_ACCENT_OPTIONS.find(o => o.id === config.genreBadgeAccent)?.desc)}
        </p>
      </div>
      <div className="field">
        <label className="label" htmlFor={`${uid}-genre-label`}>{t('Label')}</label>
        <select
          id={`${uid}-genre-label`}
          className="select"
          value={config.genreBadgeLabel}
          onChange={e => onUpdate('genreBadgeLabel', e.target.value)}
        >
          {GENRE_LABEL_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
        </select>
        <p className="hint">
          {tOr(t, GENRE_LABEL_OPTIONS.find(o => o.id === config.genreBadgeLabel)?.desc)}
        </p>
      </div>
      <StyleGrid
        id={`${uid}-genre-case-label`}
        label={t('Case')}
        options={GENRE_CASE_OPTIONS}
        value={config.genreBadgeCase || 'default'}
        onChange={v => onUpdate('genreBadgeCase', v === 'default' ? '' : v)}
        hint={tOr(t, GENRE_CASE_OPTIONS.find(o => o.id === (config.genreBadgeCase || 'default'))?.desc)}
      />
      <ToggleField id={`${uid}-genre-short`} label={t('Short genre names')}
        checked={config.genreBadgeShortNames}
        onChange={v => onUpdate('genreBadgeShortNames', v)}
        hint={t("Science Fiction reads Sci-Fi, Action & Adventure reads Action. Off keeps the source's own spelling.")} />
      <StyleGrid
        id={`${uid}-genre-count-label`}
        label={t('How many genres')}
        options={GENRE_COUNT_OPTIONS}
        value={config.genreBadgeMaxGenres ? String(config.genreBadgeMaxGenres) : 'default'}
        onChange={v => onUpdate('genreBadgeMaxGenres', v === 'default' ? 0 : Number(v))}
        columns={4}
        hint={tOr(t, GENRE_COUNT_OPTIONS.find(o => o.id === (config.genreBadgeMaxGenres ? String(config.genreBadgeMaxGenres) : 'default'))?.desc)}
      />
      <NumField id={`${uid}-genre-scale`} label={t('Scale (%)')} value={config.genreBadgeScale}
        onChange={v => onUpdate('genreBadgeScale', v)} min={70} max={300} step={5} />
      <div className="numfield-pair">
        <NumField id={`${uid}-genre-ox`} label={t('Offset X')} value={config.genreBadgeOffsetX}
          onChange={v => onUpdate('genreBadgeOffsetX', v)} min={-1200} max={1200} zeroIsDefault={false} />
        <NumField id={`${uid}-genre-oy`} label={t('Offset Y')} value={config.genreBadgeOffsetY}
          onChange={v => onUpdate('genreBadgeOffsetY', v)} min={-1200} max={1200} zeroIsDefault={false} />
      </div>
      <NumField id={`${uid}-genre-op`} label={t('Background opacity (%)')} value={config.genreBadgeBackgroundOpacity}
        onChange={v => onUpdate('genreBadgeBackgroundOpacity', v)} min={5} max={100} step={5} />
      <StyleGrid
        id={`${uid}-genre-border-mode-label`}
        label={t('Border')}
        options={GENRE_BORDER_OPTIONS}
        value={genreBorderMode(config.genreBadgeBorderWidth)}
        onChange={v => onUpdate('genreBadgeBorderWidth', v === 'off' ? -1 : v === 'hairline' ? 0 : 2)}
      />
      {genreBorderMode(config.genreBadgeBorderWidth) === 'custom' && (
        <NumField id={`${uid}-genre-border`} label={t('Border width (px)')} value={config.genreBadgeBorderWidth}
          onChange={v => onUpdate('genreBadgeBorderWidth', v)} min={1} max={6} zeroIsDefault={false} />
      )}
      <div style={{ display: 'flex', gap: 'var(--sp-3)', flexWrap: 'wrap' }}>
        <ColorField id={`${uid}-genre-label-color`} label={t('Label colour')} value={config.genreBadgeLabelColor}
          onChange={v => onUpdate('genreBadgeLabelColor', v)} fallback="#ffffff" resetLabel={t('By genre')} />
        <ColorField id={`${uid}-genre-border-color`} label={t('Border colour')} value={config.genreBadgeBorderColor}
          onChange={v => onUpdate('genreBadgeBorderColor', v)} fallback="#ffffff" resetLabel={t('Per style')} />
      </div>
      <ToggleField id={`${uid}-genre-border-tint`} label={t("Outline in the genre's colour")}
        hint={t("Draws the border in the family's own colour, so the outline reads by genre while the label stays where you put it.")}
        checked={config.genreBadgeBorderSourceTint}
        onChange={() => onUpdate('genreBadgeBorderSourceTint', !config.genreBadgeBorderSourceTint)} />
      <NumField id={`${uid}-genre-border-op`} label={t('Border opacity (%)')} value={config.genreBadgeBorderOpacity}
        onChange={v => onUpdate('genreBadgeBorderOpacity', v)} min={5} max={100} step={5} placeholder={t('per style')} />
      <p className="hint">
        {t('The label and the border take their colour separately. Blank leaves each following the genre family, which is what one shared accent used to do.')}
      </p>
      <GenreFamilyColors uid={uid} config={config} onUpdate={onUpdate} />
    </FineGroup>
  );
}

/**
 * GenreFamilyColors lets a family be drawn in a chosen colour instead of its
 * built-in accent. The families come from the renderer, so a swatch cannot
 * disagree with what a poster draws.
 *
 * Only families that have been given a colour get a row; the rest are reached
 * through the picker. Clearing one removes the entry rather than writing the
 * built-in value, so it goes back to following the default.
 */
function GenreFamilyColors({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  const [families, setFamilies] = useState<GenreFamily[]>([]);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let live = true;
    fetchGenreFamilies()
      .then(f => { if (live) setFamilies(f); })
      .catch(() => { if (live) setFailed(true); });
    return () => { live = false; };
  }, []);

  const set = (id: string, hex: string) => {
    onUpdate('genreFamilyColors', { ...config.genreFamilyColors, [id]: hex });
  };
  const clear = (id: string) => {
    const next = { ...config.genreFamilyColors };
    delete next[id];
    onUpdate('genreFamilyColors', next);
  };

  const chosen = families.filter(f => config.genreFamilyColors[f.id] !== undefined);
  const rest = families.filter(f => config.genreFamilyColors[f.id] === undefined);

  return (
    <details className="adv-details">
      <summary>{t('Genre family colours')}</summary>
      <div className="cfg-fields" style={{ marginTop: 'var(--sp-2)' }}>
        <p className="hint" style={{ marginTop: 0 }}>
          {t('Give a family its own colour. Families left alone follow the built-in palette, and keep following it if that palette changes.')}
        </p>
        {failed && (
          <p className="hint" role="status">
            {t('The family list could not be loaded, so there is nothing to pick from. Any colours already set are still in the config.')}
          </p>
        )}
        {chosen.map(f => (
          <div className="field" key={f.id}>
            <label className="label" htmlFor={`${uid}-genrefam-${f.id}`} style={{ textTransform: 'uppercase' }}>{f.label}</label>
            <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--sp-2)' }}>
              <input
                id={`${uid}-genrefam-${f.id}`}
                type="color"
                value={config.genreFamilyColors[f.id] || f.accent}
                onChange={e => set(f.id, e.target.value)}
                className="color-swatch"
              />
              <button
                type="button"
                className="opt-btn"
                onClick={() => clear(f.id)}
                style={{ flex: 1 }}
              >
                {t('Built-in default')}
              </button>
            </div>
          </div>
        ))}
        {rest.length > 0 && (
          <div className="field">
            <label className="label" htmlFor={`${uid}-genrefam-add`}>{t('Add a family')}</label>
            <select
              id={`${uid}-genrefam-add`}
              className="select"
              style={{ maxWidth: '12rem' }}
              value=""
              onChange={e => { const f = rest.find(x => x.id === e.target.value); if (f) set(f.id, f.accent); }}
            >
              <option value="">{t('Choose a family…')}</option>
              {rest.map(f => <option key={f.id} value={f.id}>{f.label.toUpperCase()}</option>)}
            </select>
          </div>
        )}
      </div>
    </details>
  );
}

/**
 * Outline controls that cross badge families: the plain-style text outline, the
 * score pill's accent width, and the rating logo trace. They are rendered
 * outside any badge's own toggle, since each reaches badges other than the one
 * it would otherwise sit under.
 */
export function OutlineFine({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  return (
    <FineGroup label={t('Outlines')}>
      <div className="field">
        <label className="label" htmlFor={`${uid}-plain-outline`}>{t('Plain-style outline')}</label>
        <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--sp-2)' }}>
          <input
            id={`${uid}-plain-outline`}
            type="color"
            value={config.noBackgroundBadgeOutlineColor || '#000000'}
            onChange={e => onUpdate('noBackgroundBadgeOutlineColor', e.target.value)}
            className="color-swatch"
          />
          <button
            className={`opt-btn${!config.noBackgroundBadgeOutlineColor ? ' opt-btn--active' : ''}`}
            onClick={() => onUpdate('noBackgroundBadgeOutlineColor', '')}
            aria-pressed={!config.noBackgroundBadgeOutlineColor}
            style={{ flex: 1 }}
          >
            {t('Default shadow')}
          </button>
        </div>
        <span className="hint" style={{ marginTop: 'var(--sp-1)' }}>
          {t('Text outline for background-less (plain) badges — genre, age rating, release status, top rated, trending, and the rating badges themselves.')}
        </span>
      </div>
      <NumField id={`${uid}-plain-outline-w`} label={t('Outline width (px)')} value={config.noBackgroundBadgeOutlineWidth}
        onChange={v => onUpdate('noBackgroundBadgeOutlineWidth', v)} min={0} max={6} placeholder={t('default')} />
      <ToggleField id={`${uid}-plain-outline-glow`} label={t('Soften the outline into a glow')}
        hint={t('Fades the outline outward instead of a hard edge. Applies to every plain-style badge and no-background rating badges.')}
        checked={config.noBackgroundBadgeOutlineGlow}
        onChange={() => onUpdate('noBackgroundBadgeOutlineGlow', !config.noBackgroundBadgeOutlineGlow)} />
      <NumField id={`${uid}-outline-frost`} label={t('Frosted glass (%)')} value={config.badgeFrost}
        onChange={v => onUpdate('badgeFrost', v)} min={1} max={100} step={1} placeholder={t('off')}
        hint={t('Blurs the artwork behind every badge. Blank leaves the artwork sharp.')} />
      <NumField id={`${uid}-accent-width`} label={t('Accent outline width (px)')} value={config.aggregateAccentWidth}
        onChange={v => onUpdate('aggregateAccentWidth', v)} min={1} max={8} placeholder="2"
        hint={t("Thickness of the score pill's accent outline.")} />
      <div className="field">
        <label className="label" htmlFor={`${uid}-icon-outline`}>{t('Logo outline')}</label>
        <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--sp-2)' }}>
          <input
            id={`${uid}-icon-outline`}
            type="color"
            value={config.iconOutlineColor || '#000000'}
            onChange={e => onUpdate('iconOutlineColor', e.target.value)}
            className="color-swatch"
          />
          <button
            className={`opt-btn${!config.iconOutlineColor ? ' opt-btn--active' : ''}`}
            onClick={() => onUpdate('iconOutlineColor', '')}
            aria-pressed={!config.iconOutlineColor}
            style={{ flex: 1 }}
          >
            {t('None')}
          </button>
        </div>
        <span className="hint" style={{ marginTop: 'var(--sp-1)' }}>
          {t('Traces each rating logo, for artwork it would blend into.')}
        </span>
      </div>
      <NumField id={`${uid}-icon-outline-w`} label={t('Logo outline width (px)')} value={config.iconOutlineWidth}
        onChange={v => onUpdate('iconOutlineWidth', v)} min={0} max={6} placeholder={t('none')} />
    </FineGroup>
  );
}

/**
 * Colour controls for the score pills and the aggregate bar. These used to live
 * inside the Aggregate bar group, which is only rendered once that bar is
 * switched on, so every colour setting for the pill presentations was unreachable
 * without enabling a bar the user did not want drawn.
 */
export function ScoreColourFine({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  return (
    <FineGroup label={t('Score colours')}>
      <StyleGrid
        id={`${uid}-agg-accent-mode-label`}
        label={t('Accent source')}
        options={AGGREGATE_ACCENT_MODE_OPTIONS}
        value={config.aggregateAccentMode || 'default'}
        onChange={v => onUpdate('aggregateAccentMode', v === 'default' ? '' : v)}
        columns={2}
        hint={t("Applies to the score pills and the aggregate bar. Genre colours by the title's genre; Source colours by the chosen rating source.")}
      />
      <div className="field">
        <label className="label" htmlFor={`${uid}-agg-pill-icon`}>{t('Pill icon')}</label>
        <select
          id={`${uid}-agg-pill-icon`}
          className="select"
          value={config.aggregatePillIcon}
          onChange={e => onUpdate('aggregatePillIcon', e.target.value)}
          style={{ maxWidth: '12rem' }}
        >
          <option value="">{t('None')}</option>
          {RATING_OPTIONS.map(o => <option key={o.id} value={o.id}>{o.label}</option>)}
        </select>
        <p className="hint">{t('A rating mark drawn inside the single-score minimal and average pills.')}</p>
      </div>
      <ToggleField id={`${uid}-agg-dual-icons`} label={t('Dual icons')}
        checked={config.aggregateDualIcons}
        onChange={v => onUpdate('aggregateDualIcons', v)}
        hint={t('Mark the dual critics and audience pills with their glyphs instead of text labels.')} />
      {config.aggregateAccentMode === 'custom' && (
        <div className="field">
          <label className="label" htmlFor={`${uid}-agg-color`}>{t('Accent color')}</label>
          <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--sp-2)' }}>
            <input
              id={`${uid}-agg-color`}
              type="color"
              value={config.aggregateAccentColor || '#3355ff'}
              onChange={e => onUpdate('aggregateAccentColor', e.target.value)}
              className="color-swatch"
            />
            <button
              className={`opt-btn${!config.aggregateAccentColor ? ' opt-btn--active' : ''}`}
              onClick={() => onUpdate('aggregateAccentColor', '')}
              aria-pressed={!config.aggregateAccentColor}
              style={{ flex: 1 }}
            >
              {t('Auto (score-based)')}
            </button>
          </div>
        </div>
      )}
      {config.aggregateAccentMode === 'custom' && (
        <div style={{ display: 'flex', gap: 'var(--sp-3)', flexWrap: 'wrap' }}>
          <ColorField id={`${uid}-agg-critics-accent`} label={t('Critics accent')} value={config.aggregateCriticsAccentColor}
            onChange={v => onUpdate('aggregateCriticsAccentColor', v)} fallback="#22c55e" resetLabel={t('Shared')} />
          <ColorField id={`${uid}-agg-audience-accent`} label={t('Audience accent')} value={config.aggregateAudienceAccentColor}
            onChange={v => onUpdate('aggregateAudienceAccentColor', v)} fallback="#38bdf8" resetLabel={t('Shared')} />
        </div>
      )}
      {/* The same question the group asks. The ring reads the stops directly —
          ratingRingFillColor takes AggregateDynamicStops and never looks at the
          accent mode — so gating the field on that mode left a ring-only user
          setting a control for the aggregate pill to reach one for the ring. */}
      {(config.aggregateAccentMode === 'dynamic' || scoreStopsHaveAReader(config)) && (
        <ScoreStopsField
          uid={uid}
          value={config.aggregateDynamicStops}
          onChange={v => onUpdate('aggregateDynamicStops', v)}
        />
      )}
      <details className="adv-details">
        <summary>{t('Score value colours')}</summary>
        <div className="cfg-fields" style={{ marginTop: 'var(--sp-2)' }}>
          <div style={{ display: 'flex', gap: 'var(--sp-3)', flexWrap: 'wrap' }}>
            <ColorField id={`${uid}-agg-value`} label={t('Value')} value={config.aggregateValueColor}
              onChange={v => onUpdate('aggregateValueColor', v)} fallback="#ffffff" resetLabel={t('White')} />
            <ColorField id={`${uid}-agg-critics-value`} label={t('Critics value')} value={config.aggregateCriticsValueColor}
              onChange={v => onUpdate('aggregateCriticsValueColor', v)} fallback="#ffffff" resetLabel={t('Shared')} />
            <ColorField id={`${uid}-agg-audience-value`} label={t('Audience value')} value={config.aggregateAudienceValueColor}
              onChange={v => onUpdate('aggregateAudienceValueColor', v)} fallback="#ffffff" resetLabel={t('Shared')} />
          </div>
          <ToggleField id={`${uid}-agg-fill`} label={t('Fill by score')}
            checked={config.aggregateFillByScore}
            onChange={v => onUpdate('aggregateFillByScore', v)}
            hint={t('Colour the whole pill with the accent instead of only the rail. With Accent source set to Dynamic this tints the badge by the score.')} />
          <NumField id={`${uid}-agg-body-tint`} label={t('Body tint (%)')}
            value={config.aggregatePillBodyTint}
            onChange={v => onUpdate('aggregatePillBodyTint', v)}
            min={0} max={100} step={5} zeroIsDefault={true}
            hint={t('Blends the accent into the dark body short of the full fill: a dark-accent capsule that keeps a bright rail. 0 keeps the body dark. Ignored when Fill by score is on.')} />
          <ToggleField id={`${uid}-agg-rail`} label={t('Accent rail')}
            checked={config.aggregateAccentBarVisible}
            onChange={v => onUpdate('aggregateAccentBarVisible', v)}
            hint={t('The colour block behind a critics or audience label. On a presentation with no labels it marks the pill instead.')} />
          <NumField id={`${uid}-agg-rail-offset`} label={t('Rail offset (px)')} value={config.aggregateAccentBarOffset}
            onChange={v => onUpdate('aggregateAccentBarOffset', v)} min={-40} max={40} zeroIsDefault={false} />
          {LABELLESS_PRESENTATIONS.includes(config.ratingPresentation) && (
            <StyleGrid
              id={`${uid}-agg-accent-shape-label`}
              label={t('Accent shape')}
              options={ACCENT_SHAPE_OPTIONS}
              value={config.aggregateAccentShape}
              onChange={v => onUpdate('aggregateAccentShape', v)}
              columns={2}
              hint={tOr(t, ACCENT_SHAPE_OPTIONS.find(o => o.id === config.aggregateAccentShape)?.desc)}
            />
          )}
        </div>
      </details>
    </FineGroup>
  );
}

export function AggregateFine({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  return (
    <FineGroup label={t('Aggregate bar')}>
      <div className="field">
        <label className="label" htmlFor={`${uid}-agg-source`}>{t('Rating source')}</label>
        <select id={`${uid}-agg-source`} className="select" value={config.aggregateRatingSource}
          onChange={e => onUpdate('aggregateRatingSource', e.target.value)} style={{ maxWidth: '12rem' }}>
          {AGGREGATE_SOURCE_OPTIONS.map(o => <option key={o.id} value={o.id}>{t(o.label)}</option>)}
        </select>
      </div>
      <StyleGrid
        id={`${uid}-scorebar-style-label`}
        label={t('Bar style')}
        options={SCOREBAR_STYLE_OPTIONS}
        value={config.scorebarStyle}
        onChange={v => onUpdate('scorebarStyle', v)}
      />
      <NumField id={`${uid}-agg-offset`} label={t('Bar offset (px)')} value={config.aggregateBarOffset}
        onChange={v => onUpdate('aggregateBarOffset', v)} min={-1200} max={1200} zeroIsDefault={false}
        hint={t('Nudge the bar inward from its edge, in pixels of a normal-size render. The value is a share of the poster, so it lands in the same place at every size. Past the height of the image the bar leaves it entirely.')} />
      <NumField id={`${uid}-agg-scale`} label={t('Bar thickness (%)')} value={config.aggregateBarScale}
        onChange={v => onUpdate('aggregateBarScale', v)} min={25} max={400} zeroIsDefault
        hint={t('Height of the bar as a percent of its default. Blank or 0 leaves it at 100.')} />
      <details className="adv-details">
        <summary>{t('Scorebar bands (when accent is auto)')}</summary>
        <div className="cfg-fields" style={{ marginTop: 'var(--sp-2)' }}>
          <div style={{ display: 'flex', gap: 'var(--sp-3)', flexWrap: 'wrap' }}>
            <ColorField id={`${uid}-sb-low`} label={t('Low')} value={config.scorebarLowColor} onChange={v => onUpdate('scorebarLowColor', v)} fallback="#c0392b" resetLabel={t('Auto')} />
            <ColorField id={`${uid}-sb-mid`} label={t('Mid')} value={config.scorebarMidColor} onChange={v => onUpdate('scorebarMidColor', v)} fallback="#e67e22" resetLabel={t('Auto')} />
            <ColorField id={`${uid}-sb-high`} label={t('High')} value={config.scorebarHighColor} onChange={v => onUpdate('scorebarHighColor', v)} fallback="#27ae60" resetLabel={t('Auto')} />
          </div>
          <div className="numfield-pair">
            <NumField id={`${uid}-sb-lowt`} label={t('Low threshold')} value={config.scorebarLowThreshold} onChange={v => onUpdate('scorebarLowThreshold', v)} min={0} max={10} step={0.5} placeholder="5" />
            <NumField id={`${uid}-sb-hight`} label={t('High threshold')} value={config.scorebarHighThreshold} onChange={v => onUpdate('scorebarHighThreshold', v)} min={0} max={10} step={0.5} placeholder="8" />
          </div>
        </div>
      </details>
    </FineGroup>
  );
}

// NumericConfigKey is a config key whose value is a number, so a shared scale or
// offset control can bind to it without losing type safety.
type NumericConfigKey = { [K in keyof ConfigState]: ConfigState[K] extends number ? K : never }[keyof ConfigState];

// ScaleOffsetFields renders the Scale/Offset X/Offset Y trio a corner badge
// carries, so every badge exposes the same controls rather than each rolling its
// own.
export function ScaleOffsetFields({ uid, config, onUpdate, scaleKey, offXKey, offYKey }: {
  uid: string;
  config: ConfigState;
  onUpdate: UpdateConfigFn;
  scaleKey: NumericConfigKey;
  offXKey: NumericConfigKey;
  offYKey: NumericConfigKey;
}) {
  const t = useT();
  return (
    <>
      <NumField id={`${uid}-${scaleKey}`} label={t('Scale (%)')} value={config[scaleKey]}
        onChange={v => onUpdate(scaleKey, v)} min={70} max={400} step={5}
        hint={t('70–400. Blank keeps the default size.')} />
      <NumField id={`${uid}-${offXKey}`} label={t('Offset X')} value={config[offXKey]}
        onChange={v => onUpdate(offXKey, v)} min={-1200} max={1200} zeroIsDefault={false} />
      <NumField id={`${uid}-${offYKey}`} label={t('Offset Y')} value={config[offYKey]}
        onChange={v => onUpdate(offYKey, v)} min={-1200} max={1200} zeroIsDefault={false} />
    </>
  );
}

export function ReleaseStatusFine({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  return (
    <FineGroup label={t('Release status badge')}>
      <StyleGrid
        id={`${uid}-release-style-label`}
        label={t('Style')}
        options={RELEASE_STATUS_STYLE_OPTIONS}
        value={config.releaseStatusBadgeStyle}
        onChange={v => onUpdate('releaseStatusBadgeStyle', v)}
        columns={3}
        hint={t('Accent keeps the coloured border that marks cinema and digital releases.')}
      />
      {config.releaseStatusBadgeStyle !== 'plain' && (
        <ColorField id={`${uid}-release-tile-color`}
          label={config.releaseStatusBadgeStyle === 'tile' ? t('Tile colour') : t('Border colour')}
          value={config.releaseStatusTileColor}
          onChange={v => onUpdate('releaseStatusTileColor', v)}
          fallback="#38bdf8" resetLabel={t('Auto')} />
      )}
      <FontSelect id={`${uid}-release-font`} label={t('Font')}
        value={config.releaseStatusFont}
        onChange={v => onUpdate('releaseStatusFont', v)} />
      <StyleGrid
        id={`${uid}-release-case-label`}
        label={t('Case')}
        options={RELEASE_CASE_OPTIONS}
        value={config.releaseStatusCase || 'default'}
        onChange={v => onUpdate('releaseStatusCase', v === 'default' ? '' : v)}
        hint={tOr(t, RELEASE_CASE_OPTIONS.find(o => o.id === (config.releaseStatusCase || 'default'))?.desc)}
      />
      <StyleGrid
        id={`${uid}-release-date-label`}
        label={t('Date format')}
        options={RELEASE_DATE_FORMAT_OPTIONS}
        value={config.releaseStatusDateFormat || 'default'}
        onChange={v => onUpdate('releaseStatusDateFormat', v === 'default' ? '' : v)}
        hint={t('How an upcoming release date reads.')}
      />
      <ColorField id={`${uid}-release-label-color`} label={t('Label colour')}
        value={config.releaseStatusLabelColor}
        onChange={v => onUpdate('releaseStatusLabelColor', v)}
        fallback="#38bdf8" resetLabel={t('By status')} />
      {config.releaseStatusBadgeStyle !== 'plain' && (
        <NumField id={`${uid}-release-op`} label={t('Background opacity (%)')} value={config.releaseStatusBackgroundOpacity}
          onChange={v => onUpdate('releaseStatusBackgroundOpacity', v)} min={5} max={100} step={5} />
      )}
      {config.releaseStatusBadgeStyle !== 'plain' && (
        <>
      <StyleGrid
            id={`${uid}-release-border-mode-label`}
            label={t('Border')}
            options={GENRE_BORDER_OPTIONS}
            value={genreBorderMode(config.releaseStatusBorderWidth)}
            onChange={v => onUpdate('releaseStatusBorderWidth', v === 'off' ? -1 : v === 'hairline' ? 0 : 2)}
          />
          {genreBorderMode(config.releaseStatusBorderWidth) === 'custom' && (
            <NumField id={`${uid}-release-border`} label={t('Border width (px)')} value={config.releaseStatusBorderWidth}
              onChange={v => onUpdate('releaseStatusBorderWidth', v)} min={1} max={6} zeroIsDefault={false} />
          )}
          {config.releaseStatusBorderWidth >= 0 && (
            <>
              <ColorField id={`${uid}-release-border-color`} label={t('Border colour')} value={config.releaseStatusBorderColor}
                onChange={v => onUpdate('releaseStatusBorderColor', v)} fallback="#38bdf8" resetLabel={t('By status')} />
              <NumField id={`${uid}-release-border-op`} label={t('Border opacity (%)')} value={config.releaseStatusBorderOpacity}
                onChange={v => onUpdate('releaseStatusBorderOpacity', v)} min={5} max={100} step={5} />
            </>
          )}
        </>
      )}
      <ToggleField id={`${uid}-release-hide-digital`} label={t('Hide once out at home')}
        checked={config.releaseStatusHideDigital}
        onChange={v => onUpdate('releaseStatusHideDigital', v)}
        hint={t('Show only In Cinemas and upcoming release dates. A title already out on digital or disc gets no badge.')} />
      <ToggleField id={`${uid}-release-prefer-disc`} label={t('Prefer disc')}
        checked={config.releaseStatusPreferDisc}
        onChange={v => onUpdate('releaseStatusPreferDisc', v)}
        hint={t('Show the disc release over digital: its date while it is ahead, then On Disc for 180 days.')} />
      <ScaleOffsetFields uid={uid} config={config} onUpdate={onUpdate}
        scaleKey="releaseStatusScale" offXKey="releaseStatusOffsetX" offYKey="releaseStatusOffsetY" />
    </FineGroup>
  );
}

/**
 * The title logo drawn over clean posters and backdrops. Its box and placement
 * were three constants in the renderer, so nothing a config said could reach
 * them. Position is the logo's centre, which keeps it still while the size
 * slider moves.
 */
export function TitleLogoFine({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  return (
    <FineGroup label={t('Title logo')}>
      <NumField id={`${uid}-logo-width`} label={t('Width (%)')} value={config.logoWidth}
        onChange={v => onUpdate('logoWidth', v)} min={10} max={100} step={5}
        hint={t('Share of the artwork width the logo may fill. Blank keeps the default.')} />
      <NumField id={`${uid}-logo-height`} label={t('Height (%)')} value={config.logoHeight}
        onChange={v => onUpdate('logoHeight', v)} min={5} max={60} step={5}
        hint={t('Its aspect ratio is kept, so the logo fits inside the box and never stretches.')} />
      <NumField id={`${uid}-logo-pos`} label={t('Position (%)')} value={config.logoPos}
        onChange={v => onUpdate('logoPos', v)} min={1} max={100} step={1}
        hint={t('How far down the artwork the logo sits. Blank keeps the default.')} />
      <StyleGrid id={`${uid}-logo-shadow-style`} label={t('Shadow style')}
        options={LOGO_SHADOW_STYLE_OPTIONS} value={config.logoShadowStyle}
        onChange={v => onUpdate('logoShadowStyle', v)}
        hint={t('Shadow is a soft drop shadow, Extrude a solid 3D stack behind the letters, Gel a raised edge with a lit highlight.')} />
      <NumField id={`${uid}-logo-scrim-size`} label={t('Shadow spread (%)')} value={config.logoScrimSize}
        onChange={v => onUpdate('logoScrimSize', v)} min={0} max={200} step={10}
        hint={t("How far the shadow reaches past the logo, as a share of the logo's height.")} />
      <NumField id={`${uid}-logo-scrim-opacity`} label={t('Shadow strength (%)')} value={config.logoScrimOpacity}
        onChange={v => onUpdate('logoScrimOpacity', v)} min={0} max={100} step={5}
        hint={t('How dark the shadow gets at its strongest. Lower it on pale artwork, raise it when the logo is hard to read.')} />
      <NumField id={`${uid}-logo-shadow-x`} label={t('Shadow offset X (px)')} value={config.logoShadowOffsetX}
        onChange={v => onUpdate('logoShadowOffsetX', v)} min={-200} max={200} step={1}
        hint={t("Negative moves it left, positive right. Leave both offsets blank for the style's own drop.")} />
      <NumField id={`${uid}-logo-shadow-y`} label={t('Shadow offset Y (px)')} value={config.logoShadowOffsetY}
        onChange={v => onUpdate('logoShadowOffsetY', v)} min={-200} max={200} step={1}
        hint={t('Negative moves it up, positive down.')} />
      <ColorField id={`${uid}-logo-shadow-color`} label={t('Shadow colour')} value={config.logoShadowColor}
        onChange={v => onUpdate('logoShadowColor', v)} fallback="#000000" resetLabel={t('Black')} />
      <ToggleField id={`${uid}-logo-anchor`} label={t('Anchor to bottom')}
        checked={config.logoAnchor === 'bottom'}
        onChange={v => onUpdate('logoAnchor', v ? 'bottom' : '')}
        hint={t('Pin the lower edge at that position, so a bigger logo grows upward instead of both ways.')} />
      <ToggleField id={`${uid}-logo-frost`} label={t('Blur behind logo')}
        checked={config.logoFrost}
        onChange={v => onUpdate('logoFrost', v)}
        hint={t('Softly blurs the artwork around the logo so it sits on a frosted panel.')} />
      <NumField id={`${uid}-logo-bottom-margin`} label={t('Bottom margin (%)')} value={config.logoBottomMargin}
        onChange={v => onUpdate('logoBottomMargin', v)} min={1} max={40} step={1}
        hint={t("Pins the logo's lower edge this far above the bottom of the artwork, or above a bottom ratings row. Blank leaves it on the position above.")} />
      <NumField id={`${uid}-bottom-fade-height`} label={t('Bottom fade height (%)')} value={config.bottomFadeHeight}
        onChange={v => onUpdate('bottomFadeHeight', v)} min={1} max={100} step={5}
        hint={t('A gradient rising from the bottom edge, under the logo and badges. Blank turns it off.')} />
      <NumField id={`${uid}-bottom-fade-opacity`} label={t('Bottom fade opacity (%)')} value={config.bottomFadeOpacity}
        onChange={v => onUpdate('bottomFadeOpacity', v)} min={1} max={100} step={5}
        hint={t('How dark the fade gets at the very bottom. Blank keeps 80.')} />
      <ColorField id={`${uid}-bottom-fade-color`} label={t('Bottom fade colour')} value={config.bottomFadeColor}
        onChange={v => onUpdate('bottomFadeColor', v)} fallback="#000000" resetLabel={t('Black')} />
      <NumField id={`${uid}-bottom-blur-height`} label={t('Bottom blur height (%)')} value={config.bottomBlurHeight}
        onChange={v => onUpdate('bottomBlurHeight', v)} min={1} max={100} step={5}
        hint={t('Blurs the same kind of band, easing into the sharp art above it. Blank turns it off.')} />
      <NumField id={`${uid}-bottom-blur-strength`} label={t('Bottom blur strength')} value={config.bottomBlurStrength}
        onChange={v => onUpdate('bottomBlurStrength', v)} min={1} max={100} step={5}
        hint={t('How strong the blur is at the bottom edge. Blank keeps 50.')} />
      <NumField id={`${uid}-bottom-blur-feather`} label={t('Bottom blur feather (%)')} value={config.bottomBlurFeather}
        onChange={v => onUpdate('bottomBlurFeather', v)} min={0} max={100} step={5} zeroIsDefault={false}
        hint={t('How much of the band the blur eases in over. 0 blurs the whole band evenly; 100 eases in across all of it.')} />
      <NumField id={`${uid}-top-blur-height`} label={t('Top blur height (%)')} value={config.topBlurHeight}
        onChange={v => onUpdate('topBlurHeight', v)} min={1} max={100} step={5}
        hint={t('Blurs a band at the top edge, easing into the sharp art below it. Blank turns it off.')} />
      <NumField id={`${uid}-top-blur-strength`} label={t('Top blur strength')} value={config.topBlurStrength}
        onChange={v => onUpdate('topBlurStrength', v)} min={1} max={100} step={5}
        hint={t('How strong the blur is at the top edge. Blank keeps 50.')} />
      <NumField id={`${uid}-top-blur-feather`} label={t('Top blur feather (%)')} value={config.topBlurFeather}
        onChange={v => onUpdate('topBlurFeather', v)} min={0} max={100} step={5} zeroIsDefault={false}
        hint={t('How much of the band the blur eases in over. 0 blurs the whole band evenly; 100 eases in across all of it.')} />
    </FineGroup>
  );
}

export function ProvidersFine({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  return (
    <FineGroup label={t('Where to watch chips')}>
      <PosSelect id={`${uid}-provider-pos`} label={t('Position')} value={config.providersPos}
        onChange={v => onUpdate('providersPos', v)} />
      <div className="field">
        <label className="label" htmlFor={`${uid}-provider-layout`}>{t('Layout')}</label>
        <select id={`${uid}-provider-layout`} className="select" value={config.providersLayout}
          onChange={e => onUpdate('providersLayout', e.target.value)} style={{ maxWidth: '12rem' }}>
          <option value="">{t('Side by side')}</option>
          <option value="column">{t('Stacked')}</option>
        </select>
        <span className="hint">{t('Stacked puts the chips one above the other, along the edge they sit on.')}</span>
      </div>
      <NumField id={`${uid}-provider-scale`} label={t('Scale (%)')} value={config.providerBadgeScale}
        onChange={v => onUpdate('providerBadgeScale', v)} min={70} max={400} step={5}
        hint={t('70–200. Blank keeps the default size.')} />
      <NumField id={`${uid}-provider-offset-x`} label={t('Offset X (px)')} value={config.providerBadgeOffsetX}
        onChange={v => onUpdate('providerBadgeOffsetX', v)} min={-1200} max={1200} zeroIsDefault={false} />
      <NumField id={`${uid}-provider-offset-y`} label={t('Offset Y (px)')} value={config.providerBadgeOffsetY}
        onChange={v => onUpdate('providerBadgeOffsetY', v)} min={-1200} max={1200} zeroIsDefault={false} />
    </FineGroup>
  );
}

export function AgeFine({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  return (
    <FineGroup label={t('Age rating badge')}>
      <StyleGrid
        id={`${uid}-age-style-label`}
        label={t('Style')}
        options={AGE_STYLE_OPTIONS}
        value={config.ageRatingBadgeStyle}
        onChange={v => onUpdate('ageRatingBadgeStyle', v)}
        columns={2}
      />
      {config.ageRatingBadgeStyle !== 'plain' && config.ageRatingBadgeStyle !== 'media' && (
        <ColorField id={`${uid}-age-tile-color`}
          label={config.ageRatingBadgeStyle === 'tile' ? t('Tile color') : t('Border color')}
          value={config.ageRatingTileColor}
          onChange={v => onUpdate('ageRatingTileColor', v)}
          fallback="#3355ff" resetLabel={t('Default')} />
      )}
      {config.ageRatingBadgeStyle !== 'plain' && (
        <>
          <NumField id={`${uid}-age-op`} label={t('Background opacity (%)')} value={config.ageRatingBackgroundOpacity}
            onChange={v => onUpdate('ageRatingBackgroundOpacity', v)} min={5} max={100} step={5}
            placeholder={t('per style')} />
          <StyleGrid
            id={`${uid}-age-border-mode-label`}
            label={t('Border')}
            options={GENRE_BORDER_OPTIONS}
            value={genreBorderMode(config.ageRatingBorderWidth)}
            onChange={v => onUpdate('ageRatingBorderWidth', v === 'off' ? -1 : v === 'hairline' ? 0 : 2)}
          />
          {genreBorderMode(config.ageRatingBorderWidth) === 'custom' && (
            <NumField id={`${uid}-age-border`} label={t('Border width (px)')} value={config.ageRatingBorderWidth}
              onChange={v => onUpdate('ageRatingBorderWidth', v)} min={1} max={6} zeroIsDefault={false} />
          )}
          <div style={{ display: 'flex', gap: 'var(--sp-3)', flexWrap: 'wrap' }}>
            <ColorField id={`${uid}-age-label-color`} label={t('Label colour')} value={config.ageRatingLabelColor}
              onChange={v => onUpdate('ageRatingLabelColor', v)} fallback="#ffffff" resetLabel={t('Per style')} />
            <ColorField id={`${uid}-age-border-color`} label={t('Border colour')} value={config.ageRatingBorderColor}
              onChange={v => onUpdate('ageRatingBorderColor', v)} fallback="#ffffff" resetLabel={t('Per style')} />
          </div>
          <NumField id={`${uid}-age-border-op`} label={t('Border opacity (%)')} value={config.ageRatingBorderOpacity}
            onChange={v => onUpdate('ageRatingBorderOpacity', v)} min={5} max={100} step={5} placeholder={t('per style')} />
        </>
      )}
      <NumField id={`${uid}-age-scale`} label={t('Scale (%)')} value={config.ageRatingScale}
        onChange={v => onUpdate('ageRatingScale', v)} min={50} max={300} step={5} />
      <div className="numfield-pair">
        <NumField id={`${uid}-age-ox`} label={t('Offset X (px)')} value={config.ageRatingOffsetX}
          onChange={v => onUpdate('ageRatingOffsetX', v)} min={-1200} max={1200} zeroIsDefault={false} />
        <NumField id={`${uid}-age-oy`} label={t('Offset Y (px)')} value={config.ageRatingOffsetY}
          onChange={v => onUpdate('ageRatingOffsetY', v)} min={-1200} max={1200} zeroIsDefault={false} />
      </div>
    </FineGroup>
  );
}

export function AwardsBorderFields({ uid, config, onUpdate }: GroupProps) {
  const t = useT();
  return (
    <>
      <StyleGrid
        id={`${uid}-awards-border-mode-label`}
        label={t('Awards badge border')}
        options={GENRE_BORDER_OPTIONS}
        value={genreBorderMode(config.awardsBorderWidth)}
        onChange={v => onUpdate('awardsBorderWidth', v === 'off' ? -1 : v === 'hairline' ? 0 : 2)}
      />
      {genreBorderMode(config.awardsBorderWidth) === 'custom' && (
        <NumField id={`${uid}-awards-border`} label={t('Border width (px)')} value={config.awardsBorderWidth}
          onChange={v => onUpdate('awardsBorderWidth', v)} min={1} max={6} zeroIsDefault={false} />
      )}
    </>
  );
}

export function TrendingFine({ uid, config, onUpdate, rankOnly = false }: GroupProps & { rankOnly?: boolean }) {
  const t = useT();
  return (
    <FineGroup label={rankOnly ? t('Trending rank') : t('Trending badge')}>
      <StyleGrid
        id={`${uid}-trending-tag-style-label`}
        label={t('Surface')}
        options={TREND_TAG_STYLE_OPTIONS}
        value={config.trendingTagStyle}
        onChange={v => onUpdate('trendingTagStyle', v)}
        hint={t('Glass keeps the warm capsule; plain drops the surface behind the tag. Pill draws the rank as a capsule like the genre pill.')}
      />
      {!rankOnly && (
        <PosSelect id={`${uid}-trending-pos`} label={t('Position')} value={config.trendingPos}
          onChange={v => onUpdate('trendingPos', v)} />
      )}
      <ColorField id={`${uid}-trending-color`} label={t('Text color')} value={config.trendingTextColor}
        onChange={v => onUpdate('trendingTextColor', v)} fallback="#fff4ee" resetLabel={t('Default')} />
      {config.trendingTagStyle !== 'plain' && (
        <ColorField id={`${uid}-trending-accent`} label={t('Border color')} value={config.trendingAccentColor}
          onChange={v => onUpdate('trendingAccentColor', v)} fallback="#ff7e2a" resetLabel={t('Default')} />
      )}
      {config.trendingTagStyle !== 'plain' && (
        <ColorField id={`${uid}-trending-tile`} label={t('Tile color')} value={config.trendingTileColor}
          onChange={v => onUpdate('trendingTileColor', v)} fallback="#12141a" resetLabel={t('Dark')} />
      )}
      {config.trendingRank && config.trendingTagStyle !== 'plain' && (
        <NumField id={`${uid}-trending-rank-op`} label={t('Rank background opacity (%)')} value={config.trendingRankBackgroundOpacity}
          onChange={v => onUpdate('trendingRankBackgroundOpacity', v)} min={5} max={100} step={5} />
      )}
      {config.trendingRank && config.trendingTagStyle === 'pill' && (
        <>
      <StyleGrid
            id={`${uid}-trending-rank-border-mode-label`}
            label={t('Border')}
            options={GENRE_BORDER_OPTIONS}
            value={genreBorderMode(config.trendingRankBorderWidth)}
            onChange={v => onUpdate('trendingRankBorderWidth', v === 'off' ? -1 : v === 'hairline' ? 0 : 2)}
          />
          {genreBorderMode(config.trendingRankBorderWidth) === 'custom' && (
            <NumField id={`${uid}-trending-rank-border`} label={t('Border width (px)')} value={config.trendingRankBorderWidth}
              onChange={v => onUpdate('trendingRankBorderWidth', v)} min={1} max={6} zeroIsDefault={false} />
          )}
          {config.trendingRankBorderWidth >= 0 && (
            <>
              <ColorField id={`${uid}-trending-rank-border-color`} label={t('Border colour')} value={config.trendingRankBorderColor}
                onChange={v => onUpdate('trendingRankBorderColor', v)} fallback="#ff7e2a" resetLabel={t('Default')} />
              <NumField id={`${uid}-trending-rank-border-op`} label={t('Border opacity (%)')} value={config.trendingRankBorderOpacity}
                onChange={v => onUpdate('trendingRankBorderOpacity', v)} min={5} max={100} step={5} />
            </>
          )}
        </>
      )}
      {!rankOnly && (
        <ScaleOffsetFields uid={uid} config={config} onUpdate={onUpdate}
          scaleKey="trendingScale" offXKey="trendingOffsetX" offYKey="trendingOffsetY" />
      )}
    </FineGroup>
  );
}
