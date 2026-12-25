<script lang="ts">
  import { onMount } from 'svelte';
  import { persona, Refused, savePersona, type Finding } from './api';
  import Refusal from './Refusal.svelte';
  import { asked, stored, unsaved, type PersonaField } from './unsaved.svelte';
  import copy from './copy.json';

  // The Persona and voice tab: the persona, the manner and the reason for them, saved
  // together as one draft revision. read reads the frame's own draft again, whose revision
  // the Business tab saves on.
  let { read, onSignedOut }: { read: () => Promise<boolean>; onSignedOut: () => void } = $props();

  // Every word this component shows is a row of copy.json, but for a finding's own text,
  // which the instance sends.
  const t = {
    reading: copy['console.business.reading'],
    unavailable: copy['console.business.unavailable'],
    intro: copy['console.persona.intro'],
    none: copy['console.persona.none'],
    saysAlready: copy['console.persona.says_already'],
    checks: copy['console.persona.checks'],
    stored: copy['console.persona.rationale.stored'],
    later: copy['console.persona.later'],
    save: copy['console.business.save'],
    saved: copy['console.business.saved'],
    unchanged: copy['console.persona.unchanged'],
    failed: copy['console.business.status.failed'],
    otherInvalid: copy['console.business.invalid.other'],
    tooLong: copy['console.business.invalid.too_long'],
  };
  const fields: { field: PersonaField; label: string; explain: string; rows: number }[] = [
    {
      field: 'persona',
      label: copy['console.persona.persona.label'],
      explain: copy['console.persona.persona.explain'],
      rows: 10,
    },
    {
      field: 'manner',
      label: copy['console.persona.manner.label'],
      explain: copy['console.persona.manner.explain'],
      rows: 10,
    },
    {
      field: 'rationale',
      label: copy['console.persona.rationale.label'],
      explain: copy['console.persona.rationale.explain'],
      rows: 5,
    },
  ];
  const labels = Object.fromEntries(fields.map((row) => [row.field, row.label]));
  const reasons: Record<string, string> = {
    not_utf8: copy['console.business.invalid.not_utf8'],
    too_long: t.tooLong,
    control_character: copy['console.business.invalid.control_character'],
    no_rationale: copy['console.persona.invalid.no_rationale'],
  };
  const words: Record<string, string> = {
    draft_moved: copy['console.business.status.draft_moved'],
    checks_unavailable: copy['console.business.status.checks_unavailable'],
    store_unavailable: copy['console.business.status.store_unavailable'],
  };

  const draft = $derived(stored.persona);
  let unavailable = $state(false);
  let busy = $state(false);

  // Under each field, what was refused in it; and under the form, what became of the save.
  type Answer = { message: string } | { findings: Finding[]; more: number };
  let answers = $state<Partial<Record<PersonaField, Answer>>>({});
  let outcome = $state('');

  // load reads the stored persona and reports whether it did. Of two reads on their way, the
  // one asked for last is the one that is kept.
  async function load(): Promise<boolean> {
    const mine = ++asked.persona;
    try {
      const read = await persona();
      if (mine === asked.persona) {
        stored.persona = read;
      }
      unavailable = false;
      return true;
    } catch (err) {
      if (err instanceof Refused && err.code === 'signed_out') {
        onSignedOut();
      }
      unavailable = true;
      return false;
    }
  }

  onMount(() => {
    stored.persona = null;
    void load();
  });

  // shown is what a field holds: what was typed, or else what is stored. The reason is never
  // filled in from the store, since each change needs its own.
  function shown(field: PersonaField): string {
    return unsaved.persona[field] ?? (field === 'rationale' ? '' : (stored.persona?.[field] ?? ''));
  }

  function type(field: PersonaField, value: string) {
    outcome = '';
    unsaved.persona[field] = value;
  }

  async function save() {
    if (!draft) {
      return;
    }
    const sent = { persona: shown('persona'), manner: shown('manner'), rationale: shown('rationale') };
    answers = {};
    outcome = '';
    // A text over its bound is told here: one far over it is more than a request may carry.
    for (const { field } of fields) {
      if ([...sent[field]].length > draft.limits[field]) {
        answers[field] = { message: t.tooLong };
      }
    }
    if (Object.keys(answers).length > 0) {
      return;
    }
    busy = true;
    try {
      const saved = await savePersona(draft.revision_id, sent);
      if (saved.kind === 'refused') {
        // Each finding stands under its own field, and the count of the rest under the last.
        const refused = fields.filter((row) => saved.findings.some((f) => f.field === row.field));
        refused.forEach(({ field }, i) => {
          answers[field] = {
            findings: saved.findings.filter((f) => f.field === field),
            more: i === refused.length - 1 ? saved.more : 0,
          };
        });
      } else if (saved.kind === 'invalid') {
        const at = fields.find((row) => row.field === saved.field);
        const message = reasons[saved.reason] ?? t.otherInvalid;
        if (at) {
          answers[at.field] = { message };
        } else {
          outcome = message;
        }
      } else {
        const [again] = await Promise.all([load(), read()]);
        // The operator can go on typing while a save is on its way: only what was sent is
        // let go, and only when the form still shows all of it is it called saved.
        const same = fields.every(({ field }) => shown(field) === sent[field]);
        for (const { field } of fields) {
          // A reason that was not stored, since nothing changed, is still the operator's.
          if (again && unsaved.persona[field] === sent[field] && !(saved.unchanged && field === 'rationale')) {
            delete unsaved.persona[field];
          }
        }
        if (same) {
          outcome = saved.unchanged ? t.unchanged : t.saved;
        }
      }
    } catch (err) {
      const code = err instanceof Refused ? err.code : '';
      if (code === 'signed_out') {
        onSignedOut();
        return;
      }
      if (code === 'draft_moved') {
        await Promise.all([load(), read()]);
      }
      outcome = words[code] ?? t.failed;
    } finally {
      busy = false;
    }
  }
