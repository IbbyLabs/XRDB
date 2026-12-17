'use client';

import { useT } from '@/lib/i18n';
import { msg } from '@/lib/i18n-msg';
import type { MediaType } from '@/lib/api';
import {
  ARTWORK_OPTIONS, TEXT_PREF_OPTIONS, LANG_OPTIONS, ORIGINAL_LANGUAGE, LOGO_SHADOW_STYLE_OPTIONS,
} from '../configurator-types';
import {
  Card, F, Fine, NumInput, OnOff, OnOffField, Range, SelectCtl, SetRow, Choice, Well, useEdit, type Option,
} from './controls';
import { ChosenArtworkCard } from './artwork-picker';

/** v3's sources plus Kitsu and MediUX, which the renderer accepts and v3 never offered. */
const SOURCES: readonly (Option & { desc?: string })[] = [
  ...ARTWORK_OPTIONS,
  { id: 'kitsu', label: 'Kitsu', desc: msg('Kitsu anime artwork, for anime titles'), field: 'artworkSource#kitsu' },
  { id: 'mediux', label: 'MediUX', desc: msg('MediUX community sets'), field: 'artworkSource#mediux' },
];
const PER_TYPE: readonly Option[] = [{ id: '', label: msg('Default') }, ...SOURCES.map(({ id, label }) => ({ id, label }))];
const RANDOM_TEXT: readonly Option[] = [
  { id: 'any', label: msg('Any') }, { id: 'text', label: msg('With text') }, { id: 'textless', label: msg('Textless') },
];
const RANDOM_LANG: readonly Option[] = [{ id: 'any', label: msg('Any') }, { id: 'requested', label: msg('Requested only') }];
const RANDOM_FALLBACK: readonly Option[] = [{ id: 'best', label: msg('Best rated') }, { id: 'original', label: msg('Original pick') }];
const EPISODE_ART: readonly Option[] = [
  { id: 'still', label: msg('Episode still') }, { id: 'series', label: msg('Series artwork') },
  { id: 'streaming', label: msg('Streaming thumbnail') },
];
const LOGO_BG: readonly Option[] = [{ id: 'transparent', label: msg('Transparent') }, { id: 'dark', label: msg('Dark panel') }];
const FALLBACK_LANGS: readonly Option[] = [
  { id: '', label: msg('None') }, ...LANG_OPTIONS.filter(o => o.id !== ORIGINAL_LANGUAGE),
];

/** "Portuguese (BR)" for pt-BR; a code with no listed language shows as written. */
function langLabel(code: string, t: (s: string) => string): string {
  const [base, region] = code.split('-');
  const known = LANG_OPTIONS.find(o => o.id === base.toLowerCase());
  return known && region ? `${t(known.label)} (${region.toUpperCase()})` : code.toUpperCase();
}

