<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { addDocument, documentText, knowledge, Refused, removeDocument, type Saved } from './api';
  import Refusal from './Refusal.svelte';
  import { shelf, type Answer } from './unsaved.svelte';
  import copy from './copy.json';

  // The Knowledge base tab: a file is read to its text, checked, and kept as a draft
  // revision. read reads the head again for the frame, whose other tabs save on it.
  let { read, onSignedOut }: { read: () => Promise<boolean>; onSignedOut: () => void } = $props();

  // Every word this component shows is a row of copy.json, but for a document's name and a
  // finding's own text, which the instance sends.
  const t = {
    explain: [copy['console.knowledge.explain.what'], copy['console.knowledge.explain.kept'], copy['console.knowledge.explain.not']],
    size: copy['console.knowledge.size'],
    unknownModel: copy['console.knowledge.size.unknown_model'],
    over: copy['console.knowledge.size.over'],
    upload: copy['console.knowledge.upload.heading'],
    file: copy['console.knowledge.upload.file'],
    name: copy['console.knowledge.upload.name'],
    noneChosen: copy['console.knowledge.upload.none_chosen'],
    readingFile: copy['console.knowledge.upload.reading'],
    emptyPage: copy['console.knowledge.upload.empty_page'],
    emptyPages: copy['console.knowledge.upload.empty_pages'],
    document: copy['console.knowledge.document'],
    list: copy['console.knowledge.list.heading'],
    empty: copy['console.knowledge.list.empty'],
    words: copy['console.knowledge.list.words'],
    text: copy['console.knowledge.list.text'],
    remove: copy['console.knowledge.list.remove'],
    confirm: copy['console.knowledge.list.confirm'],
    keep: copy['console.knowledge.list.keep'],
    reading: copy['console.knowledge.reading'],
    unavailable: copy['console.knowledge.unavailable'],
    save: copy['console.business.save'],
    saved: copy['console.business.saved'],
    failed: copy['console.business.status.failed'],
    otherInvalid: copy['console.business.invalid.other'],
  };

  // What is said for each reason word a document comes back with, and for each other refusal
  // the instance names.
  const reasons: Record<string, string> = {
    not_utf8: copy['console.business.invalid.not_utf8'],
    too_long: copy['console.business.invalid.too_long'],
    not_one_line: copy['console.business.invalid.not_one_line'],
    control_character: copy['console.business.invalid.control_character'],
    no_name: copy['console.knowledge.invalid.no_name'],
    name_in_use: copy['console.knowledge.invalid.name_in_use'],
    file_too_large: copy['console.knowledge.invalid.file_too_large'],
    unsupported_format: copy['console.knowledge.invalid.unsupported_format'],
    old_word_format: copy['console.knowledge.invalid.old_word_format'],
    password_needed: copy['console.knowledge.invalid.password_needed'],
    unreadable_file: copy['console.knowledge.invalid.unreadable_file'],
    no_text: copy['console.knowledge.invalid.no_text'],
    unreadable_text: copy['console.knowledge.invalid.unreadable_text'],
    took_too_long: copy['console.knowledge.invalid.took_too_long'],
    too_much_text: copy['console.knowledge.invalid.too_much_text'],
    over_budget: copy['console.knowledge.invalid.over_budget'],
    too_many_documents: copy['console.knowledge.invalid.too_many_documents'],
    unknown_document: copy['console.knowledge.invalid.unknown_document'],
  };
  const statuses: Record<string, string> = {
    busy: copy['console.knowledge.upload.busy'],
    draft_moved: copy['console.business.status.draft_moved'],
    checks_unavailable: copy['console.business.status.checks_unavailable'],
    store_unavailable: copy['console.business.status.store_unavailable'],
  };

  const number = new Intl.NumberFormat('en');
  // fill puts numbers and names in a row's places.
  const fill = (row: string, places: Record<string, number | string>) =>
    row.replace(/\{(\w+)\}/g, (_, place: string) => {
      const value = places[place] ?? '';
      return typeof value === 'number' ? number.format(value) : value;
    });

  // asking is the document whose removal is being asked about.
  let asking = $state('');
  let list = $state<HTMLElement | null>(null);
  // forms counts the uploads that emptied the form: the file control is made again for each,
  // and only then, since that takes the focus from it.
  let forms = $state(0);

  async function readTab() {
    try {
      shelf.tab = await knowledge();
      shelf.unavailable = false;
    } catch (err) {
      if (err instanceof Refused && err.code === 'signed_out') {
        onSignedOut();
      }
      shelf.unavailable = true;
    }
  }

  onMount(() => void readTab());

  // A form made again, after another tab or a sign-in, shows the file that is still chosen.
  function showChosen(input: HTMLInputElement) {
    if (shelf.file) {
      const held = new DataTransfer();
      held.items.add(shelf.file);
      input.files = held.files;
    }
  }

  function choose(file: File | undefined) {
    shelf.uploaded = null;
    shelf.file = file ?? null;
    if (file) {
      shelf.name = file.name.replace(/\.[^.]*$/, '').normalize('NFC');
    }
  }

  // run saves one change on the draft the list was read from, and says what it came to.
  async function run(kind: 'upload' | 'remove', save: (parent: string) => Promise<Saved>, done: (saved: Saved) => string): Promise<Answer | null> {
    shelf.busy = kind;
    try {
      const saved = await save(shelf.tab?.revision_id ?? '');
      if (saved.kind === 'refused') {
        return { findings: saved.findings, more: saved.more };
      }
      if (saved.kind === 'invalid') {
        if (saved.reason === 'unknown_document') {
          await readTab();
        }
        const places = { size: saved.size ?? 0, room: saved.room ?? 0, budget: shelf.tab?.budget_words ?? 0 };
        return { message: fill(reasons[saved.reason] ?? t.otherInvalid, places) };
      }
      await Promise.all([readTab(), read()]);
      return { message: done(saved) };
    } catch (err) {
      const code = err instanceof Refused ? err.code : '';
      if (code === 'signed_out') {
        onSignedOut();
        return null;
      }
      if (code === 'draft_moved') {
        await Promise.all([readTab(), read()]);
      }
      // A body the instance could not take is a file over the limit, which is what cuts one.
      return { message: kind === 'upload' && code === 'bad_request' ? reasons.file_too_large : (statuses[code] ?? t.failed) };
    } finally {
      shelf.busy = '';
    }
  }

  async function upload() {
    const { file, name, tab } = shelf;
    if (shelf.busy || !tab) {
      return;
    }
    if (!file) {
      shelf.uploaded = { message: t.noneChosen };
      return;
    }
    if (file.size > tab.limits.file_bytes) {
      shelf.uploaded = { message: reasons.file_too_large };
      return;
    }
    shelf.uploaded = null;
    shelf.removed = null;
    const answer = await run('upload', (parent) => addDocument(parent, name, file), (saved) => {
      // What was chosen meanwhile is another document, and stays.
      if (shelf.file === file) {
        shelf.file = null;
        shelf.name = '';
        forms++;
      }
      const left = (saved.kind === 'saved' && saved.empty_pages) || 0;
      return t.saved + (left ? '. ' + (left === 1 ? t.emptyPage : fill(t.emptyPages, { n: left })) : '');
    });
    // Another file may have been chosen meanwhile: the answer then says whose it is.
    const others = shelf.file !== null && shelf.file !== file;
    shelf.uploaded = answer && 'message' in answer && others ? { message: name + ': ' + answer.message } : answer;
  }

  async function ask(id: string) {
    shelf.removed = null;
    asking = id;
    await tick();
    document.getElementById('confirm-' + id)?.focus();
  }

  async function keep(id: string) {
    asking = '';
    await tick();
    document.getElementById('remove-' + id)?.focus();
  }

  async function remove(id: string) {
    if (shelf.busy) {
      return;
    }
    if (!shelf.file) {
      shelf.uploaded = null; // the last upload's "saved" is not this change's
    }
    shelf.removed = await run('remove', (parent) => removeDocument(parent, id), () => t.saved);
    asking = '';
    await tick();
    list?.focus();
  }
