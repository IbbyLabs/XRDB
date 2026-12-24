'use client';

import { useEffect, useState } from 'react';
import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';
import { fetchGenreFamilies, type GenreFamily } from '@/lib/api';
import type { InstanceFeatures } from '@/lib/instance-features';
import {
  AGE_POS_OPTIONS, AGE_STYLE_OPTIONS, ANIME_GROUPING_OPTIONS, BADGE_FONT_OPTIONS, GENRE_ACCENT_OPTIONS,
  GENRE_CASE_OPTIONS, GENRE_COUNT_OPTIONS, GENRE_LABEL_OPTIONS, GENRE_MODE_OPTIONS, GENRE_POS_OPTIONS,
  GENRE_STYLE_OPTIONS, LOGO_STYLE_OPTIONS, RELEASE_CASE_OPTIONS, RELEASE_DATE_FORMAT_OPTIONS, RELEASE_STATUS_STYLE_OPTIONS,
  SIX_POS_OPTIONS, TOP_RATED_STYLE_OPTIONS, TREND_STYLE_OPTIONS, TREND_TAG_STYLE_OPTIONS,
  TRENDING_RANK_POS_OPTIONS,
} from '../configurator-types';
import {
  BorderWidth, Card, Choice, F, Fine, OnOff, OnOffField, Range, SelectCtl, SetRow, Well, useEdit,
  type NumKey, type Option,
} from './controls';
import { Icon } from './icons';

const PLACEHOLDER_STYLES: readonly Option[] = [
  { id: 'value', label: msg('Fill the gap (ANIME, NR, an empty ring)') },
  { id: 'marker', label: msg('Mark it as nothing (hatched N/A)') },
];

/** '' is stored for the renderer's default, which the choices call "default". */
const orDefault = (v: string) => v || 'default';
const fromDefault = (v: string) => (v === 'default' ? '' : v);

function ScaleOffset({ scale, x, y, min = 70, max = 400 }: { scale: NumKey; x: NumKey; y: NumKey; min?: number; max?: number }) {
  const t = useT();
  return (
    <>
      <F label={t('Scale (%)')}><Range k={scale} label={t('Scale (%)')} min={min} max={max} step={5} /></F>
      <F label={t('Offset X (px)')}><Range k={x} label={t('Offset X (px)')} min={-1200} max={1200} zeroIsDefault={false} /></F>
      <F label={t('Offset Y (px)')}><Range k={y} label={t('Offset Y (px)')} min={-1200} max={1200} zeroIsDefault={false} /></F>
    </>
  );
}

function EveryBadge() {
  const t = useT();
  const { config, update } = useEdit();
  return (
    <Card title={t('Every Badge')} desc={t('Applies to all badges, not just the ones below')}>
      <SetRow label={t('Badge Drop Shadows')} layout="inline" hint={t('Off leaves every badge flat against the artwork.')}>
        <OnOff k="badgeShadow" label={t('Badge Drop Shadows')} />
      </SetRow>
      <SetRow label={t('Placeholder Style')} hint={t('How a placeholder badge looks when a title has nothing to show.')}>
        <SelectCtl field="placeholderStyle" label={t('Placeholder Style')} options={PLACEHOLDER_STYLES}
          value={config.placeholderStyle || 'value'} onChange={v => update('placeholderStyle', v)} />
      </SetRow>
      <Fine note={t('7 settings')}>
        <F label={t('Frosted Glass (%)')} hint={t('Blurs the artwork behind every badge.')}>
          <Range k="badgeFrost" label={t('Frosted Glass (%)')} min={1} max={100} placeholder={t('Off')} />
        </F>
        <F label={t('Accent Outline Width (px)')} hint={t("Thickness of the score pill's accent outline.")}>
          <Range k="aggregateAccentWidth" label={t('Accent Outline Width (px)')} min={1} max={8} placeholder="2" />
        </F>
        <h4>{t('Plain-Style Outline')}</h4>
        <F label={t('Outline Color')} hint={t('Text outline for badges with no background, rating badges included.')}>
          <Well k="noBackgroundBadgeOutlineColor" label={t('Plain-Style Outline Color')} fallback="#000000" resetLabel={msg('Default shadow')} />
        </F>
        <F label={t('Outline Width (px)')}>
          <Range k="noBackgroundBadgeOutlineWidth" label={t('Outline Width (px)')} min={0} max={6} />
        </F>
        <OnOffField k="noBackgroundBadgeOutlineGlow" label={t('Soften the Outline Into a Glow')} wide
          hint={t('Fades outward instead of a hard edge.')} />
        <h4>{t('Logo Outline')}</h4>
        <F label={t('Logo Outline')} hint={t('Traces each rating logo, for artwork it would blend into.')}>
          <Well k="iconOutlineColor" label={t('Logo Outline')} fallback="#000000" resetLabel={msg('None')} />
        </F>
        <F label={t('Logo Outline Width (px)')}>
          <Range k="iconOutlineWidth" label={t('Logo Outline Width (px)')} min={0} max={6} placeholder={t('None')} />
        </F>
      </Fine>
    </Card>
  );
}

