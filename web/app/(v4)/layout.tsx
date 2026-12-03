import type { Metadata, Viewport } from 'next';
import { V4Document } from '@/components/v4/document';
import { BRAND_DISPLAY_NAME } from '@/lib/brand';

export const metadata: Metadata = {
  title: BRAND_DISPLAY_NAME,
  description: 'eXtended Ratings DataBase — image configurator and metadata service',
};

export const viewport: Viewport = { themeColor: '#0b0a0d', colorScheme: 'dark', viewportFit: 'cover' };

export default function V4Layout({ children }: { children: React.ReactNode }) {
  return <V4Document>{children}</V4Document>;
}
