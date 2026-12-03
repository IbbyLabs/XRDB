'use client';

import { createContext, useContext, type MouseEvent } from 'react';
import { useT } from '@/lib/i18n';
import { Icon } from './icons';
import { SECTIONS, SECTION_COUNTS, SECTION_GROUPS, type SectionId } from './sections';

/** Sections with settings that differ from the saved (or default) config. */
export const DirtyContext = createContext<ReadonlySet<SectionId>>(new Set());

export const sectionHref = (id: SectionId) => (id === 'start' ? '/configurator' : `/configurator?s=${id}`);

/** Follow a section link in place; a modified click still opens a new tab. */
export function onSectionClick(e: MouseEvent, id: SectionId, goTo: (id: SectionId) => void) {
  if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
  e.preventDefault();
  goTo(id);
}

/** The desktop sidebar: sections in their groups, with counts and unsaved dots. */
export function SectionNav({ current, goTo }: { current: SectionId; goTo: (id: SectionId) => void }) {
  const t = useT();
  const dirty = useContext(DirtyContext);
  return (
    <nav className="cfg-nav" aria-label={t('Configurator sections')} data-field="activeTab">
      {SECTION_GROUPS.map(g => (
        <div key={g.id}>
          <p className="grp" id={`grp-${g.id}`}>{t(g.label)}</p>
          <ul aria-labelledby={`grp-${g.id}`}>
            {SECTIONS.filter(s => s.group === g.id).map(s => (
              <li key={s.id}>
                <a href={sectionHref(s.id)} aria-current={current === s.id ? 'page' : undefined}
                  onClick={e => onSectionClick(e, s.id, goTo)} title={t(s.summary)}>
                  <Icon name={s.icon} />
                  <span className="nm">{t(s.title)}</span>
                  {dirty.has(s.id) && <><span className="unsaved" aria-hidden="true" /><span className="sr"> {t('(unsaved changes)')}</span></>}
                  {s.id !== 'start' && <span className="count" aria-label={t('{n} settings', { n: SECTION_COUNTS[s.id] })}>{SECTION_COUNTS[s.id]}</span>}
                </a>
              </li>
            ))}
          </ul>
        </div>
      ))}
    </nav>
  );
}

/** The phone's section list: every section with its one-line summary. */
export function SectionList({ current, goTo, className }: {
  current: SectionId | 'sections'; goTo: (id: SectionId) => void; className?: string;
}) {
  const t = useT();
  const dirty = useContext(DirtyContext);
  return (
    <section className={`sec-list panel${className ? ` ${className}` : ''}`} aria-labelledby="sec-list-head">
      <div className="panel-head"><h2 id="sec-list-head">{t('Sections')}</h2><span>{t('{n} sections', { n: SECTIONS.length })}</span></div>
      <ul className="rows">
        {SECTIONS.map(s => (
          <li key={s.id}>
            <a href={sectionHref(s.id)} aria-current={current === s.id ? 'page' : undefined}
              onClick={e => onSectionClick(e, s.id, goTo)}>
              <Icon name={s.icon} />
              <span><b>{t(s.title)}</b><small>{t(s.summary)}</small></span>
              <span className="count">
                {dirty.has(s.id) && <><span className="unsaved" aria-hidden="true" /><span className="sr">{t('(unsaved changes)')}</span></>}
                {s.id !== 'start' ? SECTION_COUNTS[s.id] : ''}
              </span>
              <Icon name="i-chev" className="chev" />
            </a>
          </li>
        ))}
      </ul>
    </section>
  );
}
