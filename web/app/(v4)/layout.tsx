import type { Metadata, Viewport } from 'next';
import '@/vendor/ibbylabs-kit/kit/fonts.css';
import '@/vendor/ibbylabs-kit/kit/tokens.css';
import '@/vendor/ibbylabs-kit/kit/components.css';
import '@/components/v4/v4.css';
import { Providers } from '@/components/providers';
import { IconSprite } from '@/components/v4/icons';
import { V4Footer, V4Nav } from '@/components/v4/chrome';
import { BRAND_DISPLAY_NAME } from '@/lib/brand';

export const metadata: Metadata = {
  title: BRAND_DISPLAY_NAME,
  description: 'eXtended Ratings DataBase — image configurator and metadata service',
};

export const viewport: Viewport = { themeColor: '#0b0a0d', colorScheme: 'dark', viewportFit: 'cover' };

// The v4 configurator is built on the IbbyLabs kit, which carries its own base
// styles, so it has a root layout of its own rather than the site's.
export default function V4Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" data-project="xrdb">
      <body>
        <Providers>
          <IconSprite />
          <a className="skip" href="#main">Skip to Content</a>
          <div className="edge" aria-hidden="true" />
          <V4Nav />
          <main id="main" className="wrap">{children}</main>
          <V4Footer />
        </Providers>
      </body>
    </html>
  );
}
