'use client';

import { createContext, useContext, useId, useState, type ReactNode } from 'react';
import { useT } from '@/lib/i18n';
import type { ConfigState, UpdateConfigFn } from '../configurator-types';
import { Icon } from './icons';

/** The surface config a section edits, shared with every control inside it. */
export interface EditCtx {
  config: ConfigState;
  update: UpdateConfigFn;
  /** Whether "Show All Fine Tuning" is on. */
  fine: boolean;
}

export const EditContext = createContext<EditCtx | null>(null);

export function useEdit(): EditCtx {
  const ctx = useContext(EditContext);
  if (!ctx) throw new Error('A v4 control rendered outside EditContext');
  return ctx;
}

type Key = keyof ConfigState;
type KeysOf<T> = { [K in Key]: ConfigState[K] extends T ? K : never }[Key];
export type BoolKey = KeysOf<boolean>;
export type NumKey = KeysOf<number>;
export type StrKey = KeysOf<string>;

/** A choice; field marks a value v3 never offered, for the parity check. */
export interface Option { id: string; label: string; field?: string }

/** A setting row: label and help on the left, the control on the right. */
export function SetRow({ label, hint, tag, layout, children, labelId }: {
  label: string; hint?: ReactNode; tag?: string; layout?: 'inline' | 'stack';
  children: ReactNode; labelId?: string;
}) {
  return (
    <div className={`set${layout ? ` ${layout}` : ''}`}>
      <div>
        <b id={labelId}>{label}{tag && <span className="tag">{tag}</span>}</b>
        {hint && <p className="hint">{hint}</p>}
      </div>
      {children}
    </div>
  );
}

/** A compact field in a fine tuning grid. */
export function F({ label, hint, wide, children }: {
  label?: string; hint?: ReactNode; wide?: boolean; children: ReactNode;
}) {
  return (
    <div className={`f${wide ? ' wide' : ''}`}>
      {label && <span className="label">{label}</span>}
      {children}
      {hint && <p className="hint">{hint}</p>}
    </div>
  );
}

/** Off | On. On takes the ink fill. */
export function OnOff({ k, label, disabled, value, onChange, field }: {
  k?: BoolKey; label: string; disabled?: boolean;
  value?: boolean; onChange?: (v: boolean) => void; field?: string;
}) {
  const t = useT();
  const { config, update } = useEdit();
  const on = value ?? (k ? Boolean(config[k]) : false);
  const set = (v: boolean) => { if (onChange) onChange(v); else if (k) update(k, v); };
  return (
    <div className="seg onoff" role="group" aria-label={label} data-field={field ?? k}>
      <button type="button" aria-pressed={!on} disabled={disabled} onClick={() => set(false)}>{t('Off')}</button>
      <button type="button" aria-pressed={on} disabled={disabled} onClick={() => set(true)}>{t('On')}</button>
    </div>
  );
}

/** A toggle as its own row inside a fine tuning grid. */
export function OnOffField({ k, label, hint, wide }: { k: BoolKey; label: string; hint?: string; wide?: boolean }) {
  return (
    <F hint={hint} wide={wide}>
      <div className="onoffrow"><span>{label}</span><OnOff k={k} label={label} /></div>
    </F>
  );
}

/** '' and 'default' both mean the renderer's default where the choices name it 'default'. */
function shownValue(v: string, options: readonly Option[]): string {
  return v === '' && !options.some(o => o.id === '') && options.some(o => o.id === 'default') ? 'default' : v;
}

