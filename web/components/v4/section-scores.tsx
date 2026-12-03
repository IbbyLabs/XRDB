'use client';

import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';
import {
  ACCENT_SHAPE_OPTIONS, AGGREGATE_ACCENT_MODE_OPTIONS, AGGREGATE_SOURCE_OPTIONS, DEFAULT_AUDIENCE_PRIORITY,
  DEFAULT_CRITICS_PRIORITY, RATING_OPTIONS, RING_CENTER_OPTIONS, RING_POS_OPTIONS, RING_SHAPE_OPTIONS,
  SCOREBAR_STYLE_OPTIONS,
} from '../configurator-types';
import { LABELLESS_PRESENTATIONS, RING_SOURCE_OPTIONS } from '../configurator-fine';
import { Card, Choice, F, Fine, OnOff, OnOffField, Range, SelectCtl, SetRow, Well, useEdit, type Option } from './controls';
import { OrderList, ScoreStops, movedIn, ratingLabel } from './controls-lists';

const BAR_POS: readonly Option[] = [{ id: 'bottom', label: msg('Bottom') }, { id: 'top', label: msg('Top') }];
const PILL_ICONS: readonly Option[] = [{ id: '', label: msg('None') }, ...RATING_OPTIONS];
const RING_SOURCES: readonly Option[] = [...RING_SOURCE_OPTIONS, ...RATING_OPTIONS];
const LOGO_POS: readonly Option[] = [{ id: 'below', label: msg('Below the ring') }, { id: 'above', label: msg('Above the ring') }];

// -1 is an invisible center and 0 is unset; a number is a custom opacity.
function centerMode(opacity: number): string {
  if (opacity < 0) return 'invisible';
  if (opacity === 0) return 'default';
  return 'custom';
}

function ScoreBar() {
  const t = useT();
  return (
    <Card title={t('Score Bar')} desc={t('A bar across the image edge, colored by the score')} toggle="aggregateBar">
      <SetRow label={t('Bar Position')}><SelectCtl k="aggregateBarPos" label={t('Bar Position')} options={BAR_POS} /></SetRow>
      <SetRow label={t('Rating Source')}><SelectCtl k="aggregateRatingSource" label={t('Bar Rating Source')} options={AGGREGATE_SOURCE_OPTIONS} /></SetRow>
      <SetRow label={t('Bar Style')} layout="stack"><Choice k="scorebarStyle" label={t('Bar Style')} options={SCOREBAR_STYLE_OPTIONS} /></SetRow>
      <Fine note={t('8 settings')}>
        <F label={t('Bar Offset (px)')} hint={t('Nudges the bar inward from its edge.')}>
          <Range k="aggregateBarOffset" label={t('Bar Offset (px)')} min={-1200} max={1200} zeroIsDefault={false} />
        </F>
        <F label={t('Bar Thickness (%)')}><Range k="aggregateBarScale" label={t('Bar Thickness (%)')} min={25} max={400} /></F>
        <h4>{t('Bands, When the Accent Is Score Bands')}</h4>
        <F label={t('Low')}><Well k="scorebarLowColor" label={t('Low Band Color')} fallback="#c0392b" resetLabel={msg('Auto')} /></F>
        <F label={t('Mid')}><Well k="scorebarMidColor" label={t('Mid Band Color')} fallback="#e67e22" resetLabel={msg('Auto')} /></F>
        <F label={t('High')}><Well k="scorebarHighColor" label={t('High Band Color')} fallback="#27ae60" resetLabel={msg('Auto')} /></F>
        <F label={t('Low Threshold')}><Range k="scorebarLowThreshold" label={t('Low Threshold')} min={0} max={10} step={0.5} placeholder="5" /></F>
        <F label={t('High Threshold')}><Range k="scorebarHighThreshold" label={t('High Threshold')} min={0} max={10} step={0.5} placeholder="8" /></F>
      </Fine>
    </Card>
  );
}

