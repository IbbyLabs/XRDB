'use client';

import { useT } from '@/lib/i18n';
import { OUTPUT_FORMAT_OPTIONS, SIZE_OPTIONS } from '../configurator-types';
import type { ConfiguratorState } from '../configurator-state';
import { Card, Choice, NumInput, OnOff, SetRow } from './controls';

export function OutputSection({ s }: { s: ConfiguratorState }) {
  const t = useT();
  return (
    <>
      <Card title={t('Image')} desc={t('Size and encoding of the rendered image')}>
        <SetRow label={t('Resolution')} layout="stack" hint={t("Small is the default, and the only size under Stremio's 100 KB poster limit.")}>
          <Choice k="size" label={t('Resolution')} options={SIZE_OPTIONS} />
        </SetRow>
        <SetRow label={t('Format')} hint={t('Auto picks the best encoding for the artwork.')}>
          <Choice k="outputFormat" label={t('Format')} options={OUTPUT_FORMAT_OPTIONS} />
        </SetRow>
        <SetRow label={t('JPEG Quality')} hint={t('40 to 100. Blank keeps the default.')}>
          <NumInput k="outputQuality" label={t('JPEG Quality')} min={40} max={100} placeholder={t('Default')} />
        </SetRow>
      </Card>
      <section className="panel" aria-labelledby="addon-meta-head">
        <div className="card-head">
          <div><h2 id="addon-meta-head">{t('Addon Metadata')}</h2><p>{t('What the Stremio addon sends with a title, set once for the whole config')}</p></div>
        </div>
        <SetRow label={t('Hide Cinemeta Rating')} layout="inline"
          hint={t("Serve Cinemeta's metadata without its own rating. The server reads this from the poster settings, whichever surface you edit.")}>
          <OnOff field="hideCinemetaRating" label={t('Hide Cinemeta Rating')} value={s.configs.poster.hideCinemetaRating}
            onChange={v => s.updateSurfaceConfig('poster', 'hideCinemetaRating', v)} />
        </SetRow>
      </section>
    </>
  );
}