function AgeRating() {
  const t = useT();
  const { config } = useEdit();
  const style = config.ageRatingBadgeStyle;
  return (
    <Card title={t('Age Rating')} desc={t('Show content rating in corner')} toggle="ageRating">
      <SetRow label={t('Position')}>
        <SelectCtl k="ageRatingPos" label={t('Age Rating Position')} options={AGE_POS_OPTIONS} />
      </SetRow>
      <SetRow label={t('Placeholder Certificate')} layout="inline" hint={t('Draw NR where a title has no rating, so a grid keeps its shape.')}>
        <OnOff k="ageRatingPlaceholder" label={t('Placeholder Certificate')} />
      </SetRow>
      <Fine note={t('12 settings')}>
        <F label={t('Style')} wide><Choice k="ageRatingBadgeStyle" label={t('Age Rating Style')} options={AGE_STYLE_OPTIONS} /></F>
        <F label={t('Border Color (Accent)')}
          hint={style === 'plain' || style === 'media' ? t('Not drawn on the Plain or Media style.') : t('The tile color on the Tile style.')}>
          <Well k="ageRatingTileColor" label={t('Age Rating Border Color (Accent)')} fallback="#3355ff" resetLabel={msg('Default')} />
        </F>
        <F label={t('Background Opacity (%)')}>
          <Range k="ageRatingBackgroundOpacity" label={t('Age Rating Background Opacity (%)')} min={5} max={100} step={5} placeholder={t('Auto')} />
        </F>
        <BorderWidth k="ageRatingBorderWidth" label={t('Border')} />
        <F label={t('Label Color')}><Well k="ageRatingLabelColor" label={t('Age Rating Label Color')} fallback="#ffffff" resetLabel={msg('Per style')} /></F>
        <F label={t('Border Color')}><Well k="ageRatingBorderColor" label={t('Age Rating Border Color')} fallback="#ffffff" resetLabel={msg('Per style')} /></F>
        <F label={t('Border Opacity (%)')}>
          <Range k="ageRatingBorderOpacity" label={t('Age Rating Border Opacity (%)')} min={5} max={100} step={5} placeholder={t('Auto')} />
        </F>
        <ScaleOffset scale="ageRatingScale" x="ageRatingOffsetX" y="ageRatingOffsetY" min={50} max={300} />
      </Fine>
    </Card>
  );
}

/** Colors for genre families. Only families given a color get a row. */
function GenreFamilyColors() {
  const t = useT();
  const { config, update } = useEdit();
  const [families, setFamilies] = useState<GenreFamily[] | null>(null);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    let live = true;
    fetchGenreFamilies()
      .then(f => { if (live) setFamilies(f); })
      .catch(e => { console.warn('Could not load the genre families', e); if (live) setFailed(true); });
    return () => { live = false; };
  }, []);
  const set = (id: string, hex: string) => update('genreFamilyColors', { ...config.genreFamilyColors, [id]: hex });
  const clear = (id: string) => {
    const next = { ...config.genreFamilyColors };
    delete next[id];
    update('genreFamilyColors', next);
  };
  const list = families ?? [];
  const chosen = list.filter(f => config.genreFamilyColors[f.id] !== undefined);
  const rest = list.filter(f => config.genreFamilyColors[f.id] === undefined);
  return (
    <F label={t('Genre Family Colors')} wide
      hint={t('Give a family its own color. The rest follow the built-in palette.')}>
      <div className="families" data-field="genreFamilyColors">
        {families === null && !failed && <span className="sk-block fam-sk" aria-label={t('Loading the genre families')} role="status" />}
        {failed && <p className="hint" role="status">{t('The family list could not be loaded. Colors already set stay in the config.')}</p>}
        {chosen.map(f => (
          <div className="fam" key={f.id}>
            <span className="fam-name">{f.label.toUpperCase()}</span>
            <Well label={t('{family} color', { family: f.label })} fallback={f.accent} resetLabel={msg('Built-in default')}
              field={`genreFamilyColors.${f.id}`} value={config.genreFamilyColors[f.id]}
              onChange={v => (v ? set(f.id, v) : clear(f.id))} />
          </div>
        ))}
        {rest.length > 0 && (
          <SelectCtl field="genreFamilyColors" label={t('Add a Family')}
            options={[{ id: '', label: msg('Add a family…') }, ...rest.map(f => ({ id: f.id, label: f.label.toUpperCase() }))]}
            value="" onChange={id => { const f = rest.find(x => x.id === id); if (f) set(f.id, f.accent); }} />
        )}
      </div>
    </F>
  );
}

