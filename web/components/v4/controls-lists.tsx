'use client';

import { useState } from 'react';
import { useT } from '@/lib/i18n';
import { RATING_OPTIONS } from '../configurator-types';
import { seedStops, serializeScoreStops, stopsGradient, type ScoreStop } from '../configurator-fine';
import { Icon } from './icons';

type Rating = (typeof RATING_OPTIONS)[number];
const ratingById = (id: string): Rating | undefined => RATING_OPTIONS.find(o => o.id === id);
export const ratingLabel = (id: string) => ratingById(id)?.label ?? id;

/** A rating source's mark, falling back to its accent dot when the image fails. */
export function SourceMark({ id }: { id: string }) {
  const r = ratingById(id);
  const [failed, setFailed] = useState(false);
  if (r?.icon && !failed) {
    // eslint-disable-next-line @next/next/no-img-element
    return <img className="src-mark" src={r.icon} alt="" width={20} height={20} loading="lazy" onError={() => setFailed(true)} />;
  }
  return <span className="src-dot" style={{ background: r?.accent ?? 'var(--ink-3)' }} aria-hidden="true" />;
}

/** Toggle buttons for a set of rating sources. */
export function SourcePicker({ label, ids, selected, onToggle, field }: {
  label: string; ids: readonly string[]; selected: readonly string[]; onToggle: (id: string) => void; field?: string;
}) {
  return (
    <div className="src-pick" role="group" aria-label={label} data-field={field}>
      {ids.map(id => {
        const on = selected.includes(id);
        return (
          <button key={id} type="button" aria-pressed={on} onClick={() => onToggle(id)}>
            <SourceMark id={id} />
            <span>{ratingLabel(id)}</span>
            <Icon name="i-check" className="tick" />
          </button>
        );
      })}
    </div>
  );
}

/** A ranked list with move earlier / later buttons. */
export function OrderList({ label, ids, onMove, field, nameOf = ratingLabel, marks = true }: {
  label: string; ids: readonly string[]; onMove: (id: string, dir: -1 | 1) => void; field?: string;
  nameOf?: (id: string) => string; marks?: boolean;
}) {
  const t = useT();
  return (
    <ol className="order" aria-label={label} data-field={field}>
      {ids.map((id, i) => (
        <li key={id}>
          <span className="rank" aria-hidden="true">{i + 1}</span>
          {marks && <SourceMark id={id} />}
          <span className="nm">{nameOf(id)}</span>
          <span className="mv">
            <button type="button" className="icon-btn tint up" disabled={i === 0} onClick={() => onMove(id, -1)}
              aria-label={t('Move {label} earlier', { label: nameOf(id) })}><Icon name="i-chev" /></button>
            <button type="button" className="icon-btn tint" disabled={i === ids.length - 1} onClick={() => onMove(id, 1)}
              aria-label={t('Move {label} later', { label: nameOf(id) })}><Icon name="i-chev" /></button>
          </span>
        </li>
      ))}
    </ol>
  );
}

/** Swap id with its neighbour in dir; unchanged when it cannot move. */
export function movedIn(list: readonly string[], id: string, dir: -1 | 1): string[] {
  const i = list.indexOf(id);
  const j = i + dir;
  if (i < 0 || j < 0 || j >= list.length) return [...list];
  const out = [...list];
  [out[i], out[j]] = [out[j], out[i]];
  return out;
}

/**
 * Score color stops as rows. Stored as the renderer reads them, comma-separated
 * score:#hex on a 0-100 scale, so existing configs and links still load.
 */
export function ScoreStops({ value, onChange, field }: { value: string; onChange: (v: string) => void; field?: string }) {
  const t = useT();
  const [state, setState] = useState(() => seedStops(value, 0));
  // An undo, a template or a shared link replaces the string from outside.
  if (value !== state.written) setState(seedStops(value, state.nextId));
  const { rows } = state;
  const commit = (next: ScoreStop[], nextId = state.nextId) => {
    const raw = serializeScoreStops(next);
    setState({ rows: next, nextId, written: raw });
    onChange(raw);
  };
  const lastScore = rows.length ? rows[rows.length - 1].score : -10;
  const nextScore = Math.min(100, Math.max(0, lastScore + 10));
  const add = (added: { score: number; color: string }[]) =>
    commit([...rows, ...added.map((s, i) => ({ ...s, id: state.nextId + i }))], state.nextId + added.length);
  const gradient = stopsGradient(rows);
  return (
    <div className="stops" data-field={field} role="group" aria-label={t('Color Stops')}>
      {rows.length > 0 && (
        <div className="stops-bar" aria-hidden="true"
          style={gradient.startsWith('linear-gradient') ? { backgroundImage: gradient } : { background: gradient }} />
      )}
      {rows.map((row, i) => (
        <div className="stops-row" key={row.id}>
          <input className="input" type="number" inputMode="numeric" min={0} max={100} value={row.score}
            aria-label={t('Stop {n} score', { n: i + 1 })}
            onChange={e => {
              const n = Number(e.target.value);
              commit(rows.map(r => (r.id === row.id ? { ...r, score: Number.isFinite(n) ? Math.min(100, Math.max(0, n)) : 0 } : r)));
            }} />
          <label className="well" style={{ ['--c' as string]: row.color }}>
            <i aria-hidden="true" />
            <input type="color" value={row.color} aria-label={t('Stop {n} color', { n: i + 1 })}
              onChange={e => commit(rows.map(r => (r.id === row.id ? { ...r, color: e.target.value } : r)))} />
            <span>{row.color}</span>
          </label>
          <button type="button" className="btn btn-plain" aria-label={t('Remove stop {n}', { n: i + 1 })}
            onClick={() => commit(rows.filter(r => r.id !== row.id))}>{t('Remove')}</button>
        </div>
      ))}
      <div className="stops-acts">
        <button type="button" className="btn btn-tint" onClick={() => add([{ score: nextScore, color: '#3355ff' }])}>{t('Add Stop')}</button>
        <button type="button" className="btn btn-tint" onClick={() => add([
          { score: nextScore, color: '#3355ff' }, { score: Math.min(100, nextScore + 9), color: '#3355ff' },
        ])}>{t('Add Flat Band')}</button>
      </div>
    </div>
  );
}
