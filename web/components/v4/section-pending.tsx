'use client';

import { useT } from '@/lib/i18n';
import { Icon } from './icons';
import { SECTION_COUNTS, type SectionDef } from './sections';

/**
 * A section v4 has not built yet. Its settings still apply and still save; they
 * are edited in the classic configurator, which shares this tab's state.
 */
export function PendingSection({ section }: { section: SectionDef }) {
  const t = useT();
  return (
    <div className="notice info pending">
      <span className="ico"><Icon name={section.icon} /></span>
      <div>
        <h2>{t('{section} Is Coming Next', { section: t(section.title) })}</h2>
        <p>{t('Its {n} settings still apply to every render and are kept in your config. Until this section is built, change them in the classic configurator; your edits carry over in this tab.', { n: SECTION_COUNTS[section.id] })}</p>
        <div className="acts">
          <a href="/configurator-classic"><Icon name="i-expand" />{t('Open the Classic Configurator')}</a>
        </div>
      </div>
    </div>
  );
}