function Genre() {
  const t = useT();
  const { config, update } = useEdit();
  const count = config.genreBadgeMaxGenres ? String(config.genreBadgeMaxGenres) : 'default';
  const caseVal = orDefault(config.genreBadgeCase);
  const desc = (opts: readonly { id: string; desc?: string }[], id: string) => {
    const d = opts.find(o => o.id === id)?.desc;
    return d ? t(d) : undefined;
  };
  return (
    <Card title={t('Genre')} desc={t('Show primary genres on the artwork')} toggle="genre">
      <SetRow label={t('Position')}>
        <SelectCtl k="genrePos" label={t('Genre Position')} options={GENRE_POS_OPTIONS} />
      </SetRow>
      <SetRow label={t('Placeholder Genre Badge')} layout="inline" hint={t('Draw the media type where a title has no genres.')}>
        <OnOff k="genrePlaceholder" label={t('Placeholder Genre Badge')} />
      </SetRow>
      <Fine note={t('22 settings')}>
        <h4>{t('Content')}</h4>
        <F label={t('Display')} hint={config.genreBadgeMode === 'default'
          ? t('Lists up to three genre names.')
          : t('A glyph for the main genre. Clean and Tile stay text only.')}>
          <Choice k="genreBadgeMode" label={t('Genre Display')} options={GENRE_MODE_OPTIONS} />
        </F>
        <F label={t('Anime')} hint={desc(ANIME_GROUPING_OPTIONS, config.genreBadgeAnimeGrouping)}>
          <SelectCtl k="genreBadgeAnimeGrouping" label={t('Anime Grouping')} options={ANIME_GROUPING_OPTIONS} />
        </F>
        <F label={t('Label')} hint={desc(GENRE_LABEL_OPTIONS, config.genreBadgeLabel)}>
          <SelectCtl k="genreBadgeLabel" label={t('Genre Label')} options={GENRE_LABEL_OPTIONS} />
        </F>
        <F label={t('How Many Genres')} hint={desc(GENRE_COUNT_OPTIONS, count)}>
          <Choice field="genreBadgeMaxGenres" label={t('How Many Genres')} options={GENRE_COUNT_OPTIONS} value={count}
            onChange={v => update('genreBadgeMaxGenres', v === 'default' ? 0 : Number(v))} />
        </F>
        <F label={t('Case')} hint={desc(GENRE_CASE_OPTIONS, caseVal)}>
          <Choice field="genreBadgeCase" label={t('Genre Case')} options={GENRE_CASE_OPTIONS} value={caseVal}
            onChange={v => update('genreBadgeCase', fromDefault(v))} />
        </F>
        <OnOffField k="genreBadgeShortNames" label={t('Short Genre Names')} hint={t('Science Fiction reads Sci-Fi.')} />
        <h4>{t('Look')}</h4>
        <F label={t('Style')} wide><Choice k="genreBadgeStyle" label={t('Genre Style')} options={GENRE_STYLE_OPTIONS} /></F>
        <F label={t('Font')}><SelectCtl k="genreBadgeFont" label={t('Genre Badge Font')} options={BADGE_FONT_OPTIONS} /></F>
        <F label={t('Border and Accent Color')}
          hint={config.genreBadgeStyle === 'plain' ? t('Not drawn on the Plain style.') : t('The tile color on the Tile style.')}>
          <Well k="genreBadgeTileAccentColor" label={t('Genre Border and Accent Color')} fallback="#3355ff" resetLabel={msg('Auto')} />
        </F>
        <F label={t('Accent Stripe')} hint={desc(GENRE_ACCENT_OPTIONS, config.genreBadgeAccent)}>
          <SelectCtl k="genreBadgeAccent" label={t('Accent Stripe')} options={GENRE_ACCENT_OPTIONS} />
        </F>
        <F label={t('Background Opacity (%)')}>
          <Range k="genreBadgeBackgroundOpacity" label={t('Genre Background Opacity (%)')} min={5} max={100} step={5} />
        </F>
        <BorderWidth k="genreBadgeBorderWidth" label={t('Border')} />
        <F label={t('Label Color')}><Well k="genreBadgeLabelColor" label={t('Genre Label Color')} fallback="#ffffff" resetLabel={msg('By genre')} /></F>
        <F label={t('Border Color')}><Well k="genreBadgeBorderColor" label={t('Genre Border Color')} fallback="#ffffff" resetLabel={msg('Per style')} /></F>
        <OnOffField k="genreBadgeBorderSourceTint" label={t("Outline in the Genre's Color")}
          hint={t("The border takes the family's color while the label stays as set.")} />
        <F label={t('Border Opacity (%)')}>
          <Range k="genreBadgeBorderOpacity" label={t('Genre Border Opacity (%)')} min={5} max={100} step={5} placeholder={t('Auto')} />
        </F>
        <GenreFamilyColors />
        <h4>{t('Size and Place')}</h4>
        <ScaleOffset scale="genreBadgeScale" x="genreBadgeOffsetX" y="genreBadgeOffsetY" max={300} />
      </Fine>
    </Card>
  );
}

