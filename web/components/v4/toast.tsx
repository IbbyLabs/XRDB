'use client';

import { useT } from '@/lib/i18n';
import type { ConfiguratorState } from '../configurator-state';
import { Icon } from './icons';

/** The last message from a save, copy or reset. */
export function Toast({ s }: { s: ConfiguratorState }) {
  const t = useT();
  if (!s.notice) return null;
  const { type, message } = s.notice;
  const undo = type === 'info' && s.canUndo;
  return (
    <div className={`toast notice ${type === 'error' ? 'down' : 'info'}`} role={type === 'error' ? 'alert' : 'status'} data-field="notice">
      <span className="ico"><Icon name={type === 'error' ? 'i-warn' : 'i-check'} /></span>
      <div>
        <p>{message}</p>
        <div className="acts">
          {undo && <button type="button" onClick={s.undo} data-field="action:noticeUndo"><Icon name="i-undo" />{t('Undo')}</button>}
          <button type="button" onClick={() => s.setNotice(null)}>{t('Dismiss')}</button>
        </div>
      </div>
    </div>
  );
}
