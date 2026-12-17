'use client';

import { useSyncExternalStore } from 'react';
import { PUBLIC_INSTANCE_NAME, PUBLIC_INSTANCE_URL, isCanonicalHost } from '@/lib/brand';
import { useT } from '@/lib/i18n';
import { Icon } from './v4/icons';

/** True only when the page is served from our own host, decided in the
 *  browser because the UI is a static export shipped to every self-hoster. */
const subscribeNever = () => () => {};
const readHost = () => isCanonicalHost(window.location.hostname);
const serverSnapshot = () => false;

export function useIsCanonicalHost(): boolean {
  return useSyncExternalStore(subscribeNever, readHost, serverSnapshot);
}

export function PublicInstanceCard() {
  const t = useT();
  if (!useIsCanonicalHost()) return null;
  return (
    <section className="notice info home-public" aria-labelledby="home-public-title">
      <span className="ico"><Icon name="i-info" /></span>
      <div>
        <h2 id="home-public-title">{t('Public Instance, Hosted by {name}', { name: PUBLIC_INSTANCE_NAME })}</h2>
        <p>{t('New here? Use the public instance at xrdb.elfhosted.com. It has far more capacity than this server, and your profile lives there.')}</p>
        <p className="small">{t('Profiles do not carry across. One saved here stays here, and every artwork URL it feeds keeps working.')}</p>
        <div className="acts"><a href={PUBLIC_INSTANCE_URL} target="_blank" rel="noreferrer">{t('Use the Public Instance')}</a></div>
      </div>
    </section>
  );
}
