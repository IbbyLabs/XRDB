'use client';

import { useEffect, useState, type ReactNode } from 'react';
import { useT } from '@/lib/i18n';

export interface ReadSection { id: string; title: string; body: ReactNode }

/** A reading page: a contents list that follows the scroll, and the prose beside it. */
export function ReadPage({ title, lede, note, sections }: { title: string; lede: string; note?: string; sections: ReadSection[] }) {
  const t = useT();
  const [current, setCurrent] = useState(sections[0]?.id ?? '');
  const ids = sections.map(s => s.id).join(' ');
  useEffect(() => {
    if (typeof IntersectionObserver === 'undefined') return;
    const io = new IntersectionObserver(entries => {
      const top = entries.filter(e => e.isIntersecting).sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top)[0];
      if (top) setCurrent(top.target.id);
    }, { rootMargin: '-96px 0px -60% 0px' });
    for (const id of ids.split(' ')) {
      const el = document.getElementById(id);
      if (el) io.observe(el);
    }
    return () => io.disconnect();
  }, [ids]);
  return (
    <div className="pg">
      <header className="pg-head">
        <h1>{title}</h1>
        <p className="lede">{lede}</p>
        {note && <p className="hint">{note}</p>}
      </header>
      <div className="read">
        <nav aria-label={t('Contents')}>
          <ol className="toc">
            {sections.map((s, i) => (
              <li key={s.id}>
                <a href={`#${s.id}`} aria-current={current === s.id ? 'true' : undefined}>
                  <span>{String(i + 1).padStart(2, '0')}</span>{s.title}
                </a>
              </li>
            ))}
          </ol>
        </nav>
        <article className="prose">
          {sections.map(s => (
            <section key={s.id} id={s.id} aria-labelledby={`${s.id}-h`}>
              <h2 id={`${s.id}-h`}>{s.title}</h2>
              {s.body}
            </section>
          ))}
        </article>
      </div>
    </div>
  );
}
