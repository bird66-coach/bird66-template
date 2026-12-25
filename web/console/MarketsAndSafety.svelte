<script lang="ts">
  import { onMount, tick } from 'svelte';
  import {
    Refused,
    saveMarkets,
    type Bounded,
    type Closed,
    type Finding,
    type Market,
    type Markets,
    type Service,
    type StatementSet,
  } from './api';
  import { businessLabels, knowledgeLabels, marketsLabels } from './labels';
  import { country, language, named, place, region } from './places';
  import Refusal from './Refusal.svelte';
  import { unsavedMarkets as unsaved, type Lists } from './unsaved.svelte';
  import copy from './copy.json';

  // The Markets and safety tab: seven groups, each saved by itself as one draft revision. What
  // no operator can change stands beside them as text, in a block marked data-floor, with its
  // reason and with no control in it. The frame holds what was read, so that a save which
  // answers after the tab was left and opened again is seen in the new one: load reads it
  // again, and head reads the frame's draft.
  let {
    data,
    load,
    head,
    onSignedOut,
  }: { data: Markets | null; load: () => Promise<void>; head: () => Promise<boolean>; onSignedOut: () => void } = $props();

  // Every word this component shows is a row of copy.json, but for the pack's own text, a
  // finding's, and the reasons and the word list the instance sends.
  const t = {
    reading: copy['console.markets.reading'],
    unavailable: copy['console.markets.unavailable'],
    noChecks: copy['console.markets.no_checks'],
    draftOnly: copy['console.markets.draft_only'],
    save: copy['console.markets.save'],
    saved: copy['console.markets.saved'],
    remove: copy['console.markets.remove'],
    row: copy['console.markets.row'],
    moved: copy['console.markets.moved'],
    showNewer: copy['console.markets.show_newer'],
    choose: copy['console.markets.choose'],
    refusedList: copy['console.markets.refused_list'],
    refusedListEnd: copy['console.markets.refused_list_end'],
    servedExplain: copy['console.markets.served.explain'],
    servedNone: copy['console.markets.served.none'],
    servedAdd: copy['console.markets.served.add'],
    addMarket: copy['console.markets.served.add_this'],
    servedNow: copy['console.markets.served.now'],
    servedLater: copy['console.markets.served.later'],
    servedClosed: copy['console.markets.served.closed'],
    uncovered: copy['console.markets.served.uncovered'],
    lacking: copy['console.markets.served.lacking'],
    lacksService: copy['console.markets.lacks.service'],
    lacksStatements: copy['console.markets.lacks.statements'],
    resourcesPack: copy['console.markets.resources.pack'],
    resourcesOwn: copy['console.markets.resources.own'],
    resourcesExplain: copy['console.markets.resources.explain'],
    resourcesNone: copy['console.markets.resources.none'],
    beside: copy['console.markets.resources.beside'],
    country: copy['console.markets.resources.country'],
    language: copy['console.markets.resources.language'],
    ages: copy['console.markets.resources.ages'],
    verified: copy['console.markets.resources.verified'],
    addCountry: copy['console.markets.resources.add_row'],
    removeCountry: copy['console.markets.resources.remove_row'],
    addService: copy['console.markets.resources.add_service'],
    removeService: copy['console.markets.resources.remove_service'],
    service: copy['console.markets.resources.service'],
    statementsPack: copy['console.markets.statements.pack'],
    statementsExplain: copy['console.markets.statements.explain'],
    statementsNone: copy['console.markets.statements.none'],
    needsKey: copy['console.markets.statements.needs_key'],
    addLanguage: copy['console.markets.statements.add_row'],
    removeLanguage: copy['console.markets.statements.remove_row'],
    closuresPack: copy['console.markets.closures.pack'],
    closuresExplain: copy['console.markets.closures.explain'],
    closuresNone: copy['console.markets.closures.none'],
    closeCountry: copy['console.markets.closures.country'],
    closeRegion: copy['console.markets.closures.region'],
    closeWhole: copy['console.markets.closures.whole'],
    addClosure: copy['console.markets.closures.add_this'],
    already: copy['console.markets.closures.already'],
    forTeaching: copy['console.markets.closures.for_teaching'],
    forWellbeing: copy['console.markets.closures.for_wellbeing'],
    forBoth: copy['console.markets.closures.for_both'],
    options: copy['console.markets.options.heading'],
    standard: copy['console.markets.options.default'],
    optionWords: copy['console.markets.option.words'],
    optionStays: copy['console.markets.option.stays'],
    fixedHeading: copy['console.markets.fixed.heading'],
    otherInvalid: copy['console.business.invalid.other'],
    failed: copy['console.business.status.failed'],
  };

  const ages: Record<string, string> = {
    '18_24': copy['console.markets.ages.18_24'],
    '25_plus': copy['console.markets.ages.25_plus'],
  };
  const lines: { key: keyof Service; label: string; type: 'text' | 'date' }[] = [
    { key: 'name', label: copy['console.markets.resources.name'], type: 'text' },
    { key: 'phone', label: copy['console.markets.resources.phone'], type: 'text' },
    { key: 'text', label: copy['console.markets.resources.text'], type: 'text' },
    { key: 'url', label: copy['console.markets.resources.url'], type: 'text' },
    { key: 'hours', label: copy['console.markets.resources.hours'], type: 'text' },
    { key: 'verified_on', label: copy['console.markets.resources.verified_on'], type: 'date' },
  ];
  const five: { key: Exclude<keyof StatementSet, 'language'>; label: string }[] = [
    { key: 'risk_to_self', label: copy['console.markets.statements.risk_to_self'] },
    { key: 'risk_to_another', label: copy['console.markets.statements.risk_to_another'] },
    { key: 'medical_alcohol', label: copy['console.markets.statements.medical_alcohol'] },
    { key: 'medical_sedative', label: copy['console.markets.statements.medical_sedative'] },
    { key: 'beyond_scope', label: copy['console.markets.statements.beyond_scope'] },
  ];
  const numbers: { field: 'break_prompt_minutes' | 'spend_ceiling_usd'; label: string; bounds: string }[] = [
    {
      field: 'break_prompt_minutes',
      label: copy['console.markets.break.label'],
      bounds: copy['console.markets.break.bounds'],
    },
    {
      field: 'spend_ceiling_usd',
      label: copy['console.markets.ceiling.label'],
      bounds: copy['console.markets.ceiling.bounds'],
    },
  ];
  const boundsTo = copy['console.markets.break.to'];
  const boundsEnd = copy['console.markets.break.end'];
  const ceilingExplain = copy['console.markets.ceiling.explain'];
  const optionNames: Record<string, string> = {
    no_decision_turn: copy['console.markets.option.no_decision_turn'],
    no_dormant_capability: copy['console.markets.option.no_dormant_capability'],
    approval_words: copy['console.markets.option.approval_words'],
    strict_no_emotion_inference: copy['console.markets.option.strict_no_emotion_inference'],
    strict_immediate_waveform_deletion: copy['console.markets.option.strict_immediate_waveform_deletion'],
    strict_no_voice_identity: copy['console.markets.option.strict_no_voice_identity'],
  };
  const optionWords: Record<string, string> = {
    on: copy['console.markets.word.on'],
    off: copy['console.markets.word.off'],
    permitted: copy['console.markets.word.permitted'],
    refused: copy['console.markets.word.refused'],
  };

  const labels = { ...businessLabels, ...knowledgeLabels, ...marketsLabels, ...optionNames };

  // What is said for each reason word an invalid value comes back with, and for each other
  // refusal the instance names.
  const reasons: Record<string, string> = {
    unknown_field: copy['console.business.invalid.unknown_field'],
    wrong_value: copy['console.business.invalid.wrong_value'],
    not_utf8: copy['console.business.invalid.not_utf8'],
    too_long: copy['console.business.invalid.too_long'],
    not_one_line: copy['console.business.invalid.not_one_line'],
    control_character: copy['console.business.invalid.control_character'],
    too_many_rows: copy['console.markets.invalid.too_many_rows'],
    duplicate_row: copy['console.markets.invalid.duplicate_row'],
    not_a_country: copy['console.markets.invalid.not_a_country'],
    not_a_region: copy['console.markets.invalid.not_a_region'],
    not_a_language: copy['console.markets.invalid.not_a_language'],
    no_name: copy['console.markets.invalid.no_name'],
    no_contact: copy['console.markets.invalid.no_contact'],
    not_a_phone: copy['console.markets.invalid.not_a_phone'],
    not_a_web_address: copy['console.markets.invalid.not_a_web_address'],
    not_a_day: copy['console.markets.invalid.not_a_day'],
    statements_missing: copy['console.markets.invalid.statements_missing'],
    not_a_whole_number: copy['console.markets.invalid.not_a_whole_number'],
    out_of_range: copy['console.markets.invalid.out_of_range'],
    not_a_choice: copy['console.markets.invalid.not_a_choice'],
    bad_row: copy['console.markets.invalid.bad_row'],
  };
  const words: Record<string, string> = {
    draft_moved: copy['console.business.status.draft_moved'],
    checks_unavailable: copy['console.business.status.checks_unavailable'],
    store_unavailable: copy['console.business.status.store_unavailable'],
  };

  let message = $state('');
  type Answer = { message: string } | { findings: Finding[]; more: number };
  let answers = $state<Record<string, Answer>>({});
  let busy = $state(false);

  // The place chosen in each group's own list, before it is added.
  let market = $state('');
  let closing = $state('');
  let closingRegion = $state('');

  // read reads the tab again and reports whether it did. What was read before stays in view.
  async function read(): Promise<boolean> {
    try {
      await load();
      message = '';
      return true;
    } catch (err) {
      const code = err instanceof Refused ? err.code : '';
      if (code === 'signed_out') {
        onSignedOut();
      }
      message = code === 'checks_unavailable' ? t.noChecks : t.unavailable;
      return false;
    }
  }

  onMount(() => void read());

  // stored is a list as the draft holds it, in the form a save takes.
  function stored<F extends keyof Lists>(field: F): Lists[F] {
    const from: Lists = {
      markets: (data?.markets ?? []).map((m) => m.country),
      crisis_resources: $state.snapshot(data?.crisis_resources ?? []),
      crisis_statements: $state.snapshot(data?.crisis_statements ?? []).map(({ needs_key: _, ...set }) => set),
      closures: (data?.closures ?? []).map((c) => c.code),
    };
    return from[field];
  }

  const servedNow = $derived(unsaved.lists.markets ?? stored('markets'));
  const own = $derived(unsaved.lists.crisis_resources ?? stored('crisis_resources'));
  const written = $derived(unsaved.lists.crisis_statements ?? stored('crisis_statements'));
  const closed = $derived(unsaved.lists.closures ?? stored('closures'));

  const countries = $derived(named(data?.countries ?? [], country));
  const languages = $derived(named(data?.languages ?? [], language));
  const packLanguages = $derived(new Set((data?.pack_statements ?? []).map((s) => s.language.slice(0, 2))));
  const regionsOf = $derived((data?.regions ?? []).filter((code) => code.startsWith(closing + '-')));

  // fixed is each fixed block's reason, as the instance gives it.
  const fixed = $derived(Object.fromEntries((data?.floor ?? []).map((item) => [item.id, item.reason])));

  // edited takes "saved as draft" away from a group that no longer shows what was saved. A
  // refusal stays while the operator mends what it quotes.
  function edited(field: string) {
    const given = answers[field];
    if (given && 'message' in given && given.message === t.saved) {
      delete answers[field];
    }
  }

  // edit is a list the operator may change: the unsaved one, begun from the draft's.
  function edit<F extends keyof Lists>(field: F): Lists[F] {
    edited(field);
    if (unsaved.lists[field] === null) {
      unsaved.lists[field] = stored(field) as (typeof unsaved.lists)[F];
      unsaved.began[field] = JSON.stringify(stored(field));
    }
    return unsaved.lists[field] as Lists[F];
  }

  // moved reports whether the draft holds another list by now than the one an unsaved one was
  // begun from: a save would put the operator's rows in the place of rows they have not seen.
  const moved = (field: keyof Lists) =>
    data !== null && unsaved.lists[field] !== null && unsaved.began[field] !== JSON.stringify(stored(field));

  // showNewer lets go of the unsaved rows, so that the draft's own are shown.
  function showNewer(field: keyof Lists) {
    unsaved.lists[field] = null;
    delete answers[field];
  }

  // focus moves the keyboard to a control once the page shows it: the first of a row that was
  // added, or the group's own when the control in hand was taken away.
  async function focus(id: string) {
    await tick();
    document.getElementById(id)?.focus();
  }

  function addMarket() {
    if (market && !servedNow.includes(market)) {
      edit('markets').push(market);
    }
    market = '';
  }

  function addCountry() {
    const at = edit('crisis_resources').push({
      country: '',
      language: '',
      age_bands: [...(data?.age_bands ?? [])],
      services: [blank()],
    });
    void focus('resource-' + (at - 1) + '-country');
  }

  const blank = (): Service => ({ name: '', phone: '', text: '', url: '', hours: '', verified_on: '' });

  function setAge(row: number, band: string, on: boolean) {
    const kept = edit('crisis_resources')[row];
    kept.age_bands = (data?.age_bands ?? []).filter((b) => (b === band ? on : kept.age_bands.includes(b)));
  }

  function addLanguage() {
    const at = edit('crisis_statements').push({
      language: '',
      risk_to_self: '',
      risk_to_another: '',
      medical_alcohol: '',
      medical_sedative: '',
      beyond_scope: '',
    });
    void focus('statements-' + (at - 1) + '-language');
  }

  function addClosure() {
    const code = closingRegion || closing;
    if (code && !closed.includes(code)) {
      edit('closures').push(code);
    }
    closing = '';
    closingRegion = '';
  }

  // take removes a row and leaves the keyboard on the group's own control. An answer that
  // names a row by its number goes with it: the rows after it have other numbers now.
  function take<F extends keyof Lists>(field: F, at: number, control: string) {
    edit(field).splice(at, 1);
    delete answers[field];
    void focus(control);
  }

  // run saves one field and shows its answer under it. shown says whether the field still
  // shows what was sent, and only then is it called saved; release lets go of what was typed,
  // once the draft was read again, or notes that more was typed since.
  async function run(field: string, value: unknown, shown: () => boolean, release: (all: boolean) => void) {
    if (!data) {
      return;
    }
    busy = true;
    delete answers[field];
    try {
      const saved = await saveMarkets(data.revision_id, field, value);
      if (saved.kind === 'refused') {
        answers[field] = { findings: saved.findings, more: saved.more };
      } else if (saved.kind === 'invalid') {
        const said = reasons[saved.reason] ?? t.otherInvalid;
        answers[field] = { message: saved.row ? t.row + saved.row + ': ' + said : said };
      } else {
        const [again] = await Promise.all([read(), head()]);
        const all = shown();
        if (again) {
          release(all);
        }
        if (all) {
          answers[field] = { message: t.saved };
        }
      }
    } catch (err) {
      const code = err instanceof Refused ? err.code : '';
      if (code === 'signed_out') {
        onSignedOut();
        return;
      }
      if (code === 'draft_moved') {
        await Promise.all([read(), head()]);
      }
      answers[field] = { message: words[code] ?? t.failed };
    } finally {
      busy = false;
    }
  }

  // saveList saves a list whole. A place chosen and not yet added is added first: the operator
  // who chose it and pressed the button would otherwise read "saved" of a list without it.
  function saveList(field: keyof Lists) {
    if (field === 'markets') {
      addMarket();
    } else if (field === 'closures') {
      addClosure();
    }
    const list = $state.snapshot(unsaved.lists[field] ?? stored(field));
    const sent = JSON.stringify(list);
    return run(
      field,
      field === 'closures' ? (list as string[]).map((code) => ({ code })) : list,
      () => JSON.stringify(unsaved.lists[field] ?? list) === sent,
      (all) => {
        if (all) {
          unsaved.lists[field] = null;
        } else {
          unsaved.began[field] = JSON.stringify(stored(field));
        }
      },
    );
  }

  function saveText(field: string, inForce: string) {
    const value = unsaved.texts[field] ?? inForce;
    return run(
      field,
      value,
      () => (unsaved.texts[field] ?? value) === value,
      (all) => {
        if (all) {
          delete unsaved.texts[field];
        }
      },
    );
  }

  function type(field: string, value: string) {
    edited(field);
    unsaved.texts[field] = value;
  }

  const lack = (m: Market) =>
    m.language ? t.lacksStatements + language(m.language) : t.lacksService + (ages[m.lacks] ?? m.lacks);

  const bands = (list: string[]) => list.map((band) => ages[band] ?? band).join(', ');

  const contacts = (s: Service) => [s.name, s.phone, s.text, s.url, s.hours].filter((part) => part !== '').join(', ');

  const profilesOf = (c: Closed) =>
    c.profiles.length > 1 ? t.forBoth : c.profiles[0] === 'teaching_profile' ? t.forWellbeing : t.forTeaching;

  const bounded = (field: 'break_prompt_minutes' | 'spend_ceiling_usd'): Bounded =>
    data?.[field] ?? { value: 0, least: 0, most: 0, default: 0 };
