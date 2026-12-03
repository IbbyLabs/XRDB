'use client';

import { useState } from 'react';
import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';
import { resolveShares, rebalance } from '@/lib/shares';
import {
  BADGE_FONT_OPTIONS, BADGE_STYLE_OPTIONS, BADGE_THEME_OPTIONS, ICON_SHAPE_OPTIONS, LAYOUT_OPTIONS, RATING_OPTIONS,
  RATING_PRESENTATION_OPTIONS, RATING_VALUE_MODE_OPTIONS, SIDE_LAYOUTS, SIX_POS_OPTIONS,
} from '../configurator-types';
import { MIN_VOTE_SOURCES, PILL_PRESENTATIONS, drawsBadgeStrip } from '../configurator-fine';
import { NUVIO_INSET_PRESETS } from '../configurator-panels';
import { fetchIconPack, isIconUrl } from '../icon-pack';
import type { ConfiguratorState } from '../configurator-state';
import {
  BorderWidth, Card, Choice, F, Fine, NumInput, OnOff, OnOffField, Range, SelectCtl, SetRow, Well, useEdit, type Option,
} from './controls';
import { OrderList, SourcePicker, movedIn, ratingLabel } from './controls-lists';

const GENERAL = RATING_OPTIONS.filter(r => !r.group).map(r => r.id);
const ANIME = RATING_OPTIONS.filter(r => r.group === 'anime').map(r => r.id);
const ALL = RATING_OPTIONS.map(r => r.id);
const SIDE_POS: readonly Option[] = [
  { id: 'middle', label: msg('Middle') }, { id: 'top', label: msg('Top') },
  { id: 'bottom', label: msg('Bottom') }, { id: 'custom', label: msg('Custom offset') },
];

const desc = (opts: readonly { id: string; desc?: string }[], id: string) => opts.find(o => o.id === id)?.desc;

function Presentation() {
  const t = useT();
  const { config } = useEdit();
  const d = desc(RATING_PRESENTATION_OPTIONS, config.ratingPresentation);
  return (
    <Card title={t('Presentation')} desc={t('How the scores are drawn: a row of badges, one pill, a bar or nothing')}>
      <SetRow label={t('Presentation')} layout="stack" hint={d ? t(d) : undefined}>
        <Choice k="ratingPresentation" label={t('Presentation')} options={RATING_PRESENTATION_OPTIONS} grid />
      </SetRow>
    </Card>
  );
}

function Layout({ mediaType }: { mediaType: string }) {
  const t = useT();
  const { config, update } = useEdit();
  const strip = drawsBadgeStrip(config.ratingPresentation);
  const side = SIDE_LAYOUTS.includes(config.ratingsLayout);
  const thumb = mediaType === 'thumbnail';
  const stripHint = strip ? undefined : t('Only the Standard presentation draws the badge row.');
  return (
    <Card title={t('Layout')} desc={t('Where the badge row sits and how it looks')}>
      <SetRow label={t('Position')} layout="stack" hint={stripHint}>
        <Choice k="ratingsLayout" label={t('Ratings Position')} options={LAYOUT_OPTIONS} grid />
      </SetRow>
      <SetRow label={t('Badge Style')} layout="stack"
        hint={t('Coming from v2? Its glass badges are Pill here, closest with Icon Shape set to Circle.')}>
        <Choice k="badgeStyle" label={t('Badge Style')} options={BADGE_STYLE_OPTIONS} grid />
      </SetRow>
      <SetRow label={t('Badge Theme')}>
        <Choice k="badgeTheme" label={t('Badge Theme')} options={BADGE_THEME_OPTIONS} />
      </SetRow>
      <SetRow label={t('Side Ratings Vertical')} hint={side ? undefined : t('Only for the Left, Right and Split Sides positions.')}>
        <SelectCtl k="sideRatingsPosition" label={t('Side Ratings Vertical')} options={SIDE_POS} />
      </SetRow>
      <SetRow label={t('Vertical Offset (px)')} hint={t('Used when Side Ratings Vertical is Custom Offset.')}>
        <NumInput k="sideRatingsOffset" label={t('Vertical Offset (px)')} min={-400} max={400} />
      </SetRow>
      <SetRow label={t('Max per Side')} hint={t('Blank shows every badge on a side.')}>
        <NumInput k="ratingsMaxPerSide" label={t('Max per Side')} min={0} max={20} placeholder={t('No cap')} />
      </SetRow>
      <SetRow label={t('Safe Inset (% of Width)')} tag={t('Thumbnail Only')} layout="stack"
        hint={thumb
          ? t('Keeps badges this far in from the left and right edges, where Nuvio crops thumbnails. Top center is the safe spot.')
          : t('Switch the preview to Thumbnail to change this.')}>
        <Range k="thumbnailSafeInset" label={t('Safe Inset (% of Width)')} min={0} max={25} placeholder="0" />
        <div className="opts" role="group" aria-label={t('Nuvio Inset Presets')} data-field="preset:nuvioInset">
          {NUVIO_INSET_PRESETS.map(o => (
            <button key={o.value} type="button" aria-pressed={config.thumbnailSafeInset === o.value} disabled={!thumb}
              onClick={() => update('thumbnailSafeInset', o.value)}>{t(o.label)}</button>
          ))}
        </div>
      </SetRow>
    </Card>
  );
}