function ReleaseStatus() {
  const t = useT();
  const { config, update } = useEdit();
  const plain = config.releaseStatusBadgeStyle === 'plain';
  const caseVal = orDefault(config.releaseStatusCase);
  const caseDesc = RELEASE_CASE_OPTIONS.find(o => o.id === caseVal)?.desc;
  return (
    <Card title={t('Release Status')} desc={t('Mark films that are in cinemas or out on digital')} toggle="releaseStatus">
      <SetRow label={t('Position')}>
        <SelectCtl k="releaseStatusPos" label={t('Release Status Position')} options={SIX_POS_OPTIONS} />
      </SetRow>
      <SetRow label={t('Hide Once Out at Home')} layout="inline" hint={t('Show only In Cinemas and upcoming release dates.')}>
        <OnOff k="releaseStatusHideDigital" label={t('Hide Once Out at Home')} />
      </SetRow>
      <SetRow label={t('Prefer Disc')} layout="inline" hint={t('Show the disc release over digital: its date while it is ahead, then On Disc for 180 days.')}>
        <OnOff k="releaseStatusPreferDisc" label={t('Prefer Disc')} />
      </SetRow>
      <Fine note={t('15 settings')}>
        <h4>{t('Text')}</h4>
        <F label={t('Font')}><SelectCtl k="releaseStatusFont" label={t('Release Status Font')} options={BADGE_FONT_OPTIONS} /></F>
        <F label={t('Case')} hint={caseDesc ? t(caseDesc) : undefined}>
          <Choice field="releaseStatusCase" label={t('Release Status Case')} options={RELEASE_CASE_OPTIONS} value={caseVal}
            onChange={v => update('releaseStatusCase', fromDefault(v))} />
        </F>
        <F label={t('Date Format')} wide hint={t('How an upcoming release date reads.')}>
          <Choice field="releaseStatusDateFormat" label={t('Date Format')} options={RELEASE_DATE_FORMAT_OPTIONS}
            value={orDefault(config.releaseStatusDateFormat)} onChange={v => update('releaseStatusDateFormat', fromDefault(v))} />
        </F>
        <F label={t('Label Color')}><Well k="releaseStatusLabelColor" label={t('Release Status Label Color')} fallback="#38bdf8" resetLabel={msg('By status')} /></F>
        <h4>{t('Look')}</h4>
        <F label={t('Style')} wide hint={t('Accent keeps the colored border that marks cinema and digital releases.')}>
          <Choice k="releaseStatusBadgeStyle" label={t('Release Status Style')} options={RELEASE_STATUS_STYLE_OPTIONS} />
        </F>
        <F label={t('Border Color (Accent)')} hint={plain ? t('Not drawn on the Plain style.') : t('The tile color on the Tile style.')}>
          <Well k="releaseStatusTileColor" label={t('Release Status Border Color (Accent)')} fallback="#38bdf8" resetLabel={msg('Auto')} />
        </F>
        <F label={t('Background Opacity (%)')}>
          <Range k="releaseStatusBackgroundOpacity" label={t('Release Status Background Opacity (%)')} min={5} max={100} step={5} />
        </F>
        <BorderWidth k="releaseStatusBorderWidth" label={t('Border')} />
        <F label={t('Border Color')}><Well k="releaseStatusBorderColor" label={t('Release Status Border Color')} fallback="#38bdf8" resetLabel={msg('By status')} /></F>
        <F label={t('Border Opacity (%)')}>
          <Range k="releaseStatusBorderOpacity" label={t('Release Status Border Opacity (%)')} min={5} max={100} step={5} />
        </F>
        <h4>{t('Size and Place')}</h4>
        <ScaleOffset scale="releaseStatusScale" x="releaseStatusOffsetX" y="releaseStatusOffsetY" />
      </Fine>
    </Card>
  );
}