function ScoreColours() {
  const t = useT();
  const { config, update } = useEdit();
  const custom = config.aggregateAccentMode === 'custom';
  const labelless = LABELLESS_PRESENTATIONS.includes(config.ratingPresentation);
  const shapeDesc = ACCENT_SHAPE_OPTIONS.find(o => o.id === config.aggregateAccentShape)?.desc;
  return (
    <Card title={t('Score Colors')} desc={t('The colors the score pills, the bar and the ring take')}>
      <SetRow label={t('Accent Source')} layout="stack"
        hint={t("Genre colors by the title's genre; Source by the chosen rating source; By Score uses the stops below.")}>
        <Choice field="aggregateAccentMode" label={t('Accent Source')} options={AGGREGATE_ACCENT_MODE_OPTIONS}
          value={config.aggregateAccentMode || 'default'} onChange={v => update('aggregateAccentMode', v === 'default' ? '' : v)} />
      </SetRow>
      <SetRow label={t('Pill Icon')} hint={t('A rating mark inside the single-score Minimal and Average pills.')}>
        <SelectCtl k="aggregatePillIcon" label={t('Pill Icon')} options={PILL_ICONS} />
      </SetRow>
      <SetRow label={t('Dual Icons')} layout="inline" hint={t('Mark the dual critics and audience pills with glyphs instead of text.')}>
        <OnOff k="aggregateDualIcons" label={t('Dual Icons')} />
      </SetRow>
      <div className="set stack">
        <div className="fgrid three flush">
          <F label={t('Accent Color')}><Well k="aggregateAccentColor" label={t('Accent Color')} fallback="#3355ff" resetLabel={msg('Auto (score-based)')} /></F>
          <F label={t('Critics Accent')}><Well k="aggregateCriticsAccentColor" label={t('Critics Accent')} fallback="#22c55e" resetLabel={msg('Shared')} /></F>
          <F label={t('Audience Accent')}><Well k="aggregateAudienceAccentColor" label={t('Audience Accent')} fallback="#38bdf8" resetLabel={msg('Shared')} /></F>
        </div>
        <p className="hint">{custom ? t('Critics and Audience fall back to the Accent Color.') : t('Used when Accent Source is Custom.')}</p>
      </div>
      <SetRow label={t('Color Stops')} layout="stack"
        hint={t('Score to color on a 0-100 scale, so 4 out of 10 is 40. Colors blend between stops; Add Flat Band holds one color. Blank uses the built-in bands. Read by By Score and by the ring.')}>
        <ScoreStops field="aggregateDynamicStops" value={config.aggregateDynamicStops} onChange={v => update('aggregateDynamicStops', v)} />
      </SetRow>
      <Fine note={t('8 settings')}>
        <F label={t('Value')}><Well k="aggregateValueColor" label={t('Value Color')} fallback="#ffffff" resetLabel={msg('White')} /></F>
        <F label={t('Critics Value')}><Well k="aggregateCriticsValueColor" label={t('Critics Value Color')} fallback="#ffffff" resetLabel={msg('Shared')} /></F>
        <F label={t('Audience Value')}><Well k="aggregateAudienceValueColor" label={t('Audience Value Color')} fallback="#ffffff" resetLabel={msg('Shared')} /></F>
        <OnOffField k="aggregateFillByScore" label={t('Fill by Score')} hint={t('Color the whole pill with the accent, not only the rail.')} />
        <F label={t('Body Tint (%)')} hint={t('Blends the accent into the dark body. Ignored with Fill by Score on.')}>
          <Range k="aggregatePillBodyTint" label={t('Body Tint (%)')} min={0} max={100} step={5} />
        </F>
        <OnOffField k="aggregateAccentBarVisible" label={t('Accent Rail')} hint={t('The color block behind a critics or audience label.')} />
        <F label={t('Rail Offset (px)')}><Range k="aggregateAccentBarOffset" label={t('Rail Offset (px)')} min={-40} max={40} zeroIsDefault={false} /></F>
        <F label={t('Accent Shape')} hint={labelless ? (shapeDesc ? t(shapeDesc) : undefined) : t('Only on the label-free Minimal and Dual (Minimal) pills.')}>
          <Choice k="aggregateAccentShape" label={t('Accent Shape')} options={ACCENT_SHAPE_OPTIONS} />
        </F>
      </Fine>
    </Card>
  );
}

function Priority({ k, label, hint, fallback }: {
  k: 'ringCriticsPriority' | 'ringAudiencePriority'; label: string; hint: string; fallback: string[];
}) {
  const t = useT();
  const { config, update } = useEdit();
  const order = config[k];
  const effective = order.length > 0 ? order : fallback;
  return (
    <F label={label} hint={hint}>
      <OrderList field={k} label={label} ids={effective} onMove={(id, dir) => update(k, movedIn(effective, id, dir))} nameOf={ratingLabel} />
      <button type="button" className="btn btn-tint start" aria-pressed={order.length === 0} onClick={() => update(k, [])}>
        {t('Default Order')}
      </button>
    </F>
  );
}