function Sources({ s }: { s: ConfiguratorState }) {
  const t = useT();
  const { config, update } = useEdit();
  return (
    <Card title={t('Sources')} desc={t('Only sources with data for a title appear on it')}>
      <SetRow label={t('General')} layout="stack" tag={t('{n} selected', { n: config.ratings.filter(r => GENERAL.includes(r)).length })}>
        <SourcePicker field="ratings" label={t('General rating sources')} ids={GENERAL} selected={config.ratings} onToggle={s.toggleRating} />
      </SetRow>
      <SetRow label={t('Anime')} layout="stack">
        <SourcePicker field="ratings" label={t('Anime rating sources')} ids={ANIME} selected={config.ratings} onToggle={s.toggleRating} />
      </SetRow>
      <SetRow label={t('Custom Source Label')} hint={t('Shown before the Custom score when it has no icon. The endpoint is set in your profile, under its keys.')}>
        <input className="input short-text" type="text" maxLength={12} data-field="customRatingLabel" spellCheck={false}
          aria-label={t('Custom Source Label')} placeholder={t('e.g. My Score')} value={config.customRatingLabel}
          onChange={e => update('customRatingLabel', e.target.value)} />
      </SetRow>
      <SetRow label={t('Order')} layout="stack"
        hint={config.ratings.length > 0
          ? t('Badges are drawn in this order, skipping a source with no rating for the title.')
          : t('Pick a source above to order it.')}>
        <OrderList field="ratings#order" label={t('Rating source order')} ids={config.ratings} onMove={s.moveRating} />
      </SetRow>
    </Card>
  );
}

const PER_TYPE = [
  { key: 'ratingsMovie', label: msg('Movies') },
  { key: 'ratingsSeries', label: msg('Series') },
  { key: 'ratingsAnime', label: msg('Anime') },
] as const;

function PerTypeSources() {
  const t = useT();
  const { config, update } = useEdit();
  return (
    <Card title={t('Per-Type Sources')} desc={t('Different sources for movies, series or anime')}>
      <Fine note={t('3 lists')}>
        <p className="hint wide-hint">{t('Leave a type empty to use the sources above, or choose No Ratings to show none for that type alone.')}</p>
        {PER_TYPE.map(pt => {
          // 'none' is the stored spelling for a deliberately empty list; empty means inherit.
          const list = config[pt.key];
          const chosen = list.filter(x => x !== 'none');
          const none = list.includes('none');
          return (
            <F key={pt.key} wide label={chosen.length ? t('{label} · {n} selected', { label: t(pt.label), n: chosen.length }) : t(pt.label)}>
              <div className="pertype" data-field={pt.key}>
                <button type="button" className="btn btn-tint start" aria-pressed={none}
                  onClick={() => update(pt.key, none ? [] : ['none'])}>{t('No Ratings')}</button>
                <SourcePicker label={t('{label} rating sources', { label: t(pt.label) })} ids={ALL} selected={chosen}
                  onToggle={id => update(pt.key, chosen.includes(id) ? chosen.filter(x => x !== id) : [...chosen, id])} />
                {chosen.length > 1 && (
                  <OrderList label={t('{label} order', { label: t(pt.label) })} ids={chosen}
                    onMove={(id, dir) => update(pt.key, movedIn(chosen, id, dir))} />
                )}
              </div>
            </F>
          );
        })}
      </Fine>
    </Card>
  );
}