export function SelectCtl({ k, label, options, value, onChange, field, disabled }: {
  k?: StrKey; label: string; options: readonly Option[];
  value?: string; onChange?: (v: string) => void; field?: string; disabled?: boolean;
}) {
  const t = useT();
  const { config, update } = useEdit();
  const current = shownValue(value ?? (k ? String(config[k] ?? '') : ''), options);
  // A value set by hand that no option names still has to show, or the select
  // would display blank and overwrite it on the next change.
  const known = options.some(o => o.id === current);
  return (
    <span className="select boxed" data-field={field ?? k}>
      <select
        aria-label={label}
        value={current}
        disabled={disabled}
        onChange={e => (onChange ? onChange(e.target.value) : k && update(k, e.target.value))}
      >
        {!known && <option value={current}>{current || t('Default')}</option>}
        {options.map(o => <option key={o.id} value={o.id} data-field={o.field}>{t(o.label)}</option>)}
      </select>
      <Icon name="i-chev" />
    </span>
  );
}

/** Mutually exclusive choices: a segmented row for three or fewer, a grid above that. */
export function Choice({ k, label, options, value, onChange, field, grid }: {
  k?: StrKey; label: string; options: readonly Option[];
  value?: string; onChange?: (v: string) => void; field?: string; grid?: boolean;
}) {
  const t = useT();
  const { config, update } = useEdit();
  const current = shownValue(value ?? (k ? String(config[k] ?? '') : ''), options);
  const asGrid = grid ?? options.length > 3;
  return (
    <div className={asGrid ? 'opts' : 'seg'} role="group" aria-label={label} data-field={field ?? k}>
      {options.map(o => (
        <button key={o.id} type="button" aria-pressed={current === o.id} data-field={o.field}
          onClick={() => (onChange ? onChange(o.id) : k && update(k, o.id))}>
          {t(o.label)}
        </button>
      ))}
    </div>
  );
}

/**
 * A slider with a number box. 0 is the "use the default" value for most fields,
 * shown as the placeholder; zeroIsDefault={false} makes 0 a real value.
 */
export function Range({ k, label, min, max, step = 1, placeholder, zeroIsDefault = true, field, value, onChange }: {
  k?: NumKey; label: string; min: number; max: number; step?: number;
  placeholder?: string; zeroIsDefault?: boolean; field?: string;
  value?: number; onChange?: (v: number) => void;
}) {
  const t = useT();
  const { config, update } = useEdit();
  const v = value ?? (k ? Number(config[k] ?? 0) : 0);
  const set = (n: number) => { if (onChange) onChange(n); else if (k) update(k, n); };
  const isDefault = zeroIsDefault && v === 0;
  const slider = isDefault ? min : Math.max(min, Math.min(max, v));
  return (
    <span className="range" data-field={field ?? k}>
      <input type="range" min={min} max={max} step={step} value={slider}
        aria-label={t('{label} slider', { label })}
        onChange={e => set(Number(e.target.value))} />
      <input className="num" type="number" inputMode="numeric" min={min} max={max} step={step}
        aria-label={label}
        value={isDefault ? '' : v}
        placeholder={placeholder ?? t('Default')}
        onChange={e => {
          const n = e.target.value === '' ? 0 : Number(e.target.value);
          set(Number.isFinite(n) ? n : 0);
        }}
        onBlur={() => {
          if (isDefault) return;
          const clamped = Math.max(min, Math.min(max, v));
          if (clamped !== v) set(clamped);
        }} />
    </span>
  );
}

/** A plain number box. Blank stores 0. */
export function NumInput({ k, label, min, max, step, placeholder = '0' }: {
  k: NumKey; label: string; min?: number; max?: number; step?: number; placeholder?: string;
}) {
  const { config, update } = useEdit();
  const v = Number(config[k] ?? 0);
  return (
    <input className="input" type="number" inputMode="decimal" data-field={k} aria-label={label}
      min={min} max={max} step={step} placeholder={placeholder} value={v || ''}
      onChange={e => update(k, e.target.value === '' ? 0 : Number(e.target.value))} />
  );
}

