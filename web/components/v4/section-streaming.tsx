'use client';

import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';
import {
  LOGO_STYLE_OPTIONS, QUALITY_BADGE_OPTIONS, QUALITY_BEST_TIERS, QUALITY_MODE_OPTIONS, QUALITY_STYLE_OPTIONS,
  SERVICE_LOGO_OPTIONS, SIX_POS_OPTIONS, suppressedQualityBadges,
} from '../configurator-types';
import { STREAMING_SERVICES } from '../configurator-display';
import type { ConfiguratorState } from '../configurator-state';
import { Card, Choice, F, Fine, NumInput, OnOff, Range, SelectCtl, SetRow, Well, useEdit, type Option } from './controls';

const LAYOUTS: readonly Option[] = [{ id: '', label: msg('Side by side') }, { id: 'column', label: msg('Stacked') }];

/** v3's three styles plus Square, which the renderer draws but v3 never offered. */
export const QUALITY_STYLES_V4: readonly Option[] = [
  ...QUALITY_STYLE_OPTIONS,
  { id: 'square', label: msg('Square'), field: 'qualityBadgesStyle#square' },
];

function WhereToWatch() {
  const t = useT();
  const { config, update } = useEdit();
  const allow = config.providersAllow;
  return (
    <Card title={t('Where to Watch')} desc={t('Streaming service chips, for the Country set under Artwork')} toggle="providers">
      <SetRow label={t('Services to Show')} layout="stack"
        hint={t('None picked shows every service. Picked ones show in the order you pick them.')}>
        <div className="chipset" role="group" aria-label={t('Services to Show')} data-field="providersAllow">
          {STREAMING_SERVICES.map(name => {
            const rank = allow.indexOf(name);
            return (
              <button key={name} type="button" aria-pressed={rank >= 0}
                onClick={() => update('providersAllow', rank >= 0 ? allow.filter(n => n !== name) : [...allow, name])}>
                {rank >= 0 && <span className="rank-n" aria-hidden="true">{rank + 1}</span>}{name}
              </button>
            );
          })}
        </div>
      </SetRow>
      <SetRow label={t('Logos')} layout="stack" hint={t('Full Logos spells out each name, so fewer fit side by side.')}>
        <Choice k="providersLogos" label={t('Service Logos')} options={SERVICE_LOGO_OPTIONS} />
      </SetRow>
      <SetRow label={t('Style')} layout="stack" hint={t('Plain drops the background and draws just the logos.')}>
        <Choice k="providersStyle" label={t('Service Logo Style')} options={LOGO_STYLE_OPTIONS} />
      </SetRow>
      <SetRow label={t('Most Services Shown')} hint={t('1 to 5. Blank shows up to 5.')}>
        <input className="input short" type="number" inputMode="numeric" min={1} max={5} step={1} placeholder="5"
          data-field="providersMax" aria-label={t('Most Services Shown')} value={config.providersMax || ''}
          onChange={e => update('providersMax', e.target.value === '' ? 0 : Math.max(1, Math.min(5, Number(e.target.value))))} />
      </SetRow>
      <SetRow label={t('Subscriptions Only')} layout="inline" hint={t('Leave out services that only rent the title.')}>
        <OnOff k="providersSubscriptionOnly" label={t('Subscriptions Only')} />
      </SetRow>
      <SetRow label={t('Position')}><SelectCtl k="providersPos" label={t('Where to Watch Position')} options={SIX_POS_OPTIONS} /></SetRow>
      <SetRow label={t('Layout')} hint={t('Stacked puts the chips one above the other along their edge.')}>
        <SelectCtl k="providersLayout" label={t('Chip Layout')} options={LAYOUTS} />
      </SetRow>
      <Fine note={t('4 settings')}>
        <F label={t('Chip Tile Color')}><Well k="networkTileColor" label={t('Chip Tile Color')} fallback="#14161a" resetLabel={msg('Default')} /></F>
        <F label={t('Scale (%)')} hint={t('70 to 400. Blank keeps the default size.')}>
          <Range k="providerBadgeScale" label={t('Chip Scale (%)')} min={70} max={400} step={5} />
        </F>
        <F label={t('Offset X (px)')}><Range k="providerBadgeOffsetX" label={t('Chip Offset X (px)')} min={-1200} max={1200} zeroIsDefault={false} /></F>
        <F label={t('Offset Y (px)')}><Range k="providerBadgeOffsetY" label={t('Chip Offset Y (px)')} min={-1200} max={1200} zeroIsDefault={false} /></F>
      </Fine>
    </Card>
  );
}

