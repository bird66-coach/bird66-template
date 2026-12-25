<script lang="ts">
  import { onMount, tick } from 'svelte';
  import {
    Refused,
    savePlatform,
    saveProvider,
    turnKey,
    type Finding,
    type Hosts,
    type KeyName,
    type PartyHost,
    type Platform,
    type Saved,
  } from './api';
  import Refusal from './Refusal.svelte';
  import { unsaved, type PlatformTexts } from './unsaved.svelte';
  import copy from './copy.json';

  // The Sign-in and hosts tab: the platforms that sign members in through this instance, the
  // identity provider the operator already runs, and the keys that sign. The first two are of
  // the draft, saved one act at a time; what is done to a key takes effect at once. view is
  // what the frame last read, read reads it again, and moved has the frame read the rest of
  // the draft.
  let {
    view,
    unavailable,
    read,
    moved,
    onSignedOut,
  }: {
    view: Hosts | null;
    unavailable: boolean;
    read: () => Promise<boolean>;
    moved: () => Promise<boolean>;
    onSignedOut: () => void;
  } = $props();

  // Every word this component shows is a row of copy.json, but for an address, a name the
  // operator gave and a finding's own text.
  const t = {
    reading: copy['console.business.reading'],
    unavailable: copy['console.business.unavailable'],
    saved: copy['console.business.saved'],
    failed: copy['console.business.status.failed'],
    otherInvalid: copy['console.business.invalid.other'],
    noApp: copy['console.hosts.no_app'],
    platforms: copy['console.hosts.platforms'],
    platformsIntro: copy['console.hosts.platforms_intro'],
    pkce: copy['console.hosts.pkce'],
    none: copy['console.hosts.none'],
    name: copy['console.hosts.name'],
    addresses: copy['console.hosts.addresses'],
    addressesHelp: copy['console.hosts.addresses_help'],
    add: copy['console.hosts.add'],
    save: copy['console.hosts.save'],
    newSecret: copy['console.hosts.new_secret'],
    newSecretHelp: copy['console.hosts.new_secret_help'],
    remove: copy['console.hosts.remove'],
    removed: copy['console.hosts.removed'],
    secret: copy['console.hosts.secret'],
    clientID: copy['console.hosts.client_id'],
    clientSecret: copy['console.hosts.client_secret'],
    copy: copy['console.hosts.copy'],
    copied: copy['console.hosts.copied'],
    copyFailed: copy['console.hosts.copy_failed'],
    paste: copy['console.hosts.paste'],
    termsMissing: copy['console.hosts.terms_missing'],
    termsComplete: copy['console.hosts.terms_complete'],
    provider: copy['console.hosts.provider'],
    providerIntro: copy['console.hosts.provider_intro'],
    issuer: copy['console.hosts.issuer'],
    issuerHelp: copy['console.hosts.issuer_help'],
    providerClient: copy['console.hosts.provider_client'],
    secretSet: copy['console.hosts.provider_secret_set'],
    secretUnset: copy['console.hosts.provider_secret_unset'],
    providerReturn: copy['console.hosts.provider_return'],
    providerRemove: copy['console.hosts.provider_remove'],
    providerRemoved: copy['console.hosts.provider_removed'],
    providerMoved: copy['console.hosts.provider_moved'],
    providerTermsMissing: copy['console.hosts.provider_terms_missing'],
    stateOK: copy['console.hosts.provider_state_ok'],
    stateOKAlone: copy['console.hosts.provider_state_ok_alone'],
    stateDown: copy['console.hosts.provider_state_down'],
    keys: copy['console.hosts.keys'],
    keySince: copy['console.hosts.key_since'],
    keyUntil: copy['console.hosts.key_until'],
    rotate: copy['console.hosts.rotate'],
    retire: copy['console.hosts.retire'],
  };
  const give = [
    ['discovery', copy['console.hosts.paste_discovery']],
    ['authorize', copy['console.hosts.paste_authorize']],
    ['token', copy['console.hosts.paste_token']],
    ['userinfo', copy['console.hosts.paste_userinfo']],
  ] as const;

  type Words = Record<string, string>;
  const keyNames: Words = {
    id_token: copy['console.hosts.keys_id_token'],
    sign_in_token: copy['console.hosts.keys_sign_in'],
  };
  const rotateHelp: Words = {
    id_token: copy['console.hosts.rotate_id_token_help'],
    sign_in_token: copy['console.hosts.rotate_sign_in_help'],
  };
  const retireHelp: Words = {
    id_token: copy['console.hosts.retire_id_token_help'],
    sign_in_token: copy['console.hosts.retire_sign_in_help'],
  };
  const reasons: Words = {
    wrong_value: copy['console.business.invalid.wrong_value'],
    not_utf8: copy['console.business.invalid.not_utf8'],
    too_long: copy['console.business.invalid.too_long'],
    not_one_line: copy['console.business.invalid.not_one_line'],
    control_character: copy['console.business.invalid.control_character'],
    no_name: copy['console.processors.invalid.no_name'],
    not_an_address: copy['console.hosts.reason.not_an_address'],
    supplier_host: copy['console.hosts.reason.supplier_host'],
    own_host: copy['console.hosts.reason.own_host'],
    no_addresses: copy['console.hosts.reason.no_addresses'],
    duplicate_address: copy['console.hosts.reason.duplicate_address'],
    too_many_platforms: copy['console.hosts.reason.too_many_platforms'],
    too_many_addresses: copy['console.hosts.reason.too_many_addresses'],
  };
  const failures: Words = {
    draft_moved: copy['console.business.status.draft_moved'],
    checks_unavailable: copy['console.business.status.checks_unavailable'],
    store_unavailable: copy['console.business.status.store_unavailable'],
    no_app_origin: t.noApp,
    rotation_in_hand: copy['console.hosts.reason.rotation_in_hand'],
  };
  const labels: Words = {
    display_name: t.name,
    redirect_uris: t.addresses,
    issuer: t.issuer,
    client_id: t.providerClient,
  };

  // The keys of the two forms that belong to no platform; no client identifier is one.
  const adding = 'add';
  const provider = 'provider';

  // line is the address a fault is about, as it was typed.
  type Answer =
    | { field: string; message: string; line?: string; unread?: boolean }
    | { findings: Finding[]; more: number };
  let busy = $state(false);
  let answers = $state<Record<string, Answer>>({});
  let gone = $state(''); // said of a platform whose card went with it

  // made is a secret as the instance gave it. It is held by this component alone, so that it
  // goes with the tab.
  let made = $state<{ client_id: string; secret: string } | null>(null);
  let copied = $state('');
  let secretField = $state<HTMLInputElement>();

  onMount(() => void read());

  const fill = (text: string, parts: Record<string, string>) =>
    text.replace(/\{(\w+)\}/g, (whole, part: string) => parts[part] ?? whole);
  // several names the parts that describe one control.
  const several = (...ids: string[]) => ids.join(' ');
  const when = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });
  const day = (at: string) => when.format(new Date(at));

  const textsOf = (p: Platform): PlatformTexts => ({
    name: unsaved.platforms[p.client_id]?.name ?? p.name,
    addresses: unsaved.platforms[p.client_id]?.addresses ?? p.addresses.join('\n'),
  });
  // One address on each line. An empty line is none.
  const linesOf = (text: string) => text.split(/\r?\n/).filter((line) => line !== '');

  function edited(key: string) {
    const given = answers[key];
    if (given && 'message' in given && given.message === t.saved) {
      delete answers[key];
    }
    gone = '';
  }

  // run saves under one form and shows the answer there. typed reads what the form holds, so
  // that what is typed while a save is on its way is kept, and done runs only for a save that
  // was stored.
  async function run(
    key: string,
    typed: () => unknown,
    lines: string[],
    save: (parent: string) => Promise<Saved>,
    done: (same: boolean, again: boolean) => unknown,
  ) {
    if (!view) return;
    const sent = JSON.stringify(typed());
    busy = true;
    gone = '';
    delete answers[key];
    try {
      const saved = await save(view.revision_id);
      if (saved.kind === 'refused') {
        answers[key] = { findings: saved.findings, more: saved.more };
      } else if (saved.kind === 'invalid') {
        const line = saved.row ? lines[saved.row - 1] : undefined;
        answers[key] = { field: saved.field, message: reasons[saved.reason] ?? t.otherInvalid, line };
      } else {
        if (saved.secret && saved.client_id) {
          made = { client_id: saved.client_id, secret: saved.secret };
          copied = '';
        }
        const [again] = await Promise.all([read(), moved()]);
        await done(JSON.stringify(typed()) === sent, again);
      }
    } catch (err) {
      const code = err instanceof Refused ? err.code : '';
      if (code === 'signed_out') {
        onSignedOut();
        return;
      }
      if (code === 'draft_moved') {
        await Promise.all([read(), moved()]);
      }
      answers[key] = { field: '', message: failures[code] ?? t.failed };
    } finally {
      busy = false;
    }
  }

  // toSecret takes the operator to the secret, which is shown once.
  async function toSecret() {
    await tick();
    document.getElementById('hosts-secret')?.focus();
  }

  function add() {
    const { name = '', addresses = '' } = unsaved.platform;
    const lines = linesOf(addresses);
    return run(
      adding,
      () => unsaved.platform,
      lines,
      (parent) => savePlatform(parent, 'add', '', name, lines),
      (same) => {
        if (same) unsaved.platform = {};
        return toSecret();
      },
    );
  }

  function change(p: Platform) {
    const texts = textsOf(p);
    const lines = linesOf(texts.addresses);
    return run(
      p.client_id,
      () => unsaved.platforms[p.client_id],
      lines,
      (parent) => savePlatform(parent, 'change', p.client_id, texts.name, lines),
      (same, again) => {
        if (!same) return;
        if (again) delete unsaved.platforms[p.client_id];
        answers[p.client_id] = { field: '', message: t.saved, unread: !again };
      },
    );
  }

  const renew = (p: Platform) =>
    run(p.client_id, () => null, [], (parent) => savePlatform(parent, 'new_secret', p.client_id), toSecret);

  function remove(p: Platform) {
    return run(
      p.client_id,
      () => null,
      [],
      (parent) => savePlatform(parent, 'remove', p.client_id),
      async () => {
        delete unsaved.platforms[p.client_id];
        if (made?.client_id === p.client_id) made = null;
        gone = t.removed;
        await tick();
        document.getElementById('hosts-gone')?.focus();
      },
    );
  }

  const issuer = $derived(unsaved.provider.issuer ?? view?.provider?.issuer ?? '');
  const client = $derived(unsaved.provider.client_id ?? view?.provider?.client_id ?? '');
  const anotherIssuer = $derived(!!view?.provider && issuer !== view.provider.issuer);

  const setProvider = () =>
    run(
      provider,
      () => unsaved.provider,
      [],
      (parent) => saveProvider(parent, { issuer, client_id: client }),
      (same, again) => {
        if (!same) return;
        if (again) unsaved.provider = {};
        answers[provider] = { field: '', message: t.saved, unread: !again };
      },
    );

  const dropProvider = () =>
    run(
      provider,
      () => null,
      [],
      (parent) => saveProvider(parent, null),
      async (_, again) => {
        unsaved.provider = {};
        answers[provider] = { field: '', message: t.providerRemoved, unread: !again };
        await tick();
        document.getElementById('foot-' + provider)?.focus();
      },
    );

  // turn does one thing to one key, at once and with no draft.
  async function turn(act: 'rotate' | 'retire', key: KeyName) {
    busy = true;
    delete answers[key];
    try {
      await turnKey(act, key);
      await read();
    } catch (err) {
      const code = err instanceof Refused ? err.code : '';
      if (code === 'signed_out') {
        onSignedOut();
        return;
      }
      await read();
      answers[key] = { field: '', message: failures[code] ?? t.failed };
    } finally {
      busy = false;
    }
    // The button that was pressed may be gone.
    await tick();
    document.getElementById('key-' + key)?.focus();
  }

  async function copySecret() {
    try {
      await navigator.clipboard.writeText(made?.secret ?? '');
      copied = t.copied;
    } catch {
      secretField?.select();
      copied = t.copyFailed;
    }
  }

  // The parts a form shows a fault under; any other is at its foot.
  const under: Record<string, string[]> = { [provider]: ['issuer', 'client_id'] };
  const partsOf = (key: string) => under[key] ?? ['display_name', 'redirect_uris'];
  function faultAt(key: string, field: string) {
    const given = answers[key];
    return given && 'message' in given && given.field === field ? given : null;
  }
