<script lang="ts">
  import { Refused, saveImage, saveValue, type Business, type DocumentField, type Finding, type Image, type Saved } from './api';
  import Refusal from './Refusal.svelte';
  import { short } from './words';
  import { unsaved, type ChoiceField, type TextField } from './unsaved.svelte';
  import copy from './copy.json';

  // The Business tab: each field is saved by itself, as one draft revision. draft is the head
  // as the frame last read it, and read reads it again.
  let {
    draft,
    unavailable,
    read,
    onSignedOut,
  }: { draft: Business | null; unavailable: boolean; read: () => Promise<boolean>; onSignedOut: () => void } = $props();

  // Every word this component shows is a row of copy.json, but for a role's name and a
  // finding's own text, which the instance sends.
  const t = {
    reading: copy['console.business.reading'],
    unavailable: copy['console.business.unavailable'],
    save: copy['console.business.save'],
    saved: copy['console.business.saved'],
    host: copy['console.business.domain.host'],
    nothingMoves: copy['console.business.domain.nothing_moves'],
    colours: copy['console.business.colours.heading'],
    coloursExplain: copy['console.business.colours.explain'],
    own: copy['console.business.colours.own'],
    limitBytes: copy['console.business.image.limit.bytes'],
    limitSide: copy['console.business.image.limit.side'],
    limitEnd: copy['console.business.image.limit.end'],
    likeness: copy['console.business.image.likeness'],
    remove: copy['console.business.image.remove'],
    profile: copy['console.business.profile.heading'],
    noProfile: copy['console.business.profile.none'],
    storedProfile: copy['console.business.profile.stored'],
    changingProfile: copy['console.business.profile.changing'],
    refusedProfile: copy['console.business.profile.refused'],
    position: copy['console.business.position.heading'],
    positionExplain: copy['console.business.position.explain'],
    documents: copy['console.business.documents.heading'],
    isDefault: copy['console.business.documents.default'],
    documentVersion: copy['console.business.documents.version'],
    noneChosen: copy['console.business.image.none_chosen'],
    failed: copy['console.business.status.failed'],
    otherInvalid: copy['console.business.invalid.other'],
    imageTooLarge: copy['console.business.invalid.image_too_large'],
  };

  const texts: { field: Exclude<TextField, DocumentField>; label: string }[] = [
    { field: 'name', label: copy['console.business.name.label'] },
    { field: 'tagline', label: copy['console.business.tagline.label'] },
    { field: 'domain', label: copy['console.business.domain.label'] },
    { field: 'intended_purpose', label: copy['console.business.purpose.label'] },
  ];
  // What members read, which is held apart in the draft: with none stored, its field starts
  // from the scaffold's draft, and the instance refuses that as it stands.
  const documents: { field: DocumentField; label: string; help: string }[] = [
    {
      field: 'member_terms',
      label: copy['console.business.documents.terms'],
      help: copy['console.business.documents.terms_help'],
    },
    {
      field: 'privacy_notice',
      label: copy['console.business.documents.privacy'],
      help: copy['console.business.documents.privacy_help'],
    },
    {
      field: 'suitability_statement',
      label: copy['console.business.documents.suitability'],
      help: copy['console.business.documents.suitability_help'],
    },
  ];
  // The two profiles by their stored names, which read backwards and are never shown, and the
  // two choices of the course position.
  const profiles = [
    {
      value: 'core',
      label: copy['console.business.profile.teaching.label'],
      explain: copy['console.business.profile.teaching.explain'],
    },
    {
      value: 'teaching_profile',
      label: copy['console.business.profile.wellbeing.label'],
      explain: copy['console.business.profile.wellbeing.explain'],
    },
  ];
  const positions = [
    { value: 'hidden', label: copy['console.business.position.hidden'], explain: '' },
    { value: 'shown', label: copy['console.business.position.shown'], explain: '' },
  ];
  const grounds = [
    { ground: 'light', heading: copy['console.business.colours.light'] },
    { ground: 'dark', heading: copy['console.business.colours.dark'] },
    { ground: 'dark_card', heading: copy['console.business.colours.dark_card'] },
  ];
  const images: { field: Image; label: string; alt: string }[] = [
    { field: 'logo', label: copy['console.business.image.logo.label'], alt: copy['console.business.image.logo.alt'] },
    {
      field: 'backdrop',
      label: copy['console.business.image.backdrop.label'],
      alt: copy['console.business.image.backdrop.alt'],
    },
  ];

  // Each field's label, for a refusal that quotes a passage of another field.
  const labels: Record<string, string> = {
    ...Object.fromEntries([...texts, ...documents, ...images].map((row) => [row.field, row.label])),
    colours: t.colours,
    document: copy['console.knowledge.document'],
    persona: copy['console.persona.persona.label'],
    manner: copy['console.persona.manner.label'],
    rationale: copy['console.persona.rationale.label'],
  };

  // What is said for each reason word an invalid value comes back with, and for each other
  // refusal the instance names.
  const reasons: Record<string, string> = {
    unknown_field: copy['console.business.invalid.unknown_field'],
    wrong_value: copy['console.business.invalid.wrong_value'],
    not_utf8: copy['console.business.invalid.not_utf8'],
    too_long: copy['console.business.invalid.too_long'],
    not_one_line: copy['console.business.invalid.not_one_line'],
    control_character: copy['console.business.invalid.control_character'],
    not_a_host_name: copy['console.business.invalid.not_a_host_name'],
    not_a_colour: copy['console.business.invalid.not_a_colour'],
    unknown_role: copy['console.business.invalid.unknown_role'],
    not_an_image: copy['console.business.invalid.not_an_image'],
    image_too_large: t.imageTooLarge,
    image_too_wide: copy['console.business.invalid.image_too_wide'],
    image_stored_too_large: copy['console.business.invalid.image_stored_too_large'],
    not_a_profile: copy['console.business.invalid.not_a_profile'],
    not_a_position_choice: copy['console.business.invalid.not_a_position_choice'],
    not_in_this_profile: copy['console.business.invalid.not_in_this_profile'],
    still_a_draft: copy['console.business.invalid.still_a_draft'],
    required: copy['console.business.invalid.required'],
  };
  const words: Record<string, string> = {
    draft_moved: copy['console.business.status.draft_moved'],
    checks_unavailable: copy['console.business.status.checks_unavailable'],
    store_unavailable: copy['console.business.status.store_unavailable'],
  };

  // The files chosen, and each field's last answer.
  let files = $state<Partial<Record<Image, File>>>({});
  type Answer = { message: string } | { findings: Finding[]; more: number };
  let answers = $state<Record<string, Answer>>({});
  let busy = $state(false);

  const colours = $derived(unsaved.colours ?? draft?.colours ?? {});

  // edited takes "saved as draft" away from a field that no longer shows what was saved. A
  // refusal stays while the operator mends what it quotes.
  function edited(field: string) {
    const given = answers[field];
    if (given && 'message' in given && given.message === t.saved) {
      delete answers[field];
    }
  }

  function type(field: TextField, value: string) {
    edited(field);
    unsaved.texts[field] = value;
  }

  function choose(field: ChoiceField, value: string) {
    edited(field);
    unsaved.choices[field] = value;
  }

  function setColour(role: string, value: string | null) {
    edited('colours');
    const next = { ...colours };
    if (value === null) {
      delete next[role];
    } else {
      next[role] = value;
    }
    unsaved.colours = next;
  }

  // run saves one field and shows its answer under it. The operator can go on typing while
  // it is on its way: shown says whether the field still shows what was sent, and only then
  // is it called saved. release lets go of what was typed, once the head was read again.
  // imageRoute reads a body the instance could not take as a file over the limit, which is
  // what cuts one.
  async function run(
    field: string,
    save: (parent: string) => Promise<Saved>,
    shown: () => boolean,
    release: () => void,
    imageRoute = false,
  ) {
    if (!draft) {
      return;
    }
    busy = true;
    delete answers[field];
    try {
      const saved = await save(draft.revision_id);
      if (saved.kind === 'refused') {
        answers[field] = { findings: saved.findings, more: saved.more };
      } else if (saved.kind === 'invalid') {
        answers[field] = { message: reasons[saved.reason] ?? t.otherInvalid };
      } else {
        const again = await read();
        if (shown()) {
          if (again) {
            release();
          }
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
        await read();
        // The newer draft may have left the wellbeing profile, and the position's group with
        // it: the answer goes under the profile, and a choice that is no longer one is let go.
        if (field === 'course_position' && draft.profile !== 'teaching_profile') {
          delete unsaved.choices.course_position;
          answers.profile = { message: reasons.not_in_this_profile };
          return;
        }
      }
      answers[field] = { message: imageRoute && code === 'bad_request' ? t.imageTooLarge : (words[code] ?? t.failed) };
    } finally {
      busy = false;
    }
  }

  const versionLine = (version: string) => t.documentVersion.replace('{version}', short(version));
  const isDocument = (field: TextField): field is DocumentField => documents.some((row) => row.field === field);

  // shownText is what a text's field shows: what was typed, or what is in the draft.
  function shownText(field: TextField) {
    const typed = unsaved.texts[field];
    if (typed !== undefined || !draft) return typed ?? '';
    return isDocument(field) ? draft.documents[field].text || draft.documents[field].default : draft[field];
  }

  function saveText(field: TextField) {
    const value = shownText(field);
    return run(
      field,
      (parent) => saveValue(parent, field, value),
      () => (unsaved.texts[field] ?? value) === value,
      () => delete unsaved.texts[field],
    );
  }

  // A saved profile lets go of the course position too: what was chosen under the profile
  // before it is no choice of this one's. A save of the profile that stands changes nothing.
  function saveChoice(field: ChoiceField) {
    const before = draft?.[field] ?? '';
    const value = unsaved.choices[field] ?? before;
    return run(
      field,
      (parent) => saveValue(parent, field, value),
      () => (unsaved.choices[field] ?? value) === value,
      () => {
        delete unsaved.choices[field];
        if (field === 'profile' && value !== before) {
          delete unsaved.choices.course_position;
          delete answers.course_position;
        }
      },
    );
  }

  function saveColours() {
    const value = colours;
    return run(
      'colours',
      (parent) => saveValue(parent, 'colours', value),
      () => (unsaved.colours ?? value) === value,
      () => (unsaved.colours = null),
    );
  }

  function saveFile(field: Image) {
    const file = files[field];
    if (!file) {
      answers[field] = { message: t.noneChosen };
      return;
    }
    if (draft && file.size > draft.limits[field].bytes) {
      answers[field] = { message: t.imageTooLarge };
      return;
    }
    return sendImage(field, file);
  }

  // sendImage saves a file, or with none removes the image.
  function sendImage(field: Image, file: File | null) {
    const chosen = files[field];
    return run(
      field,
      (parent) => saveImage(parent, field, file),
      () => files[field] === chosen,
      () => {},
      true,
    );
  }
</script>

{#snippet answer(field: string)}
  {@const given = answers[field]}
  <div class="answer" id={'answer-' + field} role="status" aria-live="polite">
    {#if given && 'findings' in given}
      <Refusal
        findings={given.findings}
        more={given.more}
        {field}
        {labels}
        opening={field === 'profile' ? t.refusedProfile : ''}
      />
    {:else if given}
      <p>{given.message}</p>
    {/if}
  </div>
{/snippet}

{#snippet choices(field: ChoiceField, rows: { value: string; label: string; explain: string }[], stored: string)}
  {#each rows as row (row.value)}
    <div class="choice">
      <label>
        <input
          type="radio"
          name={field}
          value={row.value}
          checked={(unsaved.choices[field] ?? stored) === row.value}
          aria-describedby={row.explain ? 'explain-' + row.value : undefined}
          onchange={() => choose(field, row.value)}
        />
        {row.label}
      </label>
      {#if row.explain}
        <p class="note" id={'explain-' + row.value}>{row.explain}</p>
      {/if}
    </div>
  {/each}
{/snippet}

{#if draft}
  <div class="form">
    <form class="card" onsubmit={(event) => (event.preventDefault(), saveChoice('profile'))}>
      <fieldset aria-describedby="about-profile answer-profile">
        <legend>{t.profile}</legend>
        <p class="note" id="about-profile">
          {#if draft.profile}
            {t.storedProfile}<span class="value">{profiles.find((p) => p.value === draft?.profile)?.label}</span>
          {:else}
            {t.noProfile}
          {/if}
        </p>
        {@render choices('profile', profiles, draft.profile)}
        <p class="note">{t.changingProfile}</p>
      </fieldset>
      {@render answer('profile')}
      <button class="primary" type="submit" disabled={busy}>{t.save}</button>
    </form>

    {#if draft.profile === 'teaching_profile'}
      <form class="card" onsubmit={(event) => (event.preventDefault(), saveChoice('course_position'))}>
        <fieldset aria-describedby="about-position answer-course_position">
          <legend>{t.position}</legend>
          <p class="note" id="about-position">{t.positionExplain}</p>
          {@render choices('course_position', positions, draft.course_position)}
        </fieldset>
        {@render answer('course_position')}
        <button class="primary" type="submit" disabled={busy}>{t.save}</button>
      </form>
    {/if}

    {#each texts as row (row.field)}
      <form class="card" onsubmit={(event) => (event.preventDefault(), saveText(row.field))}>
        <label for={'field-' + row.field}>{row.label}</label>
        {#if row.field === 'intended_purpose'}
          <textarea
            id={'field-' + row.field}
            rows="6"
            aria-describedby={'answer-' + row.field}
            value={shownText(row.field)}
            oninput={(event) => type(row.field, event.currentTarget.value)}
          ></textarea>
        {:else}
          <input
            id={'field-' + row.field}
            type="text"
            autocomplete="off"
            aria-describedby={'answer-' + row.field}
            value={shownText(row.field)}
            oninput={(event) => type(row.field, event.currentTarget.value)}
          />
        {/if}
        {#if row.field === 'domain'}
          <p class="note">{t.host}<span class="value">{draft.host}</span></p>
          <p class="note">{t.nothingMoves}</p>
        {/if}
        {@render answer(row.field)}
        <button class="primary" type="submit" disabled={busy}>{t.save}</button>
      </form>
    {/each}

    <h2 class="group">{t.documents}</h2>
    {#each documents as row (row.field)}
      {@const held = draft.documents[row.field]}
      {@const isDefault = !held.text && shownText(row.field) === held.default}
      <form class="card" onsubmit={(event) => (event.preventDefault(), saveText(row.field))}>
        <label for={'field-' + row.field}>{row.label}</label>
        <p class="note" id={'about-' + row.field}>{row.help}</p>
        {#if isDefault}
          <p class="note" id={'default-' + row.field}>{t.isDefault}</p>
        {/if}
        <textarea
          id={'field-' + row.field}
          rows="14"
          aria-describedby={(isDefault ? ['about', 'default', 'answer'] : ['about', 'answer']).map((part) => part + '-' + row.field).join(' ')}
          value={shownText(row.field)}
          oninput={(event) => type(row.field, event.currentTarget.value)}
        ></textarea>
        {#if held.version}
          <p class="note">{versionLine(held.version)}</p>
        {/if}
        {@render answer(row.field)}
        <button class="primary" type="submit" disabled={busy}>{t.save}</button>
      </form>
    {/each}

    <section class="card" aria-labelledby="colours-heading">
      <h2 id="colours-heading">{t.colours}</h2>
      <p class="note">{t.coloursExplain}</p>
      {#each grounds as set (set.ground)}
        <h3>{set.heading}</h3>
        <ul class="roles">
          {#each draft.defaults.filter((d) => d.ground === set.ground) as role (role.role)}
            <li>
              <input
                id={'role-' + role.role}
                type="color"
                disabled={!(role.role in colours)}
                value={colours[role.role] ?? role.value}
                oninput={(event) => setColour(role.role, event.currentTarget.value)}
              />
              <label for={'role-' + role.role} id={'role-name-' + role.role}>{role.role}</label>
              <label class="own">
                <input
                  type="checkbox"
                  aria-describedby={'role-name-' + role.role}
                  checked={role.role in colours}
                  onchange={(event) => setColour(role.role, event.currentTarget.checked ? role.value : null)}
                />
                {t.own}
              </label>
            </li>
          {/each}
        </ul>
      {/each}
      {@render answer('colours')}
      <button class="primary" type="button" disabled={busy} onclick={saveColours}>{t.save}</button>
    </section>

    {#each images as row (row.field)}
      <section class="card" aria-labelledby={'label-' + row.field}>
        <label for={'field-' + row.field} id={'label-' + row.field}>{row.label}</label>
        {#if draft[row.field]}
          <img src={'/v1/console/business/image/' + row.field + '?r=' + draft.revision_id} alt={row.alt} />
        {/if}
        <input
          id={'field-' + row.field}
          type="file"
          accept="image/png,image/jpeg"
          aria-describedby={'answer-' + row.field}
          onchange={(event) => {
            edited(row.field);
            files[row.field] = event.currentTarget.files?.[0];
          }}
        />
        <p class="note">
          {t.limitBytes}{draft.limits[row.field].bytes / 1024}{t.limitSide}{draft.limits[row.field].side}{t.limitEnd}
        </p>
        <p class="note">{t.likeness}</p>
        {@render answer(row.field)}
        <div class="actions">
          <button class="primary" type="button" disabled={busy} onclick={() => saveFile(row.field)}>{t.save}</button>
          {#if draft[row.field]}
            <button class="text" type="button" disabled={busy} onclick={() => sendImage(row.field, null)}>{t.remove}</button>
          {/if}
        </div>
      </section>
    {/each}
  </div>
{:else}
  <p class="note" role="status">{unavailable ? t.unavailable : t.reading}</p>
{/if}

<style>
  .form {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--space-5);
    max-width: var(--space-reading-max);
  }
  .card {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    justify-items: start;
    gap: var(--space-3);
    padding: var(--space-5);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--bg-card);
  }
  h2,
  h3,
  p {
    margin: 0;
  }
  fieldset {
    display: grid;
    justify-items: start;
    gap: var(--space-3);
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend {
    margin-bottom: var(--space-3);
    padding: 0;
  }
  h2,
  legend,
  label {
    font-family: var(--type-label-font-family);
    font-size: var(--type-label-font-size);
    font-weight: var(--type-label-font-weight);
    letter-spacing: var(--type-label-letter-spacing);
    color: var(--fg-1);
  }
  .group {
    margin-top: var(--space-4);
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
  input[type='text'],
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
  textarea {
    resize: vertical;
  }
  input[type='file'] {
    max-width: 100%;
    font: inherit;
    color: var(--fg-2);
  }
  .roles {
    display: grid;
    gap: var(--space-2);
    width: 100%;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .roles li {
    display: grid;
    grid-template-columns: auto 1fr auto;
    align-items: center;
    gap: var(--space-3);
  }
  input[type='color'] {
    width: var(--space-7);
    height: var(--space-touch-min);
    padding: var(--space-1);
    border: 1px solid var(--border-control);
    border-radius: var(--radius-sm);
    background: var(--bg);
  }
  .choice label {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--space-touch-min);
  }
  input[type='radio'] {
    margin: 0;
    accent-color: var(--btn-primary-bg);
  }
  .own {
    display: inline-flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--space-touch-min);
    font-weight: 400;
    color: var(--fg-2);
  }
  img {
    max-width: 100%;
    max-height: 12rem;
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