function TopRated({ off }: { off: boolean }) {
  const t = useT();
  return (
    <Card title={t('Top Rated')} desc={t('Mark films in the top-rated ranking')} toggle="topRated" toggleDisabled={off}>
      <SetRow label={t('Position')}>
        <SelectCtl k="topRatedPos" label={t('Top Rated Position')} options={SIX_POS_OPTIONS} />
      </SetRow>
      {off && (
        <div className="set stack">
          <div className="notice warn">
            <span className="ico"><Icon name="i-warn" /></span>
            <div>
              <h3>{t('Not Enabled on This Instance')}</h3>
              <p>{t('Whoever runs it can switch it on with XRDB_IMDB_TOP_RATED and the IMDb dataset. Your choice is kept.')}</p>
            </div>
          </div>
        </div>
      )}
      <Fine note={t('5 settings')}>
        <F label={t('Style')} wide><Choice k="topRatedBadgeStyle" label={t('Top Rated Style')} options={TOP_RATED_STYLE_OPTIONS} /></F>
        <F label={t('Border Color (Accent)')} hint={t('The tile color on the Tile style.')}>
          <Well k="topRatedTileColor" label={t('Top Rated Border Color (Accent)')} fallback="#3355ff" resetLabel={msg('Default')} />
        </F>
        <ScaleOffset scale="topRatedScale" x="topRatedOffsetX" y="topRatedOffsetY" />
      </Fine>
    </Card>
  );
}

function Awards() {
  const t = useT();
  return (
    <Card title={t('Awards')} desc={t('Oscar and Emmy wins or nominations')} toggle="awards">
      <SetRow label={t('Position')}>
        <SelectCtl k="awardsPos" label={t('Awards Position')} options={SIX_POS_OPTIONS} />
      </SetRow>
      <Fine note={t('4 settings')}>
        <BorderWidth k="awardsBorderWidth" label={t('Border')} />
        <ScaleOffset scale="awardsScale" x="awardsOffsetX" y="awardsOffsetY" />
      </Fine>
    </Card>
  );
}

function Stinger() {
  const t = useT();
  return (
    <Card title={t('Stinger')} desc={t('A scene after or during the credits')} toggle="stinger">
      <SetRow label={t('Position')}>
        <SelectCtl k="stingerPos" label={t('Stinger Position')} options={SIX_POS_OPTIONS} />
      </SetRow>
      <Fine note={t('3 settings')}>
        <ScaleOffset scale="stingerScale" x="stingerOffsetX" y="stingerOffsetY" />
      </Fine>
    </Card>
  );
}