</script>

{#snippet answer(id: string, given: Answer | null, waiting: string)}
  <div class="answer" {id} role="status" aria-live="polite">
    {#if waiting}
      <p>{waiting}</p>
    {:else if given && 'findings' in given}
      <Refusal findings={given.findings} more={given.more} field="document_add" labels={{ document: t.document }} />
    {:else if given}
      <p>{given.message}</p>
    {/if}
  </div>
{/snippet}

{#if shelf.tab}
  {@const tab = shelf.tab}
  <div class="page">
    {#if shelf.unavailable}
      <p class="size" role="status">{t.unavailable}</p>
    {/if}
    <div class="about">
      {#each t.explain as line}
        <p class="note">{line}</p>
      {/each}
      <p class="size">{fill(t.size, { used: tab.words, budget: tab.budget_words })}</p>
      {#if !tab.model_known}
        <p class="note">{t.unknownModel}</p>
      {/if}
      {#if tab.over_budget}
        <p class="size">{t.over}</p>
      {/if}
    </div>

    <form class="card" aria-labelledby="upload-heading" onsubmit={(event) => (event.preventDefault(), void upload())}>
      <h2 id="upload-heading">{t.upload}</h2>
      <label for="document-file">{t.file}</label>
      {#key forms}
        <input
          id="document-file"
          type="file"
          accept=".pdf,.docx,.md,.markdown,.txt,application/pdf,text/plain,text/markdown"
          aria-describedby="answer-upload"
          use:showChosen
          onchange={(event) => choose(event.currentTarget.files?.[0])}
        />
      {/key}
      <label for="document-name">{t.name}</label>
      <input id="document-name" type="text" autocomplete="off" aria-describedby="answer-upload" bind:value={shelf.name} />
      {@render answer('answer-upload', shelf.uploaded, shelf.busy === 'upload' ? t.readingFile : '')}
      <button class="primary" type="submit" aria-disabled={shelf.busy !== ''}>{t.save}</button>
    </form>

    <section class="card" aria-labelledby="documents-heading">
      <h2 id="documents-heading" tabindex="-1" bind:this={list}>{t.list}</h2>
      {@render answer('answer-remove', shelf.removed, '')}
      {#if tab.documents.length === 0}
        <p class="note">{t.empty}</p>
      {:else}
        <ul>
          {#each tab.documents as doc (doc.id)}
            <li>
              <div class="row">
                <span class="name" id={'name-' + doc.id}>{doc.name}</span>
                <span class="note">{fill(t.words, { n: doc.words })}</span>
                <a href={documentText(doc.id)} target="_blank" rel="noopener" aria-describedby={'name-' + doc.id}>{t.text}</a>
                {#if asking !== doc.id}
                  <button class="text" type="button" id={'remove-' + doc.id} aria-describedby={'name-' + doc.id} onclick={() => ask(doc.id)}>
                    {t.remove}
                  </button>
                {/if}
              </div>
              {#if asking === doc.id}
                <div class="ask" role="group" aria-labelledby={'ask-' + doc.id}>
                  <p id={'ask-' + doc.id}>{fill(t.confirm, { name: doc.name })}</p>
                  <button
                    class="primary"
                    type="button"
                    id={'confirm-' + doc.id}
                    aria-describedby={'ask-' + doc.id}
                    aria-disabled={shelf.busy !== ''}
                    onclick={() => remove(doc.id)}>{t.remove}</button
                  >
                  <button class="text" type="button" onclick={() => keep(doc.id)}>{t.keep}</button>
                </div>
              {/if}
            </li>
          {/each}
        </ul>
      {/if}
    </section>
  </div>
{:else}
  <p class="note" role="status">{shelf.unavailable ? t.unavailable : t.reading}</p>
{/if}

<style>
  .page {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--space-5);
    max-width: var(--space-reading-max);
  }
  .about {
    display: grid;
    gap: var(--space-2);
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
  p {
    margin: 0;
  }
  h2,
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
  .size,
  .name {
    color: var(--fg-1);
    overflow-wrap: anywhere;
  }
  input[type='text'] {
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
  input[type='file'] {
    max-width: 100%;
    font: inherit;
    color: var(--fg-2);
  }
  .answer {
    width: 100%;
  }
  .answer p {
    overflow-wrap: anywhere;
  }
  ul {
    display: grid;
    gap: var(--space-3);
    width: 100%;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  .row,
  .ask {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--space-2) var(--space-4);
  }
  .name,
  .ask p {
    flex-basis: 100%;
  }
  .ask p {
    color: var(--fg-2);
    overflow-wrap: anywhere;
  }
  a {
    display: inline-flex;
    align-items: center;
    min-height: var(--space-touch-min);
    color: var(--link);
  }
  a:hover {
    color: var(--link-hover);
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
  [aria-disabled='true'] {
    cursor: default;
    opacity: 0.6;
  }
</style>
