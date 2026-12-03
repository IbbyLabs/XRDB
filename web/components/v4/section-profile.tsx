'use client';

import { useRef } from 'react';
import { useT } from '@/lib/i18n';
import { isRemembering } from '@/lib/remember';
import { PROVIDER_KEY_FIELDS, type ProfileSession } from '../profile-panel';
import type { ConfiguratorState } from '../configurator-state';
import { CopyRow } from './section-install';
import { Icon } from './icons';

const KEY_FIELDS: readonly { id: string; label: string; placeholder?: string; field?: string }[] = [
  ...PROVIDER_KEY_FIELDS,
  { id: 'mediux', label: 'MediUX', field: 'providerKeys#mediux' },
];

function SignedOut({ pr }: { pr: ProfileSession }) {
  const t = useT();
  const fileRef = useRef<HTMLInputElement>(null);
  const needsPw = pr.needsPasswordFor && pr.needsPasswordFor === pr.loadKey.trim();
  return (
    <>
      <section className="panel" aria-labelledby="signin-head" data-field="action:signIn">
        <div className="card-head"><div><h2 id="signin-head">{t('Sign In')}</h2><p>{t('Open a profile you made. One made before usernames signs in with its ID.')}</p></div></div>
        <form className="set stack" onSubmit={e => { e.preventDefault(); void pr.handleLoad(); }}>
          <div className="fgrid flush">
            <label className="f"><span className="label">{t('Username')}</span>
              <input className="input" data-field="input:loadKey" value={pr.loadKey} onChange={e => pr.setLoadKey(e.target.value)}
                placeholder={t('username or profile ID')} spellCheck={false} autoComplete="username" />
            </label>
            <label className="f"><span className="label">{needsPw ? t('Password, Required for This Profile') : t('Password')}</span>
              <input id={`${pr.uid}-loadpw`} className="input" type="password" data-field="input:loadPassword" value={pr.loadPassword}
                onChange={e => pr.setLoadPassword(e.target.value)} autoComplete="current-password" />
            </label>
          </div>
          <button type="submit" className="btn btn-ink start" disabled={pr.busy} data-field="action:signInButton">
            <Icon name="i-user" />{pr.busy ? t('Signing In…') : t('Sign In')}
          </button>
        </form>
        {pr.recents.length > 0 && (
          <div className="set stack" data-field="action:recentProfiles">
            <div><b>{t('Recent on This Browser')}</b><p className="hint">{t('Password-protected profiles still need their password above.')}</p></div>
            <div className="chipset">
              {pr.recents.map(r => (
                <button key={r.key} type="button" onClick={() => void pr.handleLoad(r.key)} disabled={pr.busy}
                  title={t('Load "{name}" ({key})', { name: r.name, key: r.key })}>{r.name}</button>
              ))}
            </div>
          </div>
        )}
      </section>

      <section className="panel" aria-labelledby="new-head">
        <div className="card-head"><div><h2 id="new-head">{t('New Here?')}</h2><p>{t('Pick a username and a password, and the settings you have now are saved under them.')}</p></div></div>
        <form className="set stack" onSubmit={e => { e.preventDefault(); void pr.handleCreate(); }}>
          <div className="fgrid flush">
            <label className="f"><span className="label">{t('Username')}</span>
              <input className="input" data-field="input:registerUsername" data-register-username value={pr.alias}
                onChange={e => pr.setAlias(e.target.value.toLowerCase())} placeholder="myposters" spellCheck={false} autoComplete="username" />
              <span className="hint">{t('3 to 32 lowercase letters. It becomes your config key.')}</span>
            </label>
            <label className="f"><span className="label">{t('Password')}</span>
              <input className="input" type="password" data-field="input:registerPassword" value={pr.password}
                onChange={e => pr.setPassword(e.target.value)} autoComplete="new-password" />
              <span className="hint">{t('Protects your profile from edits, and any profile you import.')}</span>
            </label>
          </div>
          <div className="row-acts">
            <button type="submit" className="btn btn-ink" disabled={pr.busy} data-field="action:createProfile">
              {pr.busy ? t('Creating…') : t('Create Profile')}
            </button>
            <button type="button" className="btn btn-tint" disabled={pr.busy} data-field="action:importFromFile"
              aria-label={t('Import a profile from a JSON file')} onClick={() => fileRef.current?.click()}>
              {t('Import From File')}
            </button>
          </div>
          <input ref={fileRef} type="file" accept="application/json,.json" hidden
            onChange={e => { const file = e.target.files?.[0]; if (file) void pr.handleImportFile(file); e.target.value = ''; }} />
        </form>
      </section>

      <section className="panel" aria-labelledby="v2-head">
        <div className="card-head"><div><h2 id="v2-head">{t('Coming From v2?')}</h2><p>{t('Paste an old artwork URL, its query string or the config JSON, then save it as a profile.')}</p></div></div>
        <div className="set stack">
          <textarea className="input legacy" data-field="input:legacyV2" value={pr.legacyInput} spellCheck={false} autoComplete="off"
            aria-label={t('v2 artwork URL or config')} placeholder="https://old-host/poster/imdb:tt0816692.jpg?posterRatings=imdb,tomatoes&lang=en"
            aria-invalid={pr.migrateError ? true : undefined}
            onChange={e => { pr.setLegacyInput(e.target.value); pr.setMigrateError(''); }} />
          {pr.migrateError && (
            <p className="hint warn-text" role="alert">{pr.migrateError} {t('Copy the whole URL, including everything after the question mark.')}</p>
          )}
          {pr.migrateResult && !pr.migrateError && (
            <p className="hint" role="status">
              {pr.migrateResult.read === 1 ? t('Brought 1 setting across.') : t('Brought {n} settings across.', { n: pr.migrateResult.read })}
              {' '}{pr.migrateResult.carriedUntouched?.length
                ? t('{n} had no match and were left off: {list}.', { n: pr.migrateResult.carriedUntouched.length, list: pr.migrateResult.carriedUntouched.join(', ') })
                : t('Everything had a match.')}
            </p>
          )}
          <button type="button" className="btn btn-tint start" data-field="action:convertV2"
            disabled={pr.migrating || !pr.legacyInput.trim()} onClick={() => void pr.handleMigrate()}>
            {pr.migrating ? t('Converting…') : t('Convert')}
          </button>
        </div>
      </section>
    </>
  );
}

