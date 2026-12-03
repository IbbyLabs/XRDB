'use client';

import { useEffect, useRef, useState } from 'react';
import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';
import {
  BRAND_DEVELOPER, BRAND_DEVELOPER_URL, BRAND_DISCORD_DM_URL, BRAND_DISCORD_URL, BRAND_GITHUB_URL, BRAND_SUPPORT_URL,
} from '@/lib/brand';
import mark from '@/vendor/ibbylabs-kit/images/ibbylabs-mark-60.png';
import { Icon } from './icons';

// Plain links: the rest of the site has its own root layout and stylesheet, so
// moving between them is a full page load.
const LINKS = [
  { href: '/configurator', label: msg('Configurator') },
  { href: '/integrations', label: msg('API Keys') },
  { href: '/help', label: msg('Help') },
  { href: '/admin', label: msg('Admin') },
] as const;

export function V4Nav() {
  const t = useT();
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
        {/* eslint-disable-next-line @next/next/no-html-link-for-pages -- another root layout, so a full page load */}
        <a className="brand" href="/" aria-label={t('XRDB home')}>
          <span className="glyph brand-glyph" aria-hidden="true"><Icon name="g-xrdb" /></span>XRDB
        </a>
        <ul className="nav-links">
          {LINKS.map(l => (
            <li key={l.href}><a href={l.href} aria-current={l.href === '/configurator' ? 'true' : undefined}>{t(l.label)}</a></li>
          ))}
        </ul>
        <button ref={btn} type="button" className="icon-btn tint nav-menu-btn" aria-expanded={open} aria-controls="nav-menu"
          aria-label={open ? t('Close menu') : t('Menu')} onClick={() => setOpen(o => !o)}>
          <Icon name={open ? 'i-close' : 'i-menu'} />
        </button>
      </nav>
      <div className="nav-menu" id="nav-menu" hidden={!open}>
        <ul>
          {/* eslint-disable-next-line @next/next/no-html-link-for-pages -- another root layout, so a full page load */}
          <li><a href="/">{t('Home')}</a></li>
          {LINKS.map(l => (
            <li key={l.href}><a href={l.href} aria-current={l.href === '/configurator' ? 'page' : undefined}>{t(l.label)}</a></li>
          ))}
          <li><a href="/privacy">{t('Privacy')}</a></li>
        </ul>
      </div>
    </div>
  );
}

export function V4Footer() {
  const t = useT();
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
        <a href="/privacy">{t('Privacy')}</a>
      </p>
    </footer>
  );
}
