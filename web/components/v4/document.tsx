import '@/vendor/ibbylabs-kit/kit/fonts.css';
import '@/vendor/ibbylabs-kit/kit/tokens.css';
import '@/vendor/ibbylabs-kit/kit/components.css';
import './v4.css';
import './pages.css';
import { Providers } from '@/components/providers';
import { IconSprite } from './icons';
import { V4Footer, V4Nav } from './chrome';

/** The whole document every kit page shares: nav, main and footer on the IbbyLabs kit. */
export function V4Document({ children }: { children: React.ReactNode }) {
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