function SignedIn({ pr, s }: { pr: ProfileSession; s: ConfiguratorState }) {
  const t = useT();
  const loaded = s.loadedProfile!;
  const name = loaded.name || loaded.alias || loaded.id;
  const state = pr.locked ? t('Locked') : pr.reattaching ? t('Reconnecting…') : pr.isDirty ? (pr.saveError ? t('Not Saved') : t('Saving…')) : t('Saved');
  const detail = pr.locked
    ? t('Nothing is being saved. {reason}', { reason: isRemembering() ? t('Enter the password once and this device remembers it.') : t('Your password is not kept after a page reload.') })
    : pr.isDirty && pr.saveError
      ? t('Not saved: {error}', { error: pr.saveError.replace(/\.?$/, '.') })
      : t('Saving to "{key}" as you edit. Only artwork URLs with config={key} change.', { key: pr.configKey });
  return (
    <>
      <section className="panel" aria-labelledby="signed-head">
        <div className="card-head">
          <div data-field="status:profileBanner">
            <h2 id="signed-head" className="wrap-any">{name}</h2>
            <p role="status"><span className={`state-dot${pr.isDirty && pr.saveError ? ' err' : pr.locked ? ' warn' : ''}`} aria-hidden="true" />{state} · {detail}</p>
          </div>
          {pr.canRevert && (
            <button type="button" className="btn btn-tint" onClick={pr.handleRevert} disabled={pr.busy} data-field="action:revert"
              title={t('Put the settings back to how they were when you opened this profile')}>{t('Revert Changes')}</button>
          )}
        </div>
        {pr.locked && (
          <form className="set stack" onSubmit={e => { e.preventDefault(); if (pr.unlockPassword) s.setLoadedProfile({ ...loaded, password: pr.unlockPassword }); pr.setUnlockPassword(''); }}>
            <label className="f"><span className="label">{t('Password for "{name}"', { name })}</span>
              <input className="input" type="password" data-field="input:unlockPassword" value={pr.unlockPassword}
                onChange={e => pr.setUnlockPassword(e.target.value)} autoComplete="current-password" />
              <span className="hint">{t('Your edits since are saved as soon as it unlocks.')}</span>
            </label>
            <button type="submit" className="btn btn-ink start" disabled={pr.busy || !pr.unlockPassword}>{t('Unlock')}</button>
          </form>
        )}
        {pr.otherUsernames.length > 0 && !pr.locked && (
          <div className="set stack" data-field="warn:otherUsernames">
            <div className="notice warn">
              <span className="ico"><Icon name="i-warn" /></span>
              <div>
                <h3>{t('This Profile Has No Username')}</h3>
                <p>{t('If your artwork URL says config={list}, that is a different profile and these edits do not reach it.', { list: pr.otherUsernames.join(` ${t('or')} config=`) })}</p>
                <div className="acts">
                  {pr.otherUsernames.map(k => (
                    <button key={k} type="button" disabled={pr.busy} onClick={() => void pr.handleLoad(k)}>{t('Open {name}', { name: k })}</button>
                  ))}
                </div>
              </div>
            </div>
          </div>
        )}
        <div className="set stack">
          <div><b>{t('Config Key')}</b>{loaded.alias && <p className="hint">{t('ID {id} also works.', { id: loaded.id })}</p>}</div>
          <CopyRow field="action:copyConfigKey" text={pr.configKey} label={t('Config Key')} />
        </div>
        <div className="set stack">
          <div><b>{t('Artwork URL for This Title')}</b><p className="hint">{t('One example image. Your addon wants the config key above, not this.')}</p></div>
          <CopyRow field="action:copyArtworkUrl" text={pr.sampleUrl} label={t('Artwork URL')} />
        </div>
      </section>

      {!loaded.hasPassword && (
        <section className="panel" aria-labelledby="setpw-head">
          <div className="card-head"><div><h2 id="setpw-head">{t('Set a Password')}</h2><p>{t('Without one, anyone who knows the username can change or delete this profile.')}</p></div></div>
          <form className="set stack" onSubmit={e => { e.preventDefault(); void pr.handleSetPassword(); }}>
            <input className="input" type="password" data-field="input:setPassword" value={pr.newPassword} aria-label={t('New Password')}
              onChange={e => pr.setNewPassword(e.target.value)} autoComplete="new-password" />
            <button type="submit" className="btn btn-ink start" disabled={pr.busy || !pr.newPassword}>{t('Set Password')}</button>
          </form>
        </section>
      )}

      <section className="panel" aria-labelledby="keys-head">
        <div className="card-head"><div><h2 id="keys-head">{t('Your Own API Keys')}</h2>
          <p>{t("Optional. A key here is used for this profile instead of the server's, with your own rate limits. Saved keys are never shown again.")}</p></div></div>
        {!loaded.hasPassword && (
          <div className="set stack"><p className="hint warn-text">{t('Set a password first. Without one, anyone with the profile ID could read your keys.')}</p></div>
        )}
        <div className="set stack">
          <div className="fgrid flush" data-field="providerKeys">
            {KEY_FIELDS.map(f => {
              const saved = loaded.keysSet?.includes(f.id);
              return (
                <label className="f" key={f.id}>
                  <span className="label">{t(f.label)}{saved && <span className="tag">{t('Saved')}</span>}</span>
                  <input className="input" type="password" data-field={f.field} value={pr.providerKeys[f.id] ?? ''} disabled={!loaded.hasPassword}
                    onChange={e => pr.setProviderKeys({ ...pr.providerKeys, [f.id]: e.target.value })}
                    placeholder={saved ? t('Saved, type to replace') : f.placeholder ?? t('Using the server key')}
                    spellCheck={false} autoComplete="new-password" />
                </label>
              );
            })}
          </div>
          <p className="hint">{t('Keys are sent when you press Update Profile. Removing the password removes the stored keys with it.')}</p>
        </div>
      </section>

      <section className="panel" aria-labelledby="manage-head">
        <div className="card-head"><div><h2 id="manage-head">{t('Manage')}</h2></div></div>
        <div className="set stack">
          <div className="row-acts">
            <button type="button" className="btn btn-ink" onClick={() => void pr.handleUpdate()} disabled={pr.busy} data-field="action:updateProfile">{t('Update Profile')}</button>
            <button type="button" className="btn btn-tint" onClick={() => void pr.handleExport()} disabled={pr.busy}
              data-field="action:exportJson" aria-label={t('Export profile as JSON')}>{t('Export')}</button>
            <button type="button" className="btn btn-tint" onClick={() => { s.setLoadedProfile(null); pr.setConfirmDelete(false); }} disabled={pr.busy}
              data-field="action:closeProfile">{t('Close')}</button>
            <button type="button" className="btn btn-danger" onClick={() => void pr.handleDelete()} disabled={pr.busy}
              data-field="action:deleteProfile">{pr.confirmDelete ? t('Press Again to Delete') : t('Delete')}</button>
          </div>
          {pr.confirmDelete && <p className="hint warn-text" role="alert">{t('Deleting removes this profile for good, and every URL using it stops working.')}</p>}
        </div>
      </section>
    </>
  );
}

export function ProfileSection({ s, pr }: { s: ConfiguratorState; pr: ProfileSession }) {
  return s.loadedProfile ? <SignedIn pr={pr} s={s} /> : <SignedOut pr={pr} />;
}