export function ArtworkSection({ mediaType, goToProfile }: { mediaType: MediaType; goToProfile: () => void }) {
  const t = useT();
  const { config, update } = useEdit();
  const sourceDesc = SOURCES.find(o => o.id === config.artworkSource)?.desc;
  const textDesc = TEXT_PREF_OPTIONS.find(o => o.id === config.textPreference)?.desc;
  // A language set by hand (pt-BR) has to appear in the list or it reads blank.
  const langOptions: readonly Option[] = LANG_OPTIONS.some(o => o.id === config.language) || !config.language
    ? LANG_OPTIONS
    : [{ id: config.language, label: langLabel(config.language, t) }, ...LANG_OPTIONS];
  const langHint = config.language === ORIGINAL_LANGUAGE
    ? t('Artwork in whichever language each title was made in.')
    : config.fallbackLanguage
      ? t('Preferred language for artwork, then the fallback below.')
      : t('Preferred language for artwork, falling back to English.');
  const notPoster = mediaType !== 'poster';
  const episodic = mediaType === 'thumbnail' || mediaType === 'backdrop';
  const random = config.artworkSource === 'random';

  return (
    <>
      <Card title={t('Artwork Source')} desc={t('Where the image comes from')}>
        <SetRow label={t('Artwork Source')} hint={sourceDesc ? t(sourceDesc) : undefined}>
          <SelectCtl k="artworkSource" label={t('Artwork Source')} options={SOURCES} />
        </SetRow>
        <SetRow label={t('Per Type Artwork Source')} layout="stack"
          hint={t('Override the source for films, TV or anime. Default follows the source above.')}>
          <div className="fgrid three flush">
            <F label={t('Movies')}><SelectCtl k="artworkSourceMovie" label={t('Movies')} options={PER_TYPE} /></F>
            <F label={t('Series')}><SelectCtl k="artworkSourceSeries" label={t('Series')} options={PER_TYPE} /></F>
            <F label={t('Anime')}><SelectCtl k="artworkSourceAnime" label={t('Anime')} options={PER_TYPE} /></F>
          </div>
        </SetRow>
        <SetRow label={t('Episode Artwork')} tag={t('Backdrop and Thumbnail')}
          hint={episodic
            ? t('What a TV episode uses: its own still, the series artwork, or the streaming thumbnail.')
            : t('Switch the preview to Backdrop or Thumbnail to change this.')}>
          <SelectCtl k="episodeArtworkMode" label={t('Episode Artwork')} options={EPISODE_ART} disabled={!episodic} />
        </SetRow>
        <Fine title={t('Random Filters')} note={random ? t('7 settings') : t('Only with Random')}>
          <F label={t('Text')}><SelectCtl k="randomPosterText" label={t('Text')} options={RANDOM_TEXT} /></F>
          <F label={t('Language')}><SelectCtl k="randomPosterLanguage" label={t('Random language')} options={RANDOM_LANG} /></F>
          <F label={t('Min Votes')}><NumInput k="randomPosterMinVoteCount" label={t('Min Votes')} min={0} /></F>
          <F label={t('Min Score')}><NumInput k="randomPosterMinVoteAverage" label={t('Min Score')} min={0} max={10} step={0.5} /></F>
          <F label={t('Min Width')}><NumInput k="randomPosterMinWidth" label={t('Min Width')} min={0} /></F>
          <F label={t('Min Height')}><NumInput k="randomPosterMinHeight" label={t('Min Height')} min={0} /></F>
          <F label={t('Fallback')} hint={t('When nothing passes the filters.')} wide>
            <SelectCtl k="randomPosterFallback" label={t('Fallback')} options={RANDOM_FALLBACK} />
          </F>
        </Fine>
      </Card>

      <ChosenArtworkCard goToProfile={goToProfile} />

      <Card title={t('Language and Text')} desc={t('Which artwork is picked for each title')}>
        <SetRow label={t('Language')} hint={langHint}>
          <SelectCtl k="language" label={t('Language')} options={langOptions} />
        </SetRow>
        <SetRow label={t('Fallback Language')} hint={t('Tried when a title has no artwork in the language above, before English.')}>
          <SelectCtl k="fallbackLanguage" label={t('Fallback Language')} options={FALLBACK_LANGS} />
        </SetRow>
        <SetRow label={t('Logos: This Country Only')} layout="inline"
          hint={t('Only use a logo in your language if it was made for your country (the provider country, or the region in the language). Otherwise the fallback language, then English, then a textless logo.')}>
          <OnOff k="logoCountryOnly" label={t('Logos: This Country Only')} />
        </SetRow>
        <SetRow label={t('Country')}
          hint={t("Picks regional artwork, the streaming services shown and which region's release date the badge reads. Blank uses the default.")}>
          <input className="input short" data-field="providersCountry" type="text" maxLength={2}
            placeholder="US" aria-label={t('Country')} value={config.providersCountry}
            autoComplete="off" spellCheck={false}
            onChange={e => update('providersCountry', e.target.value.toUpperCase().slice(0, 2))} />
        </SetRow>
        <SetRow label={t('Text on Poster')} hint={textDesc ? t(textDesc) : undefined}>
          <SelectCtl k="textPreference" label={t('Text on Poster')} options={TEXT_PREF_OPTIONS} />
        </SetRow>
        <SetRow label={t('Use Backdrop as Poster')} tag={t('Poster Only')} layout="inline"
          hint={notPoster ? t('Switch the preview to Poster to change this.') : t('Center-crop the backdrop image instead of the standard poster.')}>
          <OnOff k="backdropAsPoster" label={t('Use Backdrop as Poster')} disabled={notPoster} />
        </SetRow>
        <SetRow label={t('Backdrop Logo')} layout="inline" hint={t('Overlay the title logo on the backdrop.')}>
          <OnOff k="backdropLogo" label={t('Backdrop Logo')} />
        </SetRow>
        <SetRow label={t('Logo Background')} tag={t('Logo Only')}
          hint={mediaType === 'logo'
            ? t('A dark panel fills the transparent canvas so a light wordmark reads on a pale background.')
            : t('Switch the preview to Logo to change this.')}>
          <SelectCtl k="logoBackground" label={t('Logo Background')} options={LOGO_BG} disabled={mediaType !== 'logo'} />
        </SetRow>
      </Card>

      <Card title={t('Title Logo')} desc={t('Shows when Text on Poster is Clean, or the backdrop is the poster')}>
        <Fine note={t('21 settings')}>
          <h4>{t('Size and Place')}</h4>
          <F label={t('Width (%)')} hint={t('Share of the artwork width the logo may fill.')}>
            <Range k="logoWidth" label={t('Width (%)')} min={10} max={100} step={5} />
          </F>
          <F label={t('Height (%)')} hint={t('Aspect ratio is kept, so it never stretches.')}>
            <Range k="logoHeight" label={t('Height (%)')} min={5} max={60} step={5} />
          </F>
          <F label={t('Position (%)')} hint={t('How far down the artwork the logo sits.')}>
            <Range k="logoPos" label={t('Position (%)')} min={1} max={100} />
          </F>
          <F label={t('Bottom Margin (%)')} hint={t('Pins the lower edge this far above the bottom.')}>
            <Range k="logoBottomMargin" label={t('Bottom Margin (%)')} min={1} max={40} />
          </F>
          <F hint={t('A bigger logo grows upward instead of both ways.')}>
            <div className="onoffrow"><span>{t('Anchor to Bottom')}</span>
              <OnOff field="logoAnchor" label={t('Anchor to Bottom')} value={config.logoAnchor === 'bottom'}
                onChange={v => update('logoAnchor', v ? 'bottom' : '')} />
            </div>
          </F>
          <OnOffField k="logoFrost" label={t('Blur Behind Logo')} hint={t('A frosted panel behind the logo.')} />
          <h4>{t('Shadow')}</h4>
          <F label={t('Shadow Style')} wide>
            <Choice k="logoShadowStyle" label={t('Shadow Style')} options={LOGO_SHADOW_STYLE_OPTIONS} />
          </F>
          <F label={t('Shadow Spread (%)')}><Range k="logoScrimSize" label={t('Shadow Spread (%)')} min={0} max={200} step={10} /></F>
          <F label={t('Shadow Strength (%)')}><Range k="logoScrimOpacity" label={t('Shadow Strength (%)')} min={0} max={100} step={5} /></F>
          <F label={t('Shadow Offset X (px)')} hint={t("Leave both offsets blank for the style's own drop.")}>
            <Range k="logoShadowOffsetX" label={t('Shadow Offset X (px)')} min={-200} max={200} />
          </F>
          <F label={t('Shadow Offset Y (px)')}><Range k="logoShadowOffsetY" label={t('Shadow Offset Y (px)')} min={-200} max={200} /></F>
          <F label={t('Shadow Color')}><Well k="logoShadowColor" label={t('Shadow Color')} fallback="#000000" resetLabel={msg('Black')} /></F>
          <h4>{t('Fades and Blurs')}</h4>
          <F label={t('Bottom Fade Height (%)')}><Range k="bottomFadeHeight" label={t('Bottom Fade Height (%)')} min={1} max={100} step={5} placeholder={t('Off')} /></F>
          <F label={t('Bottom Fade Opacity (%)')}><Range k="bottomFadeOpacity" label={t('Bottom Fade Opacity (%)')} min={1} max={100} step={5} placeholder="80" /></F>
          <F label={t('Bottom Fade Color')}><Well k="bottomFadeColor" label={t('Bottom Fade Color')} fallback="#000000" resetLabel={msg('Black')} /></F>
          <F label={t('Bottom Blur Height (%)')}><Range k="bottomBlurHeight" label={t('Bottom Blur Height (%)')} min={1} max={100} step={5} placeholder={t('Off')} /></F>
          <F label={t('Bottom Blur Strength')}><Range k="bottomBlurStrength" label={t('Bottom Blur Strength')} min={1} max={100} step={5} placeholder="50" /></F>
          <F label={t('Bottom Blur Feather (%)')}><Range k="bottomBlurFeather" label={t('Bottom Blur Feather (%)')} min={0} max={100} step={5} zeroIsDefault={false} /></F>
          <F label={t('Top Blur Height (%)')}><Range k="topBlurHeight" label={t('Top Blur Height (%)')} min={1} max={100} step={5} placeholder={t('Off')} /></F>
          <F label={t('Top Blur Strength')}><Range k="topBlurStrength" label={t('Top Blur Strength')} min={1} max={100} step={5} placeholder="50" /></F>
          <F label={t('Top Blur Feather (%)')}><Range k="topBlurFeather" label={t('Top Blur Feather (%)')} min={0} max={100} step={5} zeroIsDefault={false} /></F>
        </Fine>
      </Card>
    </>
  );
}