function AverageRing() {
  const t = useT();
  const { config, update } = useEdit();
  const isRing = !config.ringShape || config.ringShape === 'ring';
  const mode = centerMode(config.ringCenterOpacity);
  return (
    <Card title={t('Average Ring')} desc={t('A ring with the average score')} toggle="ratingRing">
      <SetRow label={t('Ring Position')} layout="stack"><Choice k="ratingRingPos" label={t('Ring Position')} options={RING_POS_OPTIONS} grid /></SetRow>
      <div className="set stack">
        <div className="fgrid flush">
          <F label={t('Ring Color')} hint={t('Auto follows your score colors, or green, amber and red.')}>
            <Well k="ratingRingColor" label={t('Ring Color')} fallback="#27ae60" resetLabel={msg('Auto (score-based)')} />
          </F>
          <F label={t('Empty Ring Color')} hint={t('The ring for a title with no rating.')}>
            <Well k="ratingRingPlaceholderColor" label={t('Empty Ring Color')} fallback="#7f8c8d" resetLabel={msg('Faint outline')} />
          </F>
        </div>
      </div>
      <SetRow label={t('Placeholder Rating Ring')} layout="inline" hint={t('Draw an empty ring where a title has no ratings.')}>
        <OnOff k="ratingRingPlaceholder" label={t('Placeholder Rating Ring')} />
      </SetRow>
      <Fine note={t('13 settings')}>
        <F label={t('Ring Size (%)')}><Range k="ringScale" label={t('Ring Size (%)')} min={70} max={250} step={5} /></F>
        <F label={t('Logo Position')} hint={config.ringPerSource ? undefined : t('Needs One Ring per Source.')}>
          <SelectCtl k="ringLogoPosition" label={t('Ring Logo Position')} options={LOGO_POS} />
        </F>
        <F label={t('Shape')} wide>
          <Choice field="ringShape" label={t('Ring Shape')} options={RING_SHAPE_OPTIONS} value={config.ringShape || 'ring'}
            onChange={v => update('ringShape', v)} grid />
        </F>
        <F label={t('Center Disc')} wide hint={isRing ? undefined : t('Only on the Ring shape.')}>
          <Choice field="ringCenterOpacity" label={t('Center Disc')} options={RING_CENTER_OPTIONS} value={mode}
            onChange={v => update('ringCenterOpacity', v === 'invisible' ? -1 : v === 'default' ? 0 : 50)} />
          {mode === 'custom' && (
            <Range field="ringCenterOpacity" label={t('Center Opacity (%)')} min={5} max={100} step={5} zeroIsDefault={false}
              value={config.ringCenterOpacity} onChange={v => update('ringCenterOpacity', v)} />
          )}
        </F>
        <F label={t('Offset X (px)')}><Range k="ringOffsetX" label={t('Ring Offset X (px)')} min={-1200} max={1200} zeroIsDefault={false} /></F>
        <F label={t('Offset Y (px)')}><Range k="ringOffsetY" label={t('Ring Offset Y (px)')} min={-1200} max={1200} zeroIsDefault={false} /></F>
        <F label={t('Value Source')}><SelectCtl k="ringValueSource" label={t('Ring Value Source')} options={RING_SOURCES} /></F>
        <F label={t('Fill Source')}><SelectCtl k="ringProgressSource" label={t('Ring Fill Source')} options={RING_SOURCES} /></F>
        <OnOffField k="ringPerSource" label={t('One Ring per Source')} hint={t("A ring for each source, with the source's logo.")} />
        <OnOffField k="ringGlow" label={t('Glow')} hint={isRing ? t('A soft halo around the arc.') : t('Only on the Ring shape.')} />
        <h4>{t('Top Critic and Top Audience Order')}</h4>
        <Priority k="ringCriticsPriority" label={t('Critics')} hint={t('Used by the Top Critic source.')} fallback={DEFAULT_CRITICS_PRIORITY} />
        <Priority k="ringAudiencePriority" label={t('Audience')} hint={t('Used by the Top Audience source.')} fallback={DEFAULT_AUDIENCE_PRIORITY} />
      </Fine>
    </Card>
  );
}

export function ScoresSection() {
  return (
    <>
      <ScoreBar />
      <ScoreColours />
      <AverageRing />
    </>
  );
}