function Studio() {
  const t = useT();
  const { config, update } = useEdit();
  return (
    <Card title={t('Studio')} desc={t('The logo of the studio behind a movie, or the network behind a show. TMDB lists the studios and misses a few, such as A24 on Hereditary.')} toggle="studio">
      <SetRow label={t('Position')} hint={t('Auto is the top left.')}>
        <SelectCtl k="studioPos" label={t('Studio Position')} options={SIX_POS_OPTIONS} />
      </SetRow>
      <SetRow label={t('Style')} layout="stack" hint={t('Plain drops the background and draws just the logos.')}>
        <Choice k="studioStyle" label={t('Studio Style')} options={LOGO_STYLE_OPTIONS} />
      </SetRow>
      <SetRow label={t('Show Two')} layout="inline" hint={t('Adds a second studio or network when there is one.')}>
        <OnOff field="studioMax" label={t('Show Two Studios')} value={config.studioMax === 2}
          onChange={v => update('studioMax', v ? 2 : 0)} />
      </SetRow>
      <Fine note={t('3 settings')}>
        <ScaleOffset scale="studioScale" x="studioOffsetX" y="studioOffsetY" />
      </Fine>
    </Card>
  );
}

function Trending() {
  const t = useT();
  return (
    <Card title={t('Trending')} desc={t('A badge for titles trending today')} toggle="trending">
      <SetRow label={t('Trending Style')}>
        <SelectCtl k="trendingStyle" label={t('Trending Style')} options={TREND_STYLE_OPTIONS} />
      </SetRow>
      <Fine note={t('8 settings')}>
        <F label={t('Surface')} wide hint={t('Shared with Trending Rank. Plain drops the surface; Pill draws the rank as a capsule.')}>
          <Choice k="trendingTagStyle" label={t('Trending Surface')} options={TREND_TAG_STYLE_OPTIONS} />
        </F>
        <F label={t('Position')}><SelectCtl k="trendingPos" label={t('Trending Position')} options={SIX_POS_OPTIONS} /></F>
        <F label={t('Text Color')}><Well k="trendingTextColor" label={t('Trending Text Color')} fallback="#fff4ee" resetLabel={msg('Default')} /></F>
        <F label={t('Border Color')}><Well k="trendingAccentColor" label={t('Trending Border Color')} fallback="#ff7e2a" resetLabel={msg('Default')} /></F>
        <F label={t('Tile Color')}><Well k="trendingTileColor" label={t('Trending Tile Color')} fallback="#12141a" resetLabel={msg('Dark')} /></F>
        <ScaleOffset scale="trendingScale" x="trendingOffsetX" y="trendingOffsetY" />
      </Fine>
    </Card>
  );
}

function TrendingRank() {
  const t = useT();
  return (
    <Card title={t('Trending Rank')} desc={t("A tab with the title's place today, like #9 Today")} toggle="trendingRank">
      <SetRow label={t('Rank Position')}>
        <Choice k="trendingRankPos" label={t('Trending Rank Position')} options={TRENDING_RANK_POS_OPTIONS} />
      </SetRow>
      <SetRow label={t('Rank Size (%)')} hint={t('At 100 the tab is half the artwork wide.')}>
        <Range k="trendingRankScale" label={t('Rank Size (%)')} min={50} max={200} step={5} />
      </SetRow>
      <Fine note={t('4 settings')}>
        <F label={t('Rank Background Opacity (%)')}>
          <Range k="trendingRankBackgroundOpacity" label={t('Rank Background Opacity (%)')} min={5} max={100} step={5} />
        </F>
        <BorderWidth k="trendingRankBorderWidth" label={t('Border')} />
        <F label={t('Border Color')} hint={t('Pill surface only.')}>
          <Well k="trendingRankBorderColor" label={t('Trending Rank Border Color')} fallback="#ff7e2a" resetLabel={msg('Default')} />
        </F>
        <F label={t('Border Opacity (%)')}>
          <Range k="trendingRankBorderOpacity" label={t('Trending Rank Border Opacity (%)')} min={5} max={100} step={5} />
        </F>
      </Fine>
    </Card>
  );
}

export function BadgesSection({ features }: { features?: InstanceFeatures }) {
  // Greyed only on an explicit false: an older instance omits the key.
  const topRatedOff = features?.imdbTopRated === false;
  return (
    <>
      <EveryBadge />
      <AgeRating />
      <Genre />
      <ReleaseStatus />
      <TopRated off={topRatedOff} />
      <Awards />
      <Stinger />
      <Studio />
      <Trending />
      <TrendingRank />
    </>
  );
}