function QualityBadges({ s }: { s: ConfiguratorState }) {
  const t = useT();
  const { config, update } = useEdit();
  const suppressed = suppressedQualityBadges(config.badges);
  const best = config.qualityBadgesMode === 'best';
  const labelOf = (id: string) => QUALITY_BADGE_OPTIONS.find(o => o.id === id)?.label ?? id;
  const covered = Object.keys(suppressed).map(labelOf);
  return (
    <Card title={t('Quality Badges')} desc={t('Formats a title is actually available in, from a stream addon')}>
      <SetRow label={t('Show Quality Badges')} layout="inline" hint={t('Off draws none and keeps your picks.')}>
        <OnOff field="qualityBadgesHidden" label={t('Show Quality Badges')} value={!config.qualityBadgesHidden}
          onChange={v => update('qualityBadgesHidden', !v)} />
      </SetRow>
      <SetRow label={t('Formats')} layout="stack"
        hint={covered.length > 0
          ? (covered.length > 1
            ? t('{list} are already covered by a higher format you picked, so they are not drawn.', { list: covered.join(', ') })
            : t('{list} is already covered by a higher format you picked, so it is not drawn.', { list: covered[0] }))
          : t('Each one is drawn only when the title is available in it.')}>
        <div className={`chipset${config.qualityBadgesHidden ? ' is-muted' : ''}`} role="group" aria-label={t('Quality formats')} data-field="badges">
          {QUALITY_BADGE_OPTIONS.map(b => (
            <button key={b.id} type="button" aria-pressed={config.badges.includes(b.id)} onClick={() => s.toggleBadge(b.id)}
              className={suppressed[b.id] ? 'covered' : undefined}
              title={suppressed[b.id] ? t('{covering} already covers {badge}', { covering: labelOf(suppressed[b.id]), badge: b.label }) : undefined}>
              {b.label}
            </button>
          ))}
        </div>
      </SetRow>
      <SetRow label={t('Show')}
        hint={best
          ? t('Only the highest resolution is drawn. Picking this adds 1080p, 720p and CAM to your formats; CAM shows only when nothing better exists.')
          : t('Every picked format the title has.')}>
        <SelectCtl field="qualityBadgesMode" label={t('Show')} options={QUALITY_MODE_OPTIONS} value={config.qualityBadgesMode}
          onChange={mode => {
            if (mode === 'best') {
              const missing = QUALITY_BEST_TIERS.filter(tier => !config.badges.includes(tier));
              if (missing.length > 0) update('badges', [...config.badges, ...missing]);
            }
            update('qualityBadgesMode', mode);
          }} />
      </SetRow>
      <SetRow label={t('Position')} hint={t('Corners stack into a column; the centers form a row.')}>
        <SelectCtl k="qualityBadgesPos" label={t('Quality Badges Position')} options={SIX_POS_OPTIONS} />
      </SetRow>
      <SetRow label={t('Style')} layout="stack">
        <Choice k="qualityBadgesStyle" label={t('Quality Badge Style')} options={QUALITY_STYLES_V4} grid />
      </SetRow>
      <Fine note={t('5 settings')}>
        <F label={config.qualityBadgesStyle === 'tile' ? t('Tile Color') : t('Accent Color')}>
          <Well k="qualityBadgesTileAccentColor" label={t('Quality Badge Tile or Accent Color')} fallback="#3355ff" resetLabel={msg('Default')} />
        </F>
        <F label={t('Max Badges')} hint={t('Blank shows every badge you picked.')}>
          <NumInput k="qualityBadgesMax" label={t('Max Quality Badges')} min={0} max={12} placeholder={t('All')} />
        </F>
        <F label={t('Scale (%)')}><Range k="qualityBadgeScale" label={t('Quality Badge Scale (%)')} min={70} max={400} step={5} /></F>
        <F label={t('Offset X (px)')}><Range k="qualityBadgeOffsetX" label={t('Quality Offset X (px)')} min={-1200} max={1200} zeroIsDefault={false} /></F>
        <F label={t('Offset Y (px)')}><Range k="qualityBadgeOffsetY" label={t('Quality Offset Y (px)')} min={-1200} max={1200} zeroIsDefault={false} /></F>
      </Fine>
    </Card>
  );
}

export function StreamingSection({ s }: { s: ConfiguratorState }) {
  return (
    <>
      <QualityBadges s={s} />
      <WhereToWatch />
    </>
  );
}
