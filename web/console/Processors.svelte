<script lang="ts">
  import { onMount, tick } from 'svelte';
  import {
    Refused,
    saveProcessor,
    type Finding,
    type Party,
    type PartyKind,
    type ProcessorRecord,
    type Processors,
    type Saved,
  } from './api';
  import Refusal from './Refusal.svelte';
  import { unsaved } from './unsaved.svelte';
  import copy from './copy.json';

  // The Vendors and processors tab: a card for each party this instance reaches and for each
  // other record of the draft, and a form that adds a record. Each record is saved by itself,
  // as one draft revision. view is what the frame last read, read reads it again, and moved
  // has the frame read the rest of the draft.
  let {
    view,
    unavailable,
    read,
    moved,
    onSignedOut,
  }: {
    view: Processors | null;
    unavailable: boolean;
    read: () => Promise<boolean>;
    moved: () => Promise<boolean>;
    onSignedOut: () => void;
  } = $props();

  // Every word this component shows is a row of copy.json, but for a host, what the operator
  // recorded and a finding's own text.
  const t = {
    reading: copy['console.business.reading'],
    unavailable: copy['console.business.unavailable'],
    save: copy['console.business.save'],
    saved: copy['console.business.saved'],
    failed: copy['console.business.status.failed'],
    otherInvalid: copy['console.business.invalid.other'],
    explain: copy['console.processors.explain'],
    answerFor: copy['console.processors.answer_for'],
    inUse: copy['console.processors.in_use'],
    others: copy['console.processors.others'],
    add: copy['console.processors.add'],
    none: copy['console.processors.none'],
    missing: copy['console.processors.missing.heading'],
    role: copy['console.processors.role.label'],
    vendor: copy['console.processors.vendor.label'],
    host: copy['console.processors.host.label'],
    hostExplain: copy['console.processors.host.explain'],
    hostChange: copy['console.processors.host.change'],
    madeFor: copy['console.processors.host.made_for'],
    covers: copy['console.processors.host.covers'],
    cloud: copy['console.processors.whose.cloud'],
    own: copy['console.processors.whose.own'],
    name: copy['console.processors.name.label'],
    termsVersion: copy['console.processors.terms_version.label'],
    termsVersionExplain: copy['console.processors.terms_version.explain'],
    training: copy['console.processors.training.label'],
    humanAccess: copy['console.processors.human_access.label'],
    humanAccessExplain: copy['console.processors.human_access.explain'],
    dpa: copy['console.processors.dpa.label'],
    dpaExplain: copy['console.processors.dpa.explain'],
    retention: copy['console.processors.retention.label'],
    retentionNeeded: copy['console.processors.retention.needed'],
    notRecorded: copy['console.processors.not_recorded'],
    remove: copy['console.processors.remove'],
    removed: copy['console.processors.removed'],
    waits: copy['console.processors.waits'],
    takenAway: copy['console.processors.taken_away'],
    removalMoved: copy['console.processors.status.removal_moved'],
    recordedAlready: copy['console.processors.invalid.recorded_already'],
  };

  // The words for each value the instance names.
  type Words = Record<string, string>;
  const roleNames: Words = {
    model_vendor: copy['console.processors.role.model_vendor'],
    voice_vendor: copy['console.processors.role.voice_vendor'],
    mail_relay: copy['console.processors.role.mail_relay'],
    oidc_client: copy['console.processors.role.oidc_client'],
    identity_provider: copy['console.processors.role.identity_provider'],
    gpu_host: copy['console.processors.role.gpu_host'],
  };
  const vendorNames: Words = {
    anthropic: copy['console.processors.vendor.anthropic'],
    openai: copy['console.processors.vendor.openai'],
    elevenlabs: copy['console.processors.vendor.elevenlabs'],
  };
  const receives: Words = {
    model_vendor: copy['console.processors.receives.model_vendor'],
    voice_vendor: copy['console.processors.receives.voice_vendor'],
    mail_relay: copy['console.processors.receives.mail_relay'],
    oidc_client: copy['console.processors.receives.oidc_client'],
    identity_provider: copy['console.processors.receives.identity_provider'],
    gpu_host: copy['console.processors.receives.gpu_host'],
  };
  const standings: Words = {
    may_serve: copy['console.processors.label.may_serve'],
    may_not_serve: copy['console.processors.label.may_not_serve'],
    fixtures_only: copy['console.processors.label.fixtures_only'],
  };
  const items: Words = {
    host_name: copy['console.processors.missing.host_name'],
    record: copy['console.processors.missing.record'],
    terms_version: copy['console.processors.missing.terms_version'],
    training_off: copy['console.processors.missing.training_off'],
    human_access: copy['console.processors.missing.human_access'],
    dpa: copy['console.processors.missing.dpa'],
    zero_retention: copy['console.processors.missing.zero_retention'],
  };
  const answerWords: Record<'training' | 'human_access' | 'retention', Words> = {
    training: {
      off: copy['console.processors.training.off'],
      not_applicable: copy['console.processors.training.not_applicable'],
    },
    human_access: {
      none: copy['console.processors.human_access.none'],
      limited: copy['console.processors.human_access.limited'],
    },
    retention: {
      zero: copy['console.processors.retention.zero'],
      modified_abuse_monitoring: copy['console.processors.retention.modified_abuse_monitoring'],
    },
  };
  const reasons: Words = {
    unknown_field: copy['console.business.invalid.unknown_field'],
    wrong_value: copy['console.business.invalid.wrong_value'],
    not_utf8: copy['console.business.invalid.not_utf8'],
    too_long: copy['console.business.invalid.too_long'],
    not_one_line: copy['console.business.invalid.not_one_line'],
    control_character: copy['console.business.invalid.control_character'],
    not_a_host_name: copy['console.processors.invalid.not_a_host_name'],
    not_a_party: copy['console.processors.invalid.not_a_party'],
    no_name: copy['console.processors.invalid.no_name'],
    not_an_answer: copy['console.processors.invalid.not_an_answer'],
    not_a_day: copy['console.processors.invalid.not_a_day'],
    day_in_future: copy['console.processors.invalid.day_in_future'],
    too_many_records: copy['console.processors.invalid.too_many_records'],
  };
  const failures: Words = {
    draft_moved: copy['console.business.status.draft_moved'],
    checks_unavailable: copy['console.business.status.checks_unavailable'],
    store_unavailable: copy['console.business.status.store_unavailable'],
  };
  // The label of each text of a record, for a refusal that quotes one.
  const labels: Words = { name: t.name, terms_version: t.termsVersion };

  const blank: ProcessorRecord = { name: '', terms_version: '', training: '', human_access: '', dpa: '', retention: '' };

  // The add form's key; no party's key is this one.
  const adding = 'add';
  const keyOf = (p: Party) => [p.role, p.vendor, p.host].join('.');

  // A card that has a record saves and removes that record, by the host it was made for; one
  // that has none makes a record for the party's own host. What is typed on the card is held
  // by that same host, so it never lands on another record.
  const target = (p: Party) => ({ role: p.role, vendor: p.vendor, host: p.record_host || p.host });
  const typedKey = (p: Party) => [p.role, p.vendor, p.record_host || p.host].join('.');

  let busy = $state(false);
  // unread is said after a save that was stored when the tab could not be read again.
  type Answer = { field: string; message: string; unread?: boolean } | { findings: Finding[]; more: number };
  let answers = $state<Record<string, Answer>>({});
  // What is said of a record whose card went with it.
  let gone = $state('');

  const inUse = $derived(view?.parties.filter((p) => p.in_use) ?? []);
  const others = $derived(view?.parties.filter((p) => !p.in_use) ?? []);
  const roles = $derived([...new Set(view?.options.map((o) => o.role))]);
  const vendors = $derived(view?.options.filter((o) => o.role === unsaved.adding.role && o.vendor).map((o) => o.vendor) ?? []);

  const kindOf = (role = '', vendor = '') => view?.options.find((o) => o.role === role && o.vendor === vendor);

  onMount(() => void read());

  // The record a form shows: what is stored, under what was typed over it. An answer the kind
  // of party does not take is not shown, so it is not sent either.
  function shownRecord(kind: PartyKind | undefined, stored: ProcessorRecord | null, typed: Partial<ProcessorRecord>) {
    const { name, terms_version, training, human_access, dpa, retention } = { ...blank, ...stored, ...typed };
    const open = (answers: string[] | undefined, value: string) => (answers?.includes(value) ? value : '');
    return {
      name,
      terms_version,
      training: open(kind?.training, training),
      human_access: open(kind?.human_access, human_access),
      dpa,
      retention: open(kind?.retention, retention),
    };
  }

  // edited takes "saved as draft" away from a form that no longer shows what was saved. What
  // was refused stays while the operator mends it.
  function edited(key: string) {
    const given = answers[key];
    if (given && 'message' in given && given.message === t.saved) {
      delete answers[key];
    }
    gone = '';
  }

  function type(key: string, part: keyof ProcessorRecord, value: string) {
    edited(key);
    const p = view?.parties.find((p) => keyOf(p) === key);
    if (p) {
      unsaved.records[typedKey(p)] = { ...unsaved.records[typedKey(p)], [part]: value };
    } else {
      unsaved.adding[part] = value;
    }
  }

  function place(part: 'role' | 'vendor' | 'host', value: string) {
    edited(adding);
    unsaved.adding[part] = value;
    if (part === 'role') {
      unsaved.adding.vendor = '';
    }
  }

  // run saves under one form and shows the answer there. The operator can go on typing while
  // it is on its way: typed reads what the form holds, and done runs only when the save was
  // stored, with whether the form still holds it and whether the tab was read again. moving
  // is what is said when the draft had moved on.
  async function run(
    key: string,
    typed: () => unknown,
    moving: string,
    save: (parent: string) => Promise<Saved>,
    done: (same: boolean, again: boolean) => void,
  ) {
    if (!view) {
      return;
    }
    const sent = JSON.stringify(typed());
    busy = true;
    // What was said of a removal is no longer news once something else is saved.
    gone = '';
    for (const [at, given] of Object.entries(answers)) {
      if (at === key || ('message' in given && given.message === t.removed)) {
        delete answers[at];
      }
    }
    try {
      const saved = await save(view.revision_id);
      if (saved.kind === 'refused') {
        answers[key] = { findings: saved.findings, more: saved.more };
      } else if (saved.kind === 'invalid') {
        answers[key] = { field: saved.field, message: reasons[saved.reason] ?? t.otherInvalid };
      } else {
        const [again] = await Promise.all([read(), moved()]);
        done(JSON.stringify(typed()) === sent, again);
      }
    } catch (err) {
      const code = err instanceof Refused ? err.code : '';
      if (code === 'signed_out') {
        onSignedOut();
        return;
      }
      if (code === 'draft_moved') {
        const [again] = await Promise.all([read(), moved()]);
        if (again && key !== adding && !view.parties.some((p) => keyOf(p) === key)) {
          // The newer draft no longer holds this card's record, so the card is not there to
          // say it.
          await sayGone();
          return;
        }
      }
      answers[key] = { field: '', message: code === 'draft_moved' ? moving : (failures[code] ?? t.failed) };
    } finally {
      busy = false;
    }
  }

  // sayGone says that a record is gone beside the other records, where its card was. The
  // button went with the card, and the keyboard's place with it.
  async function sayGone() {
    gone = t.removed;
    await tick();
    document.getElementById('processors-gone')?.focus();
  }

  function saveCard(p: Party) {
    const key = keyOf(p);
    const held = typedKey(p);
    const record = shownRecord(kindOf(p.role, p.vendor), p.record, unsaved.records[held] ?? {});
    return run(
      key,
      () => unsaved.records[held],
      failures.draft_moved,
      (parent) => saveProcessor(parent, target(p), record),
      (same, again) => {
        if (same) {
          if (again) {
            delete unsaved.records[held];
          }
          answers[key] = { field: '', message: t.saved, unread: !again };
        }
      },
    );
  }

  function removeCard(p: Party) {
    const key = keyOf(p);
    const held = typedKey(p);
    return run(
      key,
      () => null,
      t.removalMoved,
      (parent) => saveProcessor(parent, target(p), null),
      async (_, again) => {
        delete unsaved.records[held];
        const left = view?.parties.find((row) => keyOf(row) === key);
        if (!left) {
          await sayGone();
          return;
        }
        // A wider record that is complete may speak for the party now, and then nothing is
        // taken from it.
        const covered = again && left.draft.may_serve;
        answers[key] = { field: '', message: covered ? t.saved : t.removed, unread: !again };
        await tick();
        document.getElementById('foot-' + key)?.focus();
      },
    );
  }

  function saveNew() {
    const { role = '', vendor = '', host = '', ...typed } = unsaved.adding;
    // A save replaces the record of the same party, so one that is there is not added again:
    // it would lose what the form leaves out.
    const name = host.toLowerCase().replace(/\.$/, '');
    if (view?.parties.some((p) => p.record && p.role === role && p.vendor === vendor && p.record_host === name)) {
      answers[adding] = { field: 'host', message: t.recordedAlready };
      return;
    }
    const record = shownRecord(kindOf(role, vendor), null, typed);
    return run(
      adding,
      () => unsaved.adding,
      failures.draft_moved,
      (parent) => saveProcessor(parent, { role, vendor, host }, record),
      (same, again) => {
        if (same) {
          unsaved.adding = {};
          answers[adding] = { field: '', message: t.saved, unread: !again };
        }
      },
    );
  }

  // The line that says what the draft will change once it is published, or none.
  function coming(p: Party): string {
    if (p.draft.may_serve === p.served.may_serve) {
      return '';
    }
    return p.draft.may_serve ? t.waits : p.record ? t.takenAway : t.removed;
  }

  // The ids that name a card's form: its party and its host.
  const partyIds = (key: string) => ['party', 'host-of'].map((what) => [what, key].join('-')).join(' ');

  // The ids of what describes a part: its explanation where it has one, and its fault.
  const described = (part: string, key: string, explained: boolean) =>
    [...(explained ? ['about'] : []), 'fault'].map((what) => [what, part, key].join('-')).join(' ');

  // The parts that a form shows a fault under; any other fault is shown at its foot.
  function faultAt(key: string, field: string): string {
    const given = answers[key];
    return given && 'message' in given && given.field === field ? given.message : '';
  }
  function faultAtFoot(key: string, kind: PartyKind | undefined): string {
    const given = answers[key];
    if (!given || !('message' in given)) {
      return '';
    }
    const under = ['name', 'terms_version', 'training', 'human_access', 'dpa'];
    if (kind?.retention.length) {
      under.push('retention');
    }
    if (key === adding) {
      under.push('role', 'vendor', 'host');
    }
    return under.includes(given.field) ? '' : given.message;
  }
