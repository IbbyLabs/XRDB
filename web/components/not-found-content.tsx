'use client';

import Link from 'next/link';
import { useT } from '@/lib/i18n';
import { Icon } from './v4/icons';

export function NotFoundContent() {
  const t = useT();
  return (
    <div className="pg nf">
      <div className="notice info">
        <span className="ico"><Icon name="i-search" /></span>
        <div>
          <h1>{t("That Page Isn't Here")}</h1>
          <p>{t('The link may be old. Artwork lives at /poster/{id}, and the configurator and help are one click away.', { id: '{id}' })}</p>
          <div className="acts">
            <Link href="/configurator">{t('Open Configurator')}</Link>
            <Link href="/help">{t('Help')}</Link>
            <Link href="/">{t('Home')}</Link>
          </div>
        </div>
      </div>
    </div>
  );
}