/** A color well. Empty means the renderer's own color, named by resetLabel. */
export function Well({ k, label, fallback, resetLabel, field, value, onChange }: {
  k?: StrKey; label: string; fallback: string; resetLabel: string; field?: string;
  value?: string; onChange?: (v: string) => void;
}) {
  const t = useT();
  const { config, update } = useEdit();
  const v = value ?? (k ? String(config[k] ?? '') : '');
  const set = (s: string) => { if (onChange) onChange(s); else if (k) update(k, s); };
  return (
    <span className="well-row" data-field={field ?? k}>
      <label className={`well${v ? '' : ' unset'}`} style={v ? { ['--c' as string]: v } : undefined}>
        <i aria-hidden="true" />
        <input type="color" value={v || fallback} aria-label={label} onChange={e => set(e.target.value)} />
        <span>{v || t(resetLabel)}</span>
      </label>
      {v && (
        <button type="button" className="icon-btn tint" onClick={() => set('')}
          aria-label={t('Reset {label} to {value}', { label, value: t(resetLabel) })}
          title={t('Use {value}', { value: t(resetLabel) })}>
          <Icon name="i-close" />
        </button>
      )}
    </span>
  );
}

// -1 is off, 0 the style's hairline, anything above a width in px.
function borderMode(width: number): 'off' | 'hairline' | 'custom' {
  if (width < 0) return 'off';
  if (width === 0) return 'hairline';
  return 'custom';
}

export const BORDER_OPTIONS: readonly Option[] = [
  { id: 'off', label: 'Off' }, { id: 'hairline', label: 'Hairline' }, { id: 'custom', label: 'Custom' },
];

/** Border: Off, Hairline or Custom, which reveals the width in px. */
export function BorderWidth({ k, label }: { k: NumKey; label: string }) {
  const t = useT();
  const { config, update } = useEdit();
  const width = Number(config[k] ?? 0);
  const mode = borderMode(width);
  return (
    <F label={label} wide hint={mode === 'custom' ? undefined : t('Custom sets the width in px.')}>
      <Choice field={k} label={label} options={BORDER_OPTIONS} value={mode}
        onChange={m => update(k, m === 'off' ? -1 : m === 'hairline' ? 0 : 2)} />
      {mode === 'custom' && (
        <Range field={k} label={t('Border Width (px)')} min={1} max={6} zeroIsDefault={false}
          value={width} onChange={n => update(k, n)} />
      )}
    </F>
  );
}

/**
 * A Fine Tuning disclosure. Each opens on its own; the section's Show All Fine
 * Tuning switch opens or closes them all.
 */
export function Fine({ title, note, children }: { title?: string; note?: string; children: ReactNode }) {
  const t = useT();
  const { fine } = useEdit();
  // Follows the switch when it changes; a disclosure toggled by hand keeps its own state until then.
  const [state, setState] = useState({ open: fine, fine });
  if (state.fine !== fine) setState({ open: fine, fine });
  return (
    <details className="fine" open={state.open} onToggle={e => {
      const open = e.currentTarget.open;
      setState(st => (st.open === open ? st : { ...st, open }));
    }}>
      <summary><Icon name="i-tune" />{title ?? t('Fine Tuning')}{note && <span className="n">{note}</span>}</summary>
      <div className="fgrid">{children}</div>
    </details>
  );
}

/** A card: a header with an optional Off | On, its main rows, then fine tuning. */
export function Card({ title, desc, toggle, toggleDisabled, children, field }: {
  title: string; desc?: string; toggle?: BoolKey; toggleDisabled?: boolean; children?: ReactNode; field?: string;
}) {
  const { config } = useEdit();
  const id = useId();
  const off = toggle ? !config[toggle] : false;
  return (
    <section className={`panel${off ? ' off' : ''}`} aria-labelledby={id} data-field={field}>
      <div className="card-head">
        <div><h2 id={id}>{title}</h2>{desc && <p>{desc}</p>}</div>
        {toggle && <OnOff k={toggle} label={title} disabled={toggleDisabled} />}
      </div>
      {children}
    </section>
  );
}