</script>

{#snippet fault(key: string, field: string)}
  {@const given = faultAt(key, field)}
  <p class="fault" id={'fault-' + field + '-' + key} role="status">
    {given?.message ?? ''}
    {#if given?.line}<span class="value">{given.line}</span>{/if}
  </p>
{/snippet}

{#snippet foot(key: string, field: string)}
  {@const given = answers[key]}
  <div class="answer" id={'foot-' + key} tabindex="-1" role="status">
    {#if given && 'findings' in given}
      <Refusal findings={given.findings} more={given.more} {field} {labels} />
    {:else if given && !partsOf(key).includes(given.field)}
      <p>{given.message}</p>
      {#if given.unread}<p>{t.unavailable}</p>{/if}
    {/if}
  </div>
{/snippet}

{#snippet texts(key: string, held: PlatformTexts, put: (part: keyof PlatformTexts, value: string) => void)}
  <div class="part">
    <label for={'name-' + key}>{t.name}</label>
    <input
      id={'name-' + key}
      type="text"
      autocomplete="off"
      aria-describedby={'fault-display_name-' + key}
      aria-invalid={faultAt(key, 'display_name') !== null}
      value={held.name}
      oninput={(event) => (edited(key), put('name', event.currentTarget.value))}
    />
    {@render fault(key, 'display_name')}
  </div>
  <div class="part">
    <label for={'addresses-' + key}>{t.addresses}</label>
    <p class="note" id={'about-addresses-' + key}>{t.addressesHelp}</p>
    <textarea
      id={'addresses-' + key}
      rows="3"
      autocomplete="off"
      autocapitalize="none"
      spellcheck="false"
      aria-describedby={several('about-addresses-' + key, 'fault-redirect_uris-' + key)}
      aria-invalid={faultAt(key, 'redirect_uris') !== null}
      value={held.addresses}
      oninput={(event) => (edited(key), put('addresses', event.currentTarget.value))}
    ></textarea>
    {@render fault(key, 'redirect_uris')}
  </div>
{/snippet}

{#snippet standing(hosts: PartyHost[], missing: string)}
  {#each hosts.filter((h) => !h.served.may_serve) as h (h.host)}
    <p class="note">{fill(missing, { host: h.host })}</p>
  {:else}
    <p class="note">{t.termsComplete}</p>
  {/each}
{/snippet}

{#if !view}
  <p class="note" role="status">{unavailable ? t.unavailable : t.reading}</p>
{:else if view.app_origin === ''}
  <p class="only">{t.noApp}</p>
{:else}
  {#if unavailable}
    <p class="note" role="status">{t.unavailable}</p>
  {/if}
  <div class="page">
    <section aria-labelledby="hosts-platforms">
      <h2 id="hosts-platforms">{t.platforms}</h2>
      <p>{t.platformsIntro}</p>
      <p>{t.pkce}</p>
      {#if made}
        <div class="card" id="hosts-secret" tabindex="-1" role="group" aria-labelledby="hosts-secret-says">
          <p id="hosts-secret-says">{t.secret}</p>
          <p class="note">{t.clientID} <span class="value">{made.client_id}</span></p>
          <div class="part">
            <label for="hosts-secret-text">{t.clientSecret}</label>
            <input
              id="hosts-secret-text"
              type="text"
              readonly
              autocomplete="off"
              spellcheck="false"
              value={made.secret}
              bind:this={secretField}
            />
          </div>
          <button class="primary" type="button" onclick={copySecret}>{t.copy}</button>
          <p role="status">{copied}</p>
        </div>
      {/if}
      <p class="gone" id="hosts-gone" tabindex="-1">{gone}</p>
      {#if view.platforms.length === 0}
        <p class="note">{t.none}</p>
      {/if}
      <ul class="cards">
        {#each view.platforms as p (p.client_id)}
          <li class="card">
            <h3 id={'platform-' + p.client_id}>{p.name}</h3>
            <p class="note">{t.clientID} <span class="value">{p.client_id}</span></p>
            {@render standing(p.hosts, t.termsMissing)}
            <form
              aria-labelledby={'platform-' + p.client_id}
              onsubmit={(event) => (event.preventDefault(), change(p))}
            >
              {@render texts(p.client_id, textsOf(p), (part, value) => {
                unsaved.platforms[p.client_id] = { ...unsaved.platforms[p.client_id], [part]: value };
              })}
              {@render foot(p.client_id, 'oidc_clients')}
              <div class="actions">
                <button class="primary" type="submit" disabled={busy}>{t.save}</button>
                <button class="text" type="button" disabled={busy} onclick={() => remove(p)}>{t.remove}</button>
              </div>
              <p class="note" id={'about-secret-' + p.client_id}>{t.newSecretHelp}</p>
              <button
                class="text"
                type="button"
                disabled={busy}
                aria-describedby={'about-secret-' + p.client_id}
                onclick={() => renew(p)}>{t.newSecret}</button
              >
            </form>
          </li>
        {/each}
      </ul>
      <form
        class="card"
        aria-labelledby="hosts-platforms"
        onsubmit={(event) => (event.preventDefault(), add())}
      >
        {@render texts(
          adding,
          { name: unsaved.platform.name ?? '', addresses: unsaved.platform.addresses ?? '' },
          (part, value) => (unsaved.platform[part] = value),
        )}
        {@render foot(adding, 'oidc_clients')}
        <button class="primary" type="submit" disabled={busy}>{t.add}</button>
      </form>
      <h3 id="hosts-paste">{t.paste}</h3>
      <dl aria-labelledby="hosts-paste">
        {#each give as [part, name] (part)}
          <dt>{name}</dt>
          <dd class="value">{view.give[part]}</dd>
        {/each}
      </dl>
    </section>

    <section aria-labelledby="hosts-provider">
      <h2 id="hosts-provider">{t.provider}</h2>
      <p>{t.providerIntro}</p>
      <form
        class="card"
        aria-labelledby="hosts-provider"
        onsubmit={(event) => (event.preventDefault(), setProvider())}
      >
        {#if view.provider}
          {@render standing([view.provider.host], t.providerTermsMissing)}
          {#if view.provider.document.asked}
            {@const also = view.provider.document.hosts}
            <p class="note">
              {!view.provider.document.answered
                ? t.stateDown
                : also.length > 0
                  ? fill(t.stateOK, { hosts: also.join(', ') })
                  : t.stateOKAlone}
            </p>
          {/if}
        {/if}
        <div class="part">
          <label for="provider-issuer">{t.issuer}</label>
          <p class="note" id="about-issuer">{t.issuerHelp}</p>
          <input
            id="provider-issuer"
            type="text"
            autocomplete="off"
            autocapitalize="none"
            spellcheck="false"
            aria-describedby="about-issuer moved-issuer fault-issuer-provider"
            aria-invalid={faultAt(provider, 'issuer') !== null}
            value={issuer}
            oninput={(event) => (edited(provider), (unsaved.provider.issuer = event.currentTarget.value))}
          />
          <p class="note" id="moved-issuer" role="status">{anotherIssuer ? t.providerMoved : ''}</p>
          {@render fault(provider, 'issuer')}
        </div>
        <div class="part">
          <label for="provider-client">{t.providerClient}</label>
          <input
            id="provider-client"
            type="text"
            autocomplete="off"
            autocapitalize="none"
            spellcheck="false"
            aria-describedby="fault-client_id-provider"
            aria-invalid={faultAt(provider, 'client_id') !== null}
            value={client}
            oninput={(event) => (edited(provider), (unsaved.provider.client_id = event.currentTarget.value))}
          />
          {@render fault(provider, 'client_id')}
        </div>
        <p class="note">{t.providerReturn} <span class="value">{view.return_address}</span></p>
        <p class="note">{view.secret_set ? t.secretSet : t.secretUnset}</p>
        {@render foot(provider, 'federation')}
        <div class="actions">
          <button class="primary" type="submit" disabled={busy}>{t.save}</button>
          {#if view.provider}
            <button class="text" type="button" disabled={busy} onclick={dropProvider}>{t.providerRemove}</button>
          {/if}
        </div>
      </form>
    </section>

    <section aria-labelledby="hosts-keys">
      <h2 id="hosts-keys">{t.keys}</h2>
      <ul class="cards">
        {#each view.keys as k (k.key)}
          <li class="card">
            <h3 id={'key-' + k.key} tabindex="-1">{keyNames[k.key]}</h3>
            {#if k.since}<p class="note">{fill(t.keySince, { date: day(k.since) })}</p>{/if}
            {#if k.until}<p class="note">{fill(t.keyUntil, { date: day(k.until) })}</p>{/if}
            {@render foot(k.key, '')}
            {#if k.until}
              <p class="note" id={'about-retire-' + k.key}>{retireHelp[k.key]}</p>
              <button
                class="text"
                type="button"
                disabled={busy}
                aria-describedby={several('key-' + k.key, 'about-retire-' + k.key)}
                onclick={() => turn('retire', k.key)}>{t.retire}</button
              >
            {:else if k.since}
              <p class="note" id={'about-rotate-' + k.key}>{rotateHelp[k.key]}</p>
              <button
                class="text"
                type="button"
                disabled={busy}
                aria-describedby={several('key-' + k.key, 'about-rotate-' + k.key)}
                onclick={() => turn('rotate', k.key)}>{t.rotate}</button
              >
            {/if}
          </li>
        {/each}
      </ul>
    </section>
  </div>
{/if}

<style>
  .page,
  section,
  .cards {
    display: grid;
    gap: var(--space-5);
  }
  .page {
    gap: var(--space-8);
    max-width: var(--space-reading-max);
    color: var(--fg-2);
  }
  .cards {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .cards:empty {
    display: none;
  }
  .card {
    display: grid;
    justify-items: start;
    gap: var(--space-4);
    padding: var(--space-5);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--bg-card);
  }
  li > form {
    display: grid;
    justify-items: start;
    gap: var(--space-4);
    width: 100%;
    padding-top: var(--space-4);
    border-top: 1px solid var(--border);
  }
  h2,
  h3,
  p,
  dl,
  dd {
    margin: 0;
  }
  .gone:empty,
  .fault:empty,
  .note:empty {
    display: none;
  }
  h2,
  h3,
  label,
  dt {
    font-family: var(--type-label-font-family);
    font-size: var(--type-label-font-size);
    font-weight: var(--type-label-font-weight);
    letter-spacing: var(--type-label-letter-spacing);
    color: var(--fg-1);
    overflow-wrap: anywhere;
  }
  dl {
    display: grid;
    gap: var(--space-1);
  }
  dd {
    margin-bottom: var(--space-3);
  }
  .only {
    color: var(--fg-2);
  }
  .note {
    color: var(--fg-3);
    overflow-wrap: anywhere;
  }
  .value {
    color: var(--fg-1);
    overflow-wrap: anywhere;
  }
  .fault {
    color: var(--fg-1);
  }
  .part {
    display: grid;
    gap: var(--space-2);
    width: 100%;
  }
  input,
  textarea {
    box-sizing: border-box;
    width: 100%;
    min-width: 0;
    min-height: var(--space-touch-min);
    padding: var(--space-3) var(--space-4);
    border: 1px solid var(--border-control);
    border-radius: var(--radius-sm);
    background: var(--bg);
    color: var(--fg-1);
    font: inherit;
  }
  textarea {
    resize: vertical;
  }
  .answer {
    width: 100%;
  }
  .answer:empty {
    display: none;
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-4);
  }
  .primary {
    min-height: var(--space-touch-min);
    padding: var(--space-3) var(--space-6);
    border: 0;
    border-radius: var(--radius-full);
    background: var(--btn-primary-bg);
    color: var(--btn-primary-fg);
    font: inherit;
    font-weight: 500;
    cursor: pointer;
  }
  .primary:hover {
    background: var(--btn-primary-hover);
  }
  .text {
    min-height: var(--space-touch-min);
    padding: var(--space-2) 0;
    border: 0;
    background: none;
    color: var(--link);
    font: inherit;
    text-align: left;
    cursor: pointer;
  }
  .text:hover {
    color: var(--link-hover);
  }
  button:disabled {
    cursor: default;
    opacity: 0.6;
  }
</style>