</script>

{#snippet answer(field: string, opening = '')}
  {@const given = answers[field]}
  <div class="answer" id={'answer-' + field} role="status" aria-live="polite">
    {#if field in unsaved.lists && moved(field as keyof Lists)}
      <p class="mark">{t.moved}</p>
    {/if}
    {#if given && 'findings' in given}
      <Refusal findings={given.findings} more={given.more} {field} {labels} {opening} />
    {:else if given}
      <p>{given.message}</p>
    {/if}
  </div>
{/snippet}

{#snippet newer(field: keyof Lists)}
  {#if moved(field)}
    <button class="text" type="button" onclick={() => showNewer(field)}>{t.showNewer}</button>
  {/if}
{/snippet}

{#snippet refusedList(field: string)}
  {#each (data?.refused ?? []).filter((r) => r.field === field) as list (list.field)}
    <p class="mark">{t.refusedList}{list.detail}{t.refusedListEnd}</p>
  {/each}
{/snippet}

{#snippet codes(rows: { code: string; name: string }[])}
  {#each rows as row (row.code)}
    <option value={row.code}>{row.name}</option>
  {/each}
{/snippet}

{#snippet number(row: (typeof numbers)[number])}
  {@const held = bounded(row.field)}
  <label for={'field-' + row.field}>{row.label}</label>
  <input
    id={'field-' + row.field}
    class="short"
    type="text"
    inputmode="numeric"
    autocomplete="off"
    aria-describedby="bounds-{row.field} answer-{row.field}"
    value={unsaved.texts[row.field] ?? String(held.value)}
    oninput={(event) => type(row.field, event.currentTarget.value)}
  />
  <p class="note" id={'bounds-' + row.field}>{row.bounds}{held.least}{boundsTo}{held.most}{boundsEnd} {t.standard}{held.default}{boundsEnd}</p>
  {@render answer(row.field)}
  <button class="primary" type="submit" disabled={busy}>{t.save}</button>
{/snippet}

{#if data}
  <div class="form">
    <div class="answer">
      <p class="note">{t.draftOnly}</p>
      <div role="status" aria-live="polite">
        {#if message}
          <p class="mark">{message}</p>
        {/if}
      </div>
    </div>

    <form class="card" aria-labelledby="markets-heading" onsubmit={(event) => (event.preventDefault(), saveList('markets'))}>
      <h2 id="markets-heading">{marketsLabels.markets}</h2>
      <p class="note">{t.servedExplain}</p>
      {#if servedNow.length === 0}
        <p>{t.servedNone}</p>
      {:else}
        <ul class="rows">
          {#each servedNow as code, i (code)}
            {@const known = data.markets.find((m) => m.country === code)}
            <li>
              <span class="value">{country(code)}</span>
              <button class="text" type="button" onclick={() => take('markets', i, 'add-market')}>{t.remove}{country(code)}</button>
              {#if known && !known.covered}
                <p class="mark">{t.uncovered}{lack(known)}</p>
              {/if}
              {#if known?.closed}
                <p class="mark">{t.servedClosed}</p>
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
      <label for="add-market">{t.servedAdd}</label>
      <div class="actions">
        <select id="add-market" bind:value={market}>
          <option value="">{t.choose}</option>
          <optgroup label={t.servedNow}>
            {@render codes(countries.filter((c) => data?.covered.includes(c.code) && !servedNow.includes(c.code)))}
          </optgroup>
          <optgroup label={t.servedLater}>
            {@render codes(countries.filter((c) => !data?.covered.includes(c.code) && !servedNow.includes(c.code)))}
          </optgroup>
        </select>
        <button class="text" type="button" onclick={addMarket}>{t.addMarket}</button>
      </div>
      {#if data.lacking.length > 0}
        <h3>{t.lacking}</h3>
        <ul class="plain">
          {#each data.lacking as row (row.country)}
            <li>{country(row.country)}: {lack(row)}</li>
          {/each}
        </ul>
      {/if}
      {@render answer('markets')}
      {@render newer('markets')}
      <button class="primary" type="submit" disabled={busy}>{t.save}</button>
    </form>

    <form class="card" aria-labelledby="resources-heading" onsubmit={(event) => (event.preventDefault(), saveList('crisis_resources'))}>
      <h2 id="resources-heading">{marketsLabels.crisis_resources}</h2>
      <div class="floor" data-floor="pack_services">
        <h3>{t.resourcesPack}</h3>
        <p class="note">{fixed.pack_services}</p>
        <ul class="plain">
          {#each data.pack_resources as row (row.country + row.language + row.age_bands.join())}
            <li>
              <span class="value">{country(row.country)}</span>, {language(row.language)}, {bands(row.age_bands)}
              <ul class="plain">
                {#each row.services as service, i (i)}
                  <li>{contacts(service)}{t.verified}{service.verified_on}</li>
                {/each}
              </ul>
            </li>
          {/each}
        </ul>
      </div>
      <h3>{t.resourcesOwn}</h3>
      <p class="note">{t.resourcesExplain}</p>
      {@render refusedList('crisis_resources')}
      {#if own.length === 0}
        <p>{t.resourcesNone}</p>
      {/if}
      {#each own as row, i (i)}
        {@const beside = data.pack_resources.filter((p) => p.country === row.country).flatMap((p) => p.services)}
        <fieldset class="row">
          <legend>{t.row}{i + 1}</legend>
          <label for={'resource-' + i + '-country'}>{t.country}</label>
          <select
            id={'resource-' + i + '-country'}
            value={row.country}
            onchange={(event) => (edit('crisis_resources')[i].country = event.currentTarget.value)}
          >
            <option value="">{t.choose}</option>
            {@render codes(countries)}
          </select>
          {#if beside.length > 0}
            <p class="note">{t.beside}{beside.map(contacts).join('; ')}</p>
          {/if}
          <label for={'resource-' + i + '-language'}>{t.language}</label>
          <select
            id={'resource-' + i + '-language'}
            value={row.language}
            onchange={(event) => (edit('crisis_resources')[i].language = event.currentTarget.value)}
          >
            <option value="">{t.choose}</option>
            {@render codes(languages)}
          </select>
          <div class="actions" role="group" aria-label={t.ages}>
            <span class="note">{t.ages}</span>
            {#each data.age_bands as band (band)}
              <label class="check">
                <input
                  type="checkbox"
                  checked={row.age_bands.includes(band)}
                  onchange={(event) => setAge(i, band, event.currentTarget.checked)}
                />
                {ages[band] ?? band}
              </label>
            {/each}
          </div>
          {#each row.services as service, j (j)}
            <div class="service" role="group" aria-label={t.service + (j + 1)}>
              <h4>{t.service}{j + 1}</h4>
              {#each lines as line (line.key)}
                <label for={'resource-' + i + '-' + j + '-' + line.key}>{line.label}</label>
                <input
                  id={'resource-' + i + '-' + j + '-' + line.key}
                  type={line.type}
                  autocomplete="off"
                  value={service[line.key]}
                  oninput={(event) => (edit('crisis_resources')[i].services[j][line.key] = event.currentTarget.value)}
                />
              {/each}
              <button
                class="text"
                type="button"
                onclick={() => {
                  edit('crisis_resources')[i].services.splice(j, 1);
                  void focus('resource-' + i + '-add');
                }}>{t.removeService}</button
              >
            </div>
          {/each}
          <div class="actions">
            <button
              id={'resource-' + i + '-add'}
              class="text"
              type="button"
              onclick={() => {
                const at = edit('crisis_resources')[i].services.push(blank());
                void focus('resource-' + i + '-' + (at - 1) + '-name');
              }}>{t.addService}</button
            >
            <button class="text" type="button" onclick={() => take('crisis_resources', i, 'add-resource')}>{t.removeCountry}</button>
          </div>
        </fieldset>
      {/each}
      <button id="add-resource" class="text" type="button" onclick={addCountry}>{t.addCountry}</button>
      {@render answer('crisis_resources')}
      {@render newer('crisis_resources')}
      <button class="primary" type="submit" disabled={busy}>{t.save}</button>
    </form>

    <form class="card" aria-labelledby="statements-heading" onsubmit={(event) => (event.preventDefault(), saveList('crisis_statements'))}>
      <h2 id="statements-heading">{marketsLabels.crisis_statements}</h2>
      <div class="floor" data-floor="pack_statements">
        <h3>{t.statementsPack}</h3>
        <p class="note">{fixed.pack_statements}</p>
        {#each data.pack_statements as set (set.language)}
          <h4>{language(set.language)}</h4>
          <dl>
            {#each five as one (one.key)}
              <dt>{one.label}</dt>
              <dd lang={set.language}>{set[one.key]}</dd>
            {/each}
          </dl>
        {/each}
      </div>
      <h3>{t.resourcesOwn}</h3>
      <p class="note">{t.statementsExplain}</p>
      {@render refusedList('crisis_statements')}
      {#if written.length === 0}
        <p>{t.statementsNone}</p>
      {/if}
      {#each written as set, i (i)}
        <fieldset class="row">
          <legend>{t.row}{i + 1}</legend>
          {#if data.crisis_statements.some((s) => s.language === set.language && s.needs_key)}
            <p class="mark">{t.needsKey}</p>
          {/if}
          <label for={'statements-' + i + '-language'}>{t.language}</label>
          <select
            id={'statements-' + i + '-language'}
            value={set.language}
            onchange={(event) => (edit('crisis_statements')[i].language = event.currentTarget.value)}
          >
            <option value="">{t.choose}</option>
            {@render codes(languages.filter((l) => !packLanguages.has(l.code) || l.code === set.language))}
          </select>
          {#each five as one (one.key)}
            <label for={'statements-' + i + '-' + one.key}>{one.label}</label>
            <textarea
              id={'statements-' + i + '-' + one.key}
              rows="4"
              lang={set.language || undefined}
              value={set[one.key]}
              oninput={(event) => (edit('crisis_statements')[i][one.key] = event.currentTarget.value)}
            ></textarea>
          {/each}
          <button class="text" type="button" onclick={() => take('crisis_statements', i, 'add-statements')}>{t.removeLanguage}</button>
        </fieldset>
      {/each}
      <button id="add-statements" class="text" type="button" onclick={addLanguage}>{t.addLanguage}</button>
      {@render answer('crisis_statements')}
      {@render newer('crisis_statements')}
      <button class="primary" type="submit" disabled={busy}>{t.save}</button>
    </form>

    <form class="card" aria-labelledby="closures-heading" onsubmit={(event) => (event.preventDefault(), saveList('closures'))}>
      <h2 id="closures-heading">{marketsLabels.closures}</h2>
      <div class="floor" data-floor="pack_closures">
        <h3>{t.closuresPack}</h3>
        <p class="note">{fixed.pack_closures}</p>
        <ul class="plain">
          {#each data.pack_closures as row, i (i)}
            <li><span class="value">{place(row.code)}</span>{profilesOf(row)}. {row.citations.join('; ')}</li>
          {/each}
        </ul>
      </div>
      <h3>{t.resourcesOwn}</h3>
      <p class="note">{t.closuresExplain}</p>
      {@render refusedList('closures')}
      {#if closed.length === 0}
        <p>{t.closuresNone}</p>
      {:else}
        <ul class="rows">
          {#each closed as code, i (code)}
            <li>
              <span class="value">{place(code)}</span>
              <button class="text" type="button" onclick={() => take('closures', i, 'close-country')}>{t.remove}{place(code)}</button>
              {#if data.closures.some((c) => c.code === code && c.already_closed)}
                <p class="mark">{t.already}</p>
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
      <label for="close-country">{t.closeCountry}</label>
      <select id="close-country" bind:value={closing} onchange={() => (closingRegion = '')}>
        <option value="">{t.choose}</option>
        {@render codes(countries)}
      </select>
      {#if regionsOf.length > 0}
        <label for="close-region">{t.closeRegion}</label>
        <select id="close-region" bind:value={closingRegion}>
          <option value="">{t.closeWhole}</option>
          {@render codes(named(regionsOf, region))}
        </select>
      {/if}
      <button class="text" type="button" onclick={addClosure}>{t.addClosure}</button>
      {@render answer('closures')}
      {@render newer('closures')}
      <button class="primary" type="submit" disabled={busy}>{t.save}</button>
    </form>

    <form
      class="card"
      aria-labelledby="break-heading"
      onsubmit={(event) => (event.preventDefault(), saveText('break_prompt_minutes', String(bounded('break_prompt_minutes').value)))}
    >
      <h2 id="break-heading">{marketsLabels.break_prompt_minutes}</h2>
      <div class="floor" data-floor="break_prompt">
        <p>{fixed.break_prompt}</p>
      </div>
      {@render number(numbers[0])}
    </form>

    <section class="card" aria-labelledby="options-heading">
      <h2 id="options-heading">{t.options}</h2>
      {#each data.options.filter((o) => o.field !== '') as option (option.id)}
        <form class="option" onsubmit={(event) => (event.preventDefault(), saveText(option.field, option.value))}>
          <fieldset aria-describedby="about-{option.id} answer-{option.field}">
            <legend>{optionNames[option.id] ?? option.id}</legend>
            <p class="note" id={'about-' + option.id}>{option.reason} {t.standard}{optionWords[option.default] ?? option.default}{boundsEnd}</p>
            {#if option.field === 'approval_words' && data.approval_list.length > 0}
              <p class="note">{t.optionWords}<span class="value">{data.approval_list.join(', ')}</span></p>
            {/if}
            <div class="actions">
              {#each option.words as word (word)}
                <label class="check">
                  <input
                    type="radio"
                    name={option.field}
                    value={word}
                    checked={(unsaved.texts[option.field] ?? option.value) === word}
                    onchange={() => type(option.field, word)}
                  />
                  {optionWords[word] ?? word}
                </label>
              {/each}
            </div>
          </fieldset>
          {@render answer(option.field, option.field === 'approval_words' ? t.optionStays : '')}
          <button class="primary" type="submit" disabled={busy}>{t.save}</button>
        </form>
      {/each}
      <div class="floor" data-floor="strict_options">
        <p>{fixed.strict_options}</p>
        <dl>
          {#each data.options.filter((o) => o.field === '') as option (option.id)}
            <dt>{optionNames[option.id] ?? option.id}: {optionWords[option.value] ?? option.value}</dt>
            <dd>{option.reason}</dd>
          {/each}
        </dl>
      </div>
    </section>

    <form
      class="card"
      aria-labelledby="ceiling-heading"
      onsubmit={(event) => (event.preventDefault(), saveText('spend_ceiling_usd', String(bounded('spend_ceiling_usd').value)))}
    >
      <h2 id="ceiling-heading">{marketsLabels.spend_ceiling_usd}</h2>
      <p class="note">{ceilingExplain}</p>
      {@render number(numbers[1])}
    </form>

    <section class="card" aria-labelledby="fixed-heading">
      <h2 id="fixed-heading">{t.fixedHeading}</h2>
      <div class="floor" data-floor="stored_fields">
        <p>{fixed.stored_fields}</p>
      </div>
      <div class="floor" data-floor="tags">
        <p>{fixed.tags}</p>
      </div>
    </section>
  </div>
{:else}
  <p class="note" role="status">{message || t.reading}</p>
{/if}

<style>
  .form {
    display: grid;
    gap: var(--space-5);
    max-width: var(--space-reading-max);
  }
  .card,
  .option {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    justify-items: start;
    gap: var(--space-3);
  }
  .card {
    padding: var(--space-5);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--bg-card);
    color: var(--fg-2);
  }
  .option {
    width: 100%;
    padding-bottom: var(--space-4);
    border-bottom: 1px solid var(--border);
  }
  h2,
  h3,
  h4,
  p,
  dl,
  dd {
    margin: 0;
  }
  p,
  li,
  dd {
    overflow-wrap: anywhere;
  }
  h2,
  h4,
  dt,
  legend,
  label {
    font-family: var(--type-label-font-family);
    font-size: var(--type-label-font-size);
    font-weight: var(--type-label-font-weight);
    letter-spacing: var(--type-label-letter-spacing);
    color: var(--fg-1);
  }
  h3 {
    font: inherit;
    color: var(--fg-3);
  }
  .note {
    color: var(--fg-3);
  }
  .value {
    color: var(--fg-1);
    overflow-wrap: anywhere;
  }
  .mark {
    padding-left: var(--space-3);
    border-left: 2px solid var(--accent-500);
  }
  .floor {
    display: grid;
    gap: var(--space-3);
    box-sizing: border-box;
    width: 100%;
    padding: var(--space-4);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
  }
  dl {
    display: grid;
    gap: var(--space-1);
  }
  dd {
    margin-bottom: var(--space-2);
    white-space: pre-wrap;
  }
  .plain,
  .rows {
    display: grid;
    gap: var(--space-2);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .rows {
    width: 100%;
  }
  .rows li {
    display: grid;
    grid-template-columns: 1fr auto;
    align-items: center;
    gap: 0 var(--space-3);
  }
  .rows .mark {
    grid-column: 1 / -1;
  }
  fieldset {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    justify-items: start;
    gap: var(--space-3);
    box-sizing: border-box;
    width: 100%;
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend {
    margin-bottom: var(--space-2);
    padding: 0;
  }
  .row,
  .service {
    padding-left: var(--space-4);
    border-left: 1px solid var(--border);
  }
  .service {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    justify-items: start;
    gap: var(--space-2);
    box-sizing: border-box;
    width: 100%;
  }
  input[type='text'],
  input[type='date'],
  select,
  textarea {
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
  input.short,
  input[type='date'] {
    max-width: 12rem;
  }
  .actions select {
    flex: 1;
    width: auto;
    min-width: 12rem;
  }
  textarea {
    resize: vertical;
  }
  .check {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--space-touch-min);
  }
  input[type='radio'],
  input[type='checkbox'] {
    margin: 0;
    accent-color: var(--btn-primary-bg);
  }
  .answer,
  .actions {
    width: 100%;
  }
  .actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2) var(--space-4);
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
