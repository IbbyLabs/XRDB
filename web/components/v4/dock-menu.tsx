'use client';

import { useEffect, useId, useRef, useState } from 'react';
import { useT } from '@/lib/i18n';
import { Icon } from './icons';

type Props = {
  surface: string;
  atDefaults: boolean;
  onReset: () => void;
};

/** The dock's ⋯ menu. It holds the surface reset so the destructive action sits behind a second tap. */
export function DockMenu({ surface, atDefaults, onReset }: Props) {
  const t = useT();
  const id = useId();
  const [open, setOpen] = useState(false);
  const wrapRef = useRef<HTMLDivElement>(null);
  const btnRef = useRef<HTMLButtonElement>(null);
  const itemRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!open) return;
    itemRef.current?.focus();
    const onDown = (e: PointerEvent) => {
      if (!wrapRef.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return;
      setOpen(false);
      btnRef.current?.focus();
    };
    document.addEventListener('pointerdown', onDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('pointerdown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);

  return (
    <div className="dock-more" ref={wrapRef}>
      <button ref={btnRef} type="button" className="icon-btn tint" aria-label={t('More Actions')}
        aria-haspopup="menu" aria-expanded={open} aria-controls={`${id}-menu`} onClick={() => setOpen(o => !o)}>
        <Icon name="i-more" />
      </button>
      <div className="dock-menu" id={`${id}-menu`} role="menu" hidden={!open}>
        <button ref={itemRef} type="button" role="menuitem" className="danger" data-field="action:resetSurface"
          disabled={atDefaults} aria-describedby={atDefaults ? `${id}-note` : undefined}
          onClick={() => { setOpen(false); btnRef.current?.focus(); onReset(); }}>
          {t('Reset {surface} to Defaults', { surface })}
        </button>
        {atDefaults && <span className="note" id={`${id}-note`}>{t('{surface} is already on its defaults.', { surface })}</span>}
      </div>
    </div>
  );
}
