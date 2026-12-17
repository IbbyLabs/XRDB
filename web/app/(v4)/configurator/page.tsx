import { Suspense } from 'react';
import { ConfiguratorV4 } from '@/components/v4/configurator-v4';
import { SectionSkeleton } from '@/components/v4/section-skeleton';
import { DEFAULT_MEDIA_ID, defaultPreviewPayload } from '@/components/configurator-types';
import { renderPath } from '@/lib/api';
import type { Metadata } from 'next';

export const metadata: Metadata = { title: 'Configurator — XRDB' };

// The preview is the largest element on a desktop page and the client builds
// its URL, so it is preloaded ahead of the bundles. Skipped when the session
// holds a title or config, and on phones, where the preview sits in a sheet.
const PRELOAD = `(function(){try{
if(sessionStorage.getItem('xrdb-media-id')||sessionStorage.getItem('xrdb-configs'))return;
if(matchMedia('(max-width: 1023px)').matches)return;
}catch(e){}
var l=document.createElement('link');
l.rel='preload';l.as='image';l.href=${JSON.stringify(renderPath('poster', DEFAULT_MEDIA_ID, defaultPreviewPayload()))};
l.fetchPriority='high';
document.head.appendChild(l);})();`;

export default function ConfiguratorPage() {
  return (
    <>
      <script dangerouslySetInnerHTML={{ __html: PRELOAD }} />
      <Suspense fallback={<SectionSkeleton />}>
        <ConfiguratorV4 />
      </Suspense>
    </>
  );
}