/** Minimum votes per source: blank follows the built-in minimum, 0 stops hiding that source. */
function MinVotes() {
  const t = useT();
  const { config, update } = useEdit();
  const set = (id: string, raw: string) => {
    const next = { ...config.ratingMinVotesBySource };
    if (raw === '') delete next[id];
    else next[id] = Math.max(0, Math.round(Number(raw) || 0));
    update('ratingMinVotesBySource', next);
  };
  return (
    <F label={t('Minimum Votes per Source')} wide
      hint={t('Blank follows the built-in minimum; 0 stops hiding that source. Needs Hide Thin Ratings on.')}>
      <div className="minvotes" data-field="ratingMinVotesBySource">
        {MIN_VOTE_SOURCES.map(src => (
          <label key={src.id}><span>{src.label}</span>
            <input className="input" type="number" inputMode="numeric" min={0} max={1000000}
              value={config.ratingMinVotesBySource[src.id] ?? ''} placeholder={t('Built-in')}
              onChange={e => set(src.id, e.target.value)} />
          </label>
        ))}
      </div>
    </F>
  );
}

function ProviderColors({ selected }: { selected: string[] }) {
  const t = useT();
  const { config, update } = useEdit();
  const setScale = (id: string, pct: number) => {
    const next = { ...config.ratingProviderIconScale };
    if (pct === 100 || !pct) delete next[id];
    else next[id] = pct;
    update('ratingProviderIconScale', next);
  };
  return (
    <F label={t('Per-Source Color and Mark Size')} wide hint={selected.length ? undefined : t('Pick a source to tune it.')}>
      <div className="per-source" data-field="ratingProviderOverrides">
        {selected.map(id => {
          const accent = RATING_OPTIONS.find(o => o.id === id)?.accent ?? '#ffffff';
          const override = config.ratingProviderOverrides[id];
          return (
            <div key={id} className="ps-row">
              <span className="ps-name">{ratingLabel(id)}</span>
              <Well label={t('{label} color', { label: ratingLabel(id) })} fallback={accent} resetLabel={msg('Brand default')}
                value={override ?? ''} onChange={v => {
                  const next = { ...config.ratingProviderOverrides };
                  if (v) next[id] = v; else delete next[id];
                  update('ratingProviderOverrides', next);
                }} />
              <Range field="ratingProviderIconScale" label={t('{label} mark size (%)', { label: ratingLabel(id) })} min={50} max={150} step={5} placeholder="100"
                value={config.ratingProviderIconScale[id] ?? 0} onChange={v => setScale(id, v)} />
            </div>
          );
        })}
      </div>
    </F>
  );
}

function IconUrl({ id, value, onCommit }: { id: string; value: string; onCommit: (url: string) => void }) {
  const t = useT();
  const [draft, setDraft] = useState(value);
  const trimmed = draft.trim();
  const invalid = trimmed !== '' && !isIconUrl(trimmed);
  const commit = () => { if (!invalid && trimmed !== value) onCommit(trimmed); };
  return (
    <label className="ps-row">
      <span className="ps-name">{ratingLabel(id)}</span>
      <input className="input" type="url" value={draft} placeholder={t('Bundled icon')} spellCheck={false}
        aria-label={t('{label} icon', { label: ratingLabel(id) })} aria-invalid={invalid}
        onChange={e => setDraft(e.target.value)} onBlur={commit} onKeyDown={e => { if (e.key === 'Enter') commit(); }} />
      {invalid && <span className="hint">{t('Use an http(s) link to a PNG, JPEG, WebP or GIF.')}</span>}
    </label>
  );
}