</script>

{#if draft}
  <form class="card" onsubmit={(event) => (event.preventDefault(), save())}>
    <p>{t.intro}</p>
    {#if !draft.persona && !draft.manner}
      <p>{t.none}</p>
    {/if}
    <p class="note">{t.saysAlready}</p>
    <p class="note">{t.checks}</p>

    {#each fields as row (row.field)}
      {@const given = answers[row.field]}
      <div class="field">
        <label for={'field-' + row.field}>{row.label}</label>
        <p class="note" id={'explain-' + row.field}>{row.explain}</p>
        {#if row.field === 'rationale' && draft.rationale}
          <div class="stored">
            <p class="note">{t.stored}</p>
            <p class="value">{draft.rationale}</p>
          </div>
        {/if}
        <textarea
          id={'field-' + row.field}
          rows={row.rows}
          aria-describedby="explain-{row.field} answer-{row.field}"
          value={shown(row.field)}
          oninput={(event) => type(row.field, event.currentTarget.value)}
        ></textarea>
        <div class="answer" id={'answer-' + row.field} role="status" aria-live="polite">
          {#if given && 'findings' in given}
            <Refusal findings={given.findings} more={given.more} field={row.field} {labels} />
          {:else if given}
            <p>{given.message}</p>
          {/if}
        </div>
      </div>
    {/each}

    <div class="answer" role="status" aria-live="polite">
      {#if outcome}<p>{outcome}</p>{/if}
    </div>
    <button class="primary" type="submit" disabled={busy}>{t.save}</button>
    <p class="note">{t.later}</p>
  </form>
{:else}
  <p class="note" role="status">{unavailable ? t.unavailable : t.reading}</p>
{/if}

<style>
  .card {
    display: grid;
    justify-items: start;
    gap: var(--space-4);
    max-width: var(--space-reading-max);
    padding: var(--space-5);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--bg-card);
  }
  .field,
  .stored {
    display: grid;
    gap: var(--space-2);
    width: 100%;
  }
  .field {
    padding-top: var(--space-3);
  }
  p {
    margin: 0;
  }
  label {
    font-family: var(--type-label-font-family);
    font-size: var(--type-label-font-size);
    font-weight: var(--type-label-font-weight);
    letter-spacing: var(--type-label-letter-spacing);
    color: var(--fg-1);
  }
  .note {
    color: var(--fg-3);
  }
  .value {
    color: var(--fg-1);
    overflow-wrap: anywhere;
    white-space: pre-wrap;
  }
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
    resize: vertical;
  }
  .answer {
    width: 100%;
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
  button:disabled {
    cursor: default;
    opacity: 0.6;
  }
</style>
