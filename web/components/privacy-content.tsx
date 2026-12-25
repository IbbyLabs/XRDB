'use client';

import { BRAND_PRIVACY_EMAIL, BRAND_DISCORD_DM_URL } from '@/lib/brand';
import { useT, useRich } from '@/lib/i18n';
import type { RichTags } from '@/lib/i18n';
import { ReadPage } from './v4/pages/read';

const LAST_UPDATED = '25 December 2026';

const CONTACT: RichTags = {
  email: c => <a href={`mailto:${BRAND_PRIVACY_EMAIL}`}>{c}</a>,
  dm: c => <a href={BRAND_DISCORD_DM_URL} target="_blank" rel="noreferrer">{c}</a>,
};

export function PrivacyContent() {
  const t = useT();
  const rich = useRich();
  return (
    <ReadPage
      title={t('Privacy')}
      lede={t('What XRDB stores, what it sends to other services, and how to remove it.')}
      note={t('Last updated {date}.', { date: LAST_UPDATED })}
      sections={[
        { id: 'who', title: t('Who This Covers'), body: (
          <>
              <p>{t('This policy covers XRDB at extendedratings.com, which IbbyLabs runs. An XRDB instance run by someone else, such as a self-hosted one, keeps its data on that operator’s server and under their control.')}</p>
              <p>{t('XRDB has no user accounts. It does not ask for your name or email address, sets no cookies, and runs no analytics or advertising.')}</p>
        
          </>
        ) },
        { id: 'profiles', title: t('Profiles'), body: (
          <>
              <p>{t('Saving a profile stores your artwork settings, its name and alias if you give them, the title the configurator opens it on, and when it was created and last changed.')}</p>
              <p>{t('The profile password is stored only as a bcrypt hash, so XRDB cannot read it back.')}</p>
              <p>{t('API keys you add for rating and artwork services are encrypted before they are stored, are used only for that profile’s artwork, and are never sent back to the browser.')}</p>
              <p>{t('Anyone with a profile’s ID or alias can render artwork with it. The password protects changes and deletion, not viewing.')}</p>
              <p>{t('A profile is kept until it is deleted. If an owner is locked out, the instance operator can set a new password, which also clears the profile’s API keys.')}</p>
        
          </>
        ) },
        { id: 'trakt', title: t('Watched Progress'), body: (
          <>
              <p>{t('Linking Trakt is optional. It is used only to draw a watched-progress bar on the owner’s posters, and needs a profile with a password.')}</p>
              <p>{t('Linking uses Trakt’s device sign-in: you enter a code at Trakt and approve XRDB there. XRDB never sees your Trakt password.')}</p>
              <p>{t('XRDB stores the access and refresh tokens Trakt issues with the profile, encrypted with AES-256-GCM. They are never included in the profile’s settings, an export, or any response from XRDB.')}</p>
              <p>{t('XRDB only reads from Trakt: the movies and episodes you have watched, and the movies you have paused part-way through. It never writes to your Trakt account, so it adds no history, check-ins, ratings or lists.')}</p>
              <p>{t('Your progress is kept only in the server’s memory and refreshed every few minutes while your posters load. It is never written to the database. Posters drawn with a bar are cached like other artwork.')}</p>
              <p>{t('You can read your progress from MDBList instead. XRDB then uses the MDBList key saved on your profile to read what you have watched and paused there, and never changes anything on your MDBList account. Choose Trakt again, or turn the bar off, to stop.')}</p>
              <p>{t('The bar only appears on artwork links that use the profile’s ID. Its alias, shared links and the configurator preview never show it.')}</p>
              <p>{t('Anyone with your profile’s ID link can see your watched progress on its posters, so share the alias, not the ID.')}</p>
              <p>{t('To unlink, press Unlink Trakt in the configurator’s Info and Progress section. XRDB asks Trakt to revoke the token and deletes its copy. You can also revoke XRDB’s access from your Trakt account settings.')}</p>
              <p>{t('XRDB uses Trakt but is not endorsed or certified by Trakt.')}</p>
        
          </>
        ) },
        { id: 'cache', title: t('Cached Artwork'), body: (
          <>
              <p>{t('XRDB caches the artwork it renders, in memory and on disk, under a one-way digest of the title, the image type and the look. Cached artwork is kept for up to 72 hours by default and is rendered again when next requested.')}</p>
              <p>{t('Ratings and other title details are cached per title, not per person.')}</p>
        
          </>
        ) },
        { id: 'logs', title: t('Request Logs'), body: (
          <>
              <p>{t('Each request writes one line to the server log: the time, the requesting address, the path, the query string with keys, tokens and passwords replaced, the status, size and duration of the response, and the user agent, cut to 120 characters.')}</p>
              <p>{t('Logs roll over by size and are cleared whenever XRDB is updated, so they are usually kept for about two days.')}</p>
              <p>{t('Profile events, such as linking or unlinking Trakt, are logged with the profile ID. Requests per address are counted in memory to enforce rate limits.')}</p>
        
          </>
        ) },
        { id: 'services', title: t('Other Services'), body: (
          <>
              <p>{t('To build artwork, the server asks outside services for a title’s artwork, ratings and details, such as TMDB, Fanart.tv, MDBList, OMDb, Trakt, SIMKL, AniList, Kitsu, MyAnimeList, AlloCiné, Filmweb, Wikidata and PMDB. These requests name the title and carry XRDB’s API key, or your own if your profile has one. They do not include your address or anything else about you.')}</p>
              <p>{t('XRDB also asks MediUX for artwork. When you choose artwork for a title, your browser loads the previews straight from TMDB, Fanart.tv and MediUX, so those services see your IP address. Your choices are saved with your profile.')}</p>
              <p>{t('For a profile with watched progress on, XRDB reads your progress from Trakt with your token, or from MDBList with your key, as described above.')}</p>
              <p>{t('The one-click AIOMetadata install sends your AIOMetadata ID and password to the AIOMetadata instance you choose, to add XRDB’s artwork links to your configuration there. XRDB does not store them.')}</p>
              <p>{t('The hosted instance is served through Cloudflare, so your requests pass through Cloudflare on their way to XRDB.')}</p>
        
          </>
        ) },
        { id: 'browser', title: t('In Your Browser'), body: (
          <>
              <p>{t('The configurator keeps some settings in your browser’s storage: the theme, the interface language, recently opened profiles, pinned titles, and the work in progress in the current tab.')}</p>
              <p>{t('With Remember on this device turned on, it also keeps profile passwords and the instance key there. Turning it off removes them.')}</p>
        
          </>
        ) },
        { id: 'delete', title: t('Deleting Your Data'), body: (
          <>
              <p>{t('Open the profile in the configurator’s Profile section, press Delete, then press again to confirm. A password-protected profile needs its password.')}</p>
              <p>{t('Deleting also disconnects Trakt: XRDB asks Trakt to revoke the token, then removes the profile, its API keys and its Trakt tokens from the database. Artwork already cached for the profile expires on its own.')}</p>
        
          </>
        ) },
        { id: 'contact', title: t('Contact'), body: (
          <>
              <p>{rich('For questions about your data, or anything you cannot do yourself, email <email>team@ibbylabs.dev</email> or <dm>message Ibby on Discord</dm>.', CONTACT)}</p>
        
          </>
        ) },
      ]}
    />
  );
}