function ProviderIcons({ selected }: { selected: string[] }) {
  const t = useT();
  const { config, update } = useEdit();
  const [packUrl, setPackUrl] = useState('');
  const [status, setStatus] = useState('');
  const [busy, setBusy] = useState(false);
  const icons = config.ratingProviderIconUrl;
  const importPack = async () => {
    setBusy(true);
    setStatus('');
    try {
      const { icons: all, skipped } = await fetchIconPack(packUrl.trim());
      const found = Object.fromEntries(Object.entries(all).filter(([id]) => config.ratings.includes(id)));
      const count = Object.keys(found).length;
      if (count === 0) { setStatus(t('No icons in that pack matched a selected rating source.')); return; }
      update('ratingProviderIconUrl', { ...icons, ...found });
      const extra = skipped > 0 ? ` ${skipped === 1 ? t('1 entry was not recognized.') : t('{n} entries were not recognized.', { n: skipped })}` : '';
      setStatus(`${count === 1 ? t('Imported 1 icon.') : t('Imported {n} icons.', { n: count })}${extra}`);
    } catch (e) {
      console.warn('Icon pack import failed', e);
      setStatus(e instanceof Error ? t(e.message) : t('The pack could not be imported.'));
    } finally {
      setBusy(false);
    }
  };
  return (
    <F label={t('Custom Icons')} wide
      hint={t("An image to use instead of a source's bundled icon: PNG, JPEG, WebP or GIF, up to 1 MB.")}>
      <div className="pack" data-field="action:importIconPack">
        <input className="input" type="url" value={packUrl} placeholder="https://…/icon-pack.json" spellCheck={false}
          aria-label={t('Import an Icon Pack')} onChange={e => setPackUrl(e.target.value)}
          onKeyDown={e => { if (e.key === 'Enter' && packUrl.trim()) void importPack(); }} />
        <button type="button" className="btn btn-tint" onClick={() => void importPack()} disabled={busy || !packUrl.trim()}>
          {busy ? t('Importing…') : t('Import')}
        </button>
      </div>
      {status && <p className="hint" role="status">{status}</p>}
      <div className="per-source" data-field="ratingProviderIconUrl">
        {selected.map(id => <IconUrl key={`${id}:${icons[id] ?? ''}`} id={id} value={icons[id] ?? ''}
          onCommit={url => { const next = { ...icons }; if (url) next[id] = url; else delete next[id]; update('ratingProviderIconUrl', next); }} />)}
      </div>
      <div className="onoffrow">
        <span>{t("Keep RT's Certified Fresh and Rotten Marks")}</span>
        <OnOff k="customIconKeepRtMarks" label={t("Keep RT's Certified Fresh and Rotten Marks")} />
      </div>
      <button type="button" className="btn btn-plain start" data-field="action:resetIcons"
        disabled={Object.keys(icons).length === 0} onClick={() => { update('ratingProviderIconUrl', {}); setStatus(''); }}>
        {t('Use Bundled Icons for Every Source')}
      </button>
    </F>
  );
}

function Weights({ selected }: { selected: string[] }) {
  const t = useT();
  const { config, update } = useEdit();
  const shares = resolveShares(selected, config.ratingProviderWeights);
  const even = Object.keys(config.ratingProviderWeights).length === 0;
  const total = selected.reduce((sum, id) => sum + (shares[id] ?? 0), 0);
  return (
    <F label={t('Source Weighting')} wide
      hint={t('How the ring, the score bar and the averaged pills divide their score. Moving one source adjusts the rest to keep 100%.')}>
      <div className="per-source" data-field="ratingProviderWeights">
        {selected.map(id => (
          <div key={id} className="ps-row">
            <span className="ps-name">{ratingLabel(id)}</span>
            <Range label={t('{label} (%)', { label: ratingLabel(id) })} min={0} max={100} zeroIsDefault={false}
              value={shares[id] ?? 0} onChange={v => update('ratingProviderWeights', rebalance(selected, shares, id, v))} />
          </div>
        ))}
      </div>
      <div className="weights-foot">
        <span>{t('Total {n}%', { n: total })}</span>
        <button type="button" className="btn btn-tint" aria-pressed={even} data-field="action:evenSplit"
          onClick={() => update('ratingProviderWeights', {})}>{t('Even Split')}</button>
      </div>
    </F>
  );
}

