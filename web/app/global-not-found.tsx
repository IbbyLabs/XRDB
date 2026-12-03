import type { Metadata } from 'next';
import { Bricolage_Grotesque, Jost } from 'next/font/google';
import './styles/globals.css';
import { NavBar } from '@/components/nav-bar';
import { SiteFooter } from '@/components/site-footer';
import { SkipLink } from '@/components/skip-link';
import { Providers } from '@/components/providers';
import { NotFoundContent } from '@/components/not-found-content';

const fontBody = Jost({ subsets: ['latin'], variable: '--font-body', display: 'swap' });
const fontDisplay = Bricolage_Grotesque({ subsets: ['latin'], variable: '--font-display', display: 'swap' });

export const metadata: Metadata = { title: '404 — XRDB' };

// The site and the v4 configurator have separate root layouts, so the 404 page
// carries its own document.
export default function GlobalNotFound() {
  return (
    <html lang="en" className={`${fontBody.variable} ${fontDisplay.variable}`} suppressHydrationWarning>
      <body>
        <Providers>
          <SkipLink />
          <NavBar />
          <main id="main" className="page"><NotFoundContent /></main>
          <SiteFooter />
        </Providers>
      </body>
    </html>
  );
}
