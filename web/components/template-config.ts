import type { Template } from '@/lib/api';
import { DEFAULT_CONFIG, type ConfigState } from './configurator-types';

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

/** Applies a template. Options holding another template's value return to default; the user's own values stay. */
export function configWithTemplate(cur: ConfigState, tpl: Template, all: Template[]): ConfigState {
  const current = cur as unknown as Record<string, unknown>;
  const defaults = DEFAULT_CONFIG as unknown as Record<string, unknown>;
  const reset: Record<string, unknown> = {};
  for (const other of all) {
    for (const [key, value] of Object.entries(other.config)) {
      if (!(key in tpl.config) && key in defaults && same(current[key], value)) reset[key] = defaults[key];
    }
  }
  return { ...current, ...reset, ...tpl.config } as unknown as ConfigState;
}