function RatingBadges() {
  const t = useT();
  const { config } = useEdit();
  const strip = drawsBadgeStrip(config.ratingPresentation);
  const pills = PILL_PRESENTATIONS.includes(config.ratingPresentation);
  const selected = RATING_OPTIONS.filter(r => config.ratings.includes(r.id)).map(r => r.id);
  const valueDesc = desc(RATING_VALUE_MODE_OPTIONS, config.ratingValueMode);
  const stripOnly = strip ? undefined : t('Only on the badge row.');
  return (
    <Card title={t('Rating Badges')} desc={t('Size, spacing, outlines and per-source tuning')}>
      <Fine note={t('37 settings')}>
        <h4>{t('Values')}</h4>
        <F label={t('Pill Position')} hint={pills ? undefined : t('Only on the pill presentations.')}>
          <SelectCtl k="aggregatePillPos" label={t('Pill Position')} options={SIX_POS_OPTIONS} />
        </F>
        <F label={t('Font')}><SelectCtl k="ratingBadgeFont" label={t('Rating Badge Font')} options={BADGE_FONT_OPTIONS} /></F>
        <F label={t('Value Scale')} wide hint={valueDesc ? t(valueDesc) : undefined}>
          <Choice k="ratingValueMode" label={t('Value Scale')} options={RATING_VALUE_MODE_OPTIONS} />
        </F>
        <OnOffField k="ratingVoteCounts" label={t('Show Vote Counts')} hint={t('Only IMDb, MDBList and TMDB report one.')} />
        <OnOffField k="hideNativeScale" label={t("Hide the Score's Scale")} hint={t('Letterboxd reads 4.6 rather than 4.6/5.')} />
        <OnOffField k="malEpisodeOnly" label={t('Episode-Only MAL Scores')} hint={t('On episode art, hide the series MAL score when the episode has none.')} />
        <OnOffField k="ratingMinVotes" label={t('Hide Thin Ratings')} hint={t('Hide a score resting on too few votes. Critic counts are never hidden.')} />
        <OnOffField k="ratingUnavailableMark" label={t('Mark a Rating Hidden for Too Few Votes')} hint={t('A dash keeps its place in the row.')} />
        <MinVotes />
        <h4>{t('Marks')}</h4>
        <F label={t('Icon Shape')} wide hint={stripOnly}><Choice k="iconShape" label={t('Icon Shape')} options={ICON_SHAPE_OPTIONS} /></F>
        <OnOffField k="iconPlateFilled" label={t("Fill the Mark's Plate")} hint={t('Needs an icon shape other than Original.')} />
        <OnOffField k="ratingIconHidden" label={t('Hide Provider Marks')} hint={t('The score on its own, without the logo.')} />
        <OnOffField k="stackedLineHidden" label={t('Hide the Stacked Accent Bar')} hint={t('Stacked style only.')} />
        <OnOffField k="ratingAccentBarHidden" label={t('Hide the Accent Stripe')} hint={t('Drops the stripe down the left edge.')} />
        <h4>{t('Size and Place')}</h4>
        <F label={t('Scale (%)')}><Range k="ratingBadgeScale" label={t('Rating Badge Scale (%)')} min={70} max={600} step={5} /></F>
        <F label={t('Max Badges')} hint={stripOnly}><NumInput k="ratingsMax" label={t('Max Badges')} min={0} max={20} placeholder={t('No cap')} /></F>
        <F label={t('Offset X (px)')}><Range k="ratingBadgeOffsetX" label={t('Rating Offset X (px)')} min={-1200} max={1200} zeroIsDefault={false} /></F>
        <F label={t('Offset Y (px)')}><Range k="ratingBadgeOffsetY" label={t('Rating Offset Y (px)')} min={-1200} max={1200} zeroIsDefault={false} /></F>
        <OnOffField k="bottomRatingsRow" label={t('Single Row')} hint={t('Keep every badge on one row instead of wrapping.')} />
        <OnOffField k="ratingsUniformWidth" label={t('Match Badge Widths')} hint={t('Pad every badge to the widest.')} />
        <OnOffField k="ratingsAnchored" label={t('Anchor Badges to the Edge')} hint={t('Flush to the edge with squared corners.')} />
        <F label={t('Edge Inset (px)')}><Range k="posterEdgeOffset" label={t('Edge Inset (px)')} min={0} max={80} /></F>
        <F label={t('Other Styles X')}><Range k="ratingXOffsetPillGlass" label={t('Other Styles X')} min={-1200} max={1200} zeroIsDefault={false} /></F>
        <F label={t('Other Styles Y')}><Range k="ratingYOffsetPillGlass" label={t('Other Styles Y')} min={-1200} max={1200} zeroIsDefault={false} /></F>
        <F label={t('Square X')}><Range k="ratingXOffsetSquare" label={t('Square X')} min={-1200} max={1200} zeroIsDefault={false} /></F>
        <F label={t('Square Y')}><Range k="ratingYOffsetSquare" label={t('Square Y')} min={-1200} max={1200} zeroIsDefault={false} /></F>
        <F label={t('Badge Density (%)')}><Range k="ratingBadgeDensity" label={t('Badge Density (%)')} min={60} max={140} step={5} /></F>
        <F label={t('Space Between Badges (%)')}><Range k="ratingBadgeGap" label={t('Space Between Badges (%)')} min={20} max={300} step={10} /></F>
        <F label={t('Space Between Logo and Score (%)')}><Range k="ratingIconGap" label={t('Space Between Logo and Score (%)')} min={10} max={300} step={10} /></F>
        <h4>{t('Color and Outline')}</h4>
        <F label={t('Score Text Color')}><Well k="ratingValueColor" label={t('Score Text Color')} fallback="#ffffff" resetLabel={msg('Style default')} /></F>
        <F label={t('Badge Outline')}><Well k="ratingBadgeBorderColor" label={t('Badge Outline')} fallback="#ffffff" resetLabel={msg('Per style')} /></F>
        <OnOffField k="ratingBadgeBorderSourceTint" label={t("Outline in Each Rating Site's Color")} />
        <OnOffField k="ratingBadgeBorderGlow" label={t('Bloom the Badge Outline')} />
        <F label={t('Bloom Strength (%)')} hint={config.ratingBadgeBorderGlow ? undefined : t('Needs Bloom on.')}>
          <Range k="ratingBadgeBorderGlowStrength" label={t('Bloom Strength (%)')} min={5} max={100} step={5} />
        </F>
        <F label={t('Badge Outline Opacity (%)')}>
          <Range k="ratingBadgeBorderOpacity" label={t('Badge Outline Opacity (%)')} min={5} max={100} step={5} placeholder={t('Solid')} />
        </F>
        <BorderWidth k="ratingBadgeBorderWidth" label={t('Badge Border')} />
        <F label={t('Badge Background Opacity (%)')}>
          <Range k="ratingBadgeBackgroundOpacity" label={t('Badge Background Opacity (%)')} min={5} max={100} step={5} placeholder={t('Auto')} />
        </F>
        <h4>{t('Per Source')}</h4>
        <ProviderColors selected={selected} />
        <ProviderIcons selected={selected} />
        <Weights selected={selected} />
      </Fine>
    </Card>
  );
}

export function RatingsSection({ s }: { s: ConfiguratorState }) {
  return (
    <>
      <Presentation />
      <Sources s={s} />
      <Layout mediaType={s.mediaType} />
      <PerTypeSources />
      <RatingBadges />
    </>
  );
}

