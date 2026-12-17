import type { Metadata, Viewport } from 'next';
import { V4Document } from '@/components/v4/document';
import { NotFoundContent } from '@/components/not-found-content';

export const metadata: Metadata = { title: '404 — XRDB' };
export const viewport: Viewport = { themeColor: '#0b0a0d', colorScheme: 'dark', viewportFit: 'cover' };

// The site has more than one root layout, so the 404 page carries its own document.
export default function GlobalNotFound() {
  return <V4Document><NotFoundContent /></V4Document>;
}
