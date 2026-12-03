'use client';

import { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { UI_LANGS, useLang, useSetLang, useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';
import {
  BRAND_DEVELOPER, BRAND_DEVELOPER_URL, BRAND_DISCORD_DM_URL, BRAND_DISCORD_URL, BRAND_GITHUB_URL, BRAND_SUPPORT_URL,
} from '@/lib/brand';
import mark from '@/vendor/ibbylabs-kit/images/ibbylabs-mark-60.png';
import { Icon } from './icons';

const LINKS = [
  { href: '/configurator', label: msg('Configurator') },
  { href: '/integrations', label: msg('API Keys') },
  { href: '/help', label: msg('Help') },
  { href: '/admin', label: msg('Admin') },
] as const;

/** The nav entry that holds the current page; the configurator owns its own sub-routes. */
function useCurrent(): string {
  const path = usePathname() ?? '/';
  return LINKS.find(l => path === l.href || path.startsWith(`${l.href}/`))?.href ?? '';
}

export function V4Nav() {
  const t = useT();
  const current = useCurrent();
  const [open, setOpen] = useState(false);
  const btn = useRef<HTMLButtonElement>(null);
  const shell = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!open) return;
    const onDoc = (e: MouseEvent) => { if (!shell.current?.contains(e.target as Node)) setOpen(false); };
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') { setOpen(false); btn.current?.focus(); } };
    const wide = matchMedia('(min-width: 761px)');
    const onWide = () => { if (wide.matches) setOpen(false); };
    document.addEventListener('click', onDoc);
    addEventListener('keydown', onKey);
    wide.addEventListener('change', onWide);
    return () => {
      document.removeEventListener('click', onDoc);
      removeEventListener('keydown', onKey);
      wide.removeEventListener('change', onWide);
    };
  }, [open]);
  return (
    <div className="nav-shell wrap" ref={shell}>
      <nav className="bar glass" aria-label={t('Main')}>
        <Link className="brand" href="/" aria-label={t('XRDB home')}>
          <span className="glyph brand-glyph" aria-hidden="true"><Icon name="g-xrdb" /></span>XRDB
        </Link>
        <ul className="nav-links">
          {LINKS.map(l => (
            <li key={l.href}><Link href={l.href} aria-current={current === l.href ? 'true' : undefined}>{t(l.label)}</Link></li>
          ))}
        </ul>
        <button ref={btn} type="button" className="icon-btn tint nav-menu-btn" aria-expanded={open} aria-controls="nav-menu"
          aria-label={open ? t('Close menu') : t('Menu')} onClick={() => setOpen(o => !o)}>
          <Icon name={open ? 'i-close' : 'i-menu'} />
        </button>
      </nav>
      <div className="nav-menu" id="nav-menu" hidden={!open}>
        <ul>
          <li><Link href="/" onClick={() => setOpen(false)}>{t('Home')}</Link></li>
          {LINKS.map(l => (
            <li key={l.href}><Link href={l.href} onClick={() => setOpen(false)} aria-current={current === l.href ? 'page' : undefined}>{t(l.label)}</Link></li>
          ))}
          <li><Link href="/privacy" onClick={() => setOpen(false)}>{t('Privacy')}</Link></li>
        </ul>
      </div>
    </div>
  );
}

export function V4Footer() {
  const t = useT();
  const lang = useLang();
  const setLang = useSetLang();
  return (
    <footer className="wrap v4-foot">
      <div className="foot-row">
        <a className="credit" href={BRAND_DEVELOPER_URL} target="_blank" rel="noreferrer">
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img src={mark.src} alt="" width={18} height={20} />
          {t('Developed by {name}', { name: BRAND_DEVELOPER })}
        </a>
        <ul className="foot-links">
          <li><a href={BRAND_DISCORD_URL} target="_blank" rel="noreferrer" title={t('Discord community')}><Icon name="i-discord" />Discord</a></li>
          <li><a href={BRAND_DISCORD_DM_URL} target="_blank" rel="noreferrer" title={t('Direct message on Discord')}><Icon name="i-dm" />DM</a></li>
          <li><a href={BRAND_SUPPORT_URL} target="_blank" rel="noreferrer" title={t('Support on Ko-fi')}><Icon name="i-kofi" />Ko-fi</a></li>
          <li><a href={BRAND_GITHUB_URL} target="_blank" rel="noreferrer" title="GitHub"><Icon name="i-gh" />GitHub</a></li>
        </ul>
      </div>
      <p className="attrib">
        {t('This product uses the TMDB API but is not endorsed or certified by TMDB.')}{' '}
        {t('Information courtesy of')} <a href="https://www.imdb.com" target="_blank" rel="noreferrer">IMDb</a>{t('. Used with permission.')}{' '}
        <Link href="/privacy">{t('Privacy')}</Link>
      </p>
      <label className="meta lang">
        <span>{t('Language')}</span>
        <select value={lang} onChange={e => setLang(e.target.value)}>
          {UI_LANGS.map(l => <option key={l.id} value={l.id} lang={l.id}>{l.name}</option>)}
        </select>
      </label>
    </footer>
  );
}