</script>

{#snippet fault(key: string, field: string)}
  <p class="fault" id={'fault-' + field + '-' + key} role="status" aria-live="polite">{faultAt(key, field)}</p>
{/snippet}

{#snippet text(key: string, part: 'name' | 'terms_version', label: string, value: string, explain: string)}
  <div class="part">
    <label for={part + '-' + key}>{label}</label>
    {#if explain}
      <p class="note" id={'about-' + part + '-' + key}>{explain}</p>
    {/if}
    <input
      id={part + '-' + key}
      type="text"
      autocomplete="off"
      aria-describedby={described(part, key, explain.length > 0)}
      aria-invalid={faultAt(key, part) !== ''}
      {value}
      oninput={(event) => type(key, part, event.currentTarget.value)}
    />
    {@render fault(key, part)}
  </div>
{/snippet}

{#snippet choice(
  key: string,
  part: 'training' | 'human_access' | 'retention',
  label: string,
  open: string[],
  value: string,
  explain: string,
)}
  <fieldset aria-describedby={described(part, key, explain.length > 0)}>
    <legend>{label}</legend>
    {#if explain}
      <p class="note" id={'about-' + part + '-' + key}>{explain}</p>
    {/if}
    {#each [...open, ''] as word (word)}
      <label class="choice">
        <input
          type="radio"
          name={part + '-' + key}
          value={word}
          checked={value === word}
          onchange={() => type(key, part, word)}
        />
        {answerWords[part][word] ?? t.notRecorded}
      </label>
    {/each}
    {@render fault(key, part)}
  </fieldset>
{/snippet}

{#snippet parts(key: string, kind: PartyKind, record: ProcessorRecord)}
  {#if kind.role === 'model_vendor'}
    <p class="note">{t.cloud}</p>
  {:else if !kind.vendor}
    <p class="note">{t.own}</p>
  {/if}
  {@render text(key, 'name', t.name, record.name, '')}
  {@render text(key, 'terms_version', t.termsVersion, record.terms_version, t.termsVersionExplain)}
  {@render choice(key, 'training', t.training, kind.training, record.training, '')}
  {@render choice(key, 'human_access', t.humanAccess, kind.human_access, record.human_access, t.humanAccessExplain)}
  <div class="part">
    <label for={'dpa-' + key}>{t.dpa}</label>
    <p class="note" id={'about-dpa-' + key}>{t.dpaExplain}</p>
    <input
      id={'dpa-' + key}
      type="date"
      aria-describedby={described('dpa', key, true)}
      aria-invalid={faultAt(key, 'dpa') !== ''}
      value={record.dpa}
      oninput={(event) => type(key, 'dpa', event.currentTarget.value)}
    />
    {@render fault(key, 'dpa')}
  </div>
  {#if kind.retention.length > 0}
    {@const needed = kind.needs_retention ? t.retentionNeeded : ''}
    {@render choice(key, 'retention', t.retention, kind.retention, record.retention, needed)}
  {/if}
{/snippet}

{#snippet foot(key: string, kind: PartyKind | undefined)}
  {@const given = answers[key]}
  <div class="answer" id={'foot-' + key} tabindex="-1" role="status" aria-live="polite">
    {#if given && 'findings' in given}
      <Refusal findings={given.findings} more={given.more} field="processor_terms" {labels} />
    {:else}
      <p>{faultAtFoot(key, kind)}</p>
      {#if given?.unread}
        <p>{t.unavailable}</p>
      {/if}
    {/if}
  </div>
{/snippet}

{#snippet card(p: Party)}
  {@const key = keyOf(p)}
  {@const kind = kindOf(p.role, p.vendor)}
  {@const next = coming(p)}
  <li class="card">
    <h3 id={'party-' + key}>
      {roleNames[p.role]}
      {#if p.vendor}<span class="vendor">{vendorNames[p.vendor]}</span>{/if}
    </h3>
    {#if p.record}
      <p class="value">{p.record.name}</p>
    {/if}
    <p class="note">{t.host} <span class="value" id={'host-of-' + key}>{p.host}</span></p>
    <p class="note">{receives[p.role]}</p>
    <p class="label">{standings[p.label]}</p>
    {#if p.draft.missing.length > 0}
      <div class="missing">
        <p>{t.missing}</p>
        <ul>
          {#each p.draft.missing as item (item)}
            <li>{items[item] ?? item}</li>
          {/each}
        </ul>
      </div>
    {/if}
    {#if next && next !== faultAtFoot(key, kind)}
      <p class="note">{next}</p>
    {/if}
    {#if p.record && p.record_host !== p.host}
      <p class="note">{t.madeFor}<span class="value">{p.record_host}</span>{t.covers}</p>
    {/if}
    {#if kind && !p.draft.missing.includes('host_name')}
      <form aria-labelledby={partyIds(key)} onsubmit={(event) => (event.preventDefault(), saveCard(p))}>
        {@render parts(key, kind, shownRecord(kind, p.record, unsaved.records[typedKey(p)] ?? {}))}
        {#if p.record}
          <p class="note">{t.hostChange}</p>
        {/if}
        {@render foot(key, kind)}
        <div class="actions">
          <button class="primary" type="submit" disabled={busy}>{t.save}</button>
          {#if p.record}
            <button class="text" type="button" disabled={busy} onclick={() => removeCard(p)}>{t.remove}</button>
          {/if}
        </div>
      </form>
    {/if}
  </li>
{/snippet}

{#if view}
  {#if unavailable}
    <p class="note" role="status">{t.unavailable}</p>
  {/if}
  {@const kind = kindOf(unsaved.adding.role, unsaved.adding.vendor)}
  <div class="page">
    <p>{t.explain}</p>
    <p>{t.answerFor}</p>

    <section aria-labelledby="processors-in-use">
      <h2 id="processors-in-use">{t.inUse}</h2>
      {#if view.parties.length === 0}
        <p class="note">{t.none}</p>
      {/if}
      <ul class="cards">
        {#each inUse as p (keyOf(p))}
          {@render card(p)}
        {/each}
      </ul>
    </section>

    {#if others.length > 0 || gone}
      <section aria-labelledby="processors-others">
        <h2 id="processors-others">{t.others}</h2>
        <p class="gone" id="processors-gone" tabindex="-1">{gone}</p>
        <ul class="cards">
          {#each others as p (keyOf(p))}
            {@render card(p)}
          {/each}
        </ul>
      </section>
    {/if}

    <section aria-labelledby="processors-add">
      <h2 id="processors-add">{t.add}</h2>
      <form class="card" aria-labelledby="processors-add" onsubmit={(event) => (event.preventDefault(), saveNew())}>
        <div class="part">
          <label for="role-add">{t.role}</label>
          <select
            id="role-add"
            aria-describedby="fault-role-add"
            aria-invalid={faultAt(adding, 'role') !== ''}
            value={unsaved.adding.role ?? ''}
            onchange={(event) => place('role', event.currentTarget.value)}
          >
            <option value=""></option>
            {#each roles as role (role)}
              <option value={role}>{roleNames[role]}</option>
            {/each}
          </select>
          {@render fault(adding, 'role')}
        </div>
        {#if vendors.length > 0}
          <div class="part">
            <label for="vendor-add">{t.vendor}</label>
            <select
              id="vendor-add"
              aria-describedby="fault-vendor-add"
              aria-invalid={faultAt(adding, 'vendor') !== ''}
              value={unsaved.adding.vendor ?? ''}
              onchange={(event) => place('vendor', event.currentTarget.value)}
            >
              <option value=""></option>
              {#each vendors as vendor (vendor)}
                <option value={vendor}>{vendorNames[vendor]}</option>
              {/each}
            </select>
            {@render fault(adding, 'vendor')}
          </div>
        {/if}
        {#if kind}
          <p class="note">{receives[kind.role]}</p>
          <div class="part">
            <label for="host-add">{t.host}</label>
            <p class="note" id="about-host-add">{t.hostExplain}</p>
            <input
              id="host-add"
              type="text"
              autocomplete="off"
              autocapitalize="none"
              spellcheck="false"
              aria-describedby={described('host', adding, true)}
              aria-invalid={faultAt(adding, 'host') !== ''}
              value={unsaved.adding.host ?? ''}
              oninput={(event) => place('host', event.currentTarget.value)}
            />
            {@render fault(adding, 'host')}
          </div>
          {@render parts(adding, kind, shownRecord(kind, null, unsaved.adding))}
        {/if}
        {@render foot(adding, kind)}
        <button class="primary" type="submit" disabled={busy}>{t.save}</button>
      </form>
    </section>
  </div>
{:else}
  <p class="note" role="status">{unavailable ? t.unavailable : t.reading}</p>
{/if}

<style>
  .page,
  section,
  .cards {
    display: grid;
    gap: var(--space-5);
  }
  .page {
    max-width: var(--space-reading-max);
    color: var(--fg-2);
  }
  .page > p + p {
    margin-top: calc(-1 * var(--space-3));
  }
  .cards {
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .card {
    display: grid;
    justify-items: start;
    gap: var(--space-3);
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
  p {
    margin: 0;
  }
  .gone:empty {
    display: none;
  }
  h2,
  h3,
  legend,
  label {
    font-family: var(--type-label-font-family);
    font-size: var(--type-label-font-size);
    font-weight: var(--type-label-font-weight);
    letter-spacing: var(--type-label-letter-spacing);
    color: var(--fg-1);
  }
  .vendor {
    color: var(--fg-3);
  }
  .note {
    color: var(--fg-3);
  }
  .value {
    color: var(--fg-1);
    overflow-wrap: anywhere;
  }
  .label {
    padding: var(--space-1) var(--space-3);
    border: 1px solid var(--border-control);
    border-radius: var(--radius-sm);
    color: var(--fg-1);
  }
  .missing ul {
    margin: var(--space-1) 0 0;
    padding-left: var(--space-5);
  }
  .fault {
    color: var(--fg-1);
  }
  .part {
    display: grid;
    gap: var(--space-2);
    width: 100%;
  }
  fieldset {
    display: grid;
    justify-items: start;
    gap: var(--space-1);
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend {
    margin-bottom: var(--space-1);
    padding: 0;
  }
  .choice {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--space-touch-min);
    font-weight: 400;
    color: var(--fg-2);
  }
  input[type='radio'] {
    flex: none;
    margin: 0;
    accent-color: var(--btn-primary-bg);
  }
  input[type='text'],
  input[type='date'],
  select {
    box-sizing: border-box;
    width: 100%;
    min-height: var(--space-touch-min);
    padding: var(--space-3) var(--space-4);
    border: 1px solid var(--border-control);
    border-radius: var(--radius-sm);
    background: var(--bg);
    color: var(--fg-1);
    font: inherit;
  }
  input[type='date'],
  select {
    width: auto;
    /* A select's automatic minimum is its longest option, which at 390 pixels is wider than
       the card: with no minimum it shrinks to the card and the page does not scroll sideways. */
    min-width: 0;
    max-width: 100%;
    justify-self: start;
  }
  .answer {
    width: 100%;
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
