<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { beginApp, finishApp, Refused } from './api';
  import { connection } from './connection.svelte';
  import copy from './copy.json';

  // Making the operator's own GitHub App: the instance prepares the form, the operator posts
  // it to GitHub, GitHub sends the browser back, and the instance fetches the App's key, which
  // is shown here once.
  let { repository, onSignedOut }: { repository: string; onSignedOut: () => void } = $props();

  // Every word this component shows is a row of copy.json, but for the App's own values.
  const t = {
    heading: copy['console.connect.heading'],
    explain: copy['console.connect.explain'],
    repository: copy['console.connect.repository'],
    noRepository: copy['console.connect.no_repository'],
    owner: copy['console.connect.owner'],
    person: copy['console.connect.owner.person'],
    organisation: copy['console.connect.owner.organisation'],
    begin: copy['console.connect.begin'],
    ready: copy['console.connect.ready'],
    make: copy['console.connect.make'],
    finishing: copy['console.connect.finishing'],
    made: copy['console.connect.made'],
    appID: copy['console.connect.app_id'],
    key: copy['console.connect.key'],
    copy: copy['console.connect.copy'],
    copied: copy['console.connect.copied'],
    copyFailed: copy['console.connect.copy_failed'],
    variables: copy['console.connect.variables'],
    install: copy['console.connect.install'],
    failed: copy['console.connect.status.failed'],
  };
  const words: Record<string, string> = {
    github_no_repository: t.noRepository,
    github_connected: copy['console.connect.status.github_connected'],
    state_refused: copy['console.connect.status.state_refused'],
    conversion_refused: copy['console.connect.status.conversion_refused'],
    github_unreachable: copy['console.connect.status.github_unreachable'],
  };

  let organisation = $state(false);
  let form = $state<{ address: string; manifest: string } | null>(null);
  let busy = $state(false);
  let copied = $state('');
  let field = $state<HTMLTextAreaElement>();
  let make = $state<HTMLButtonElement>();

  const codeOf = (err: unknown) => (err instanceof Refused ? err.code : '');

  async function begin(event: SubmitEvent) {
    event.preventDefault();
    busy = true;
    connection.problem = '';
    try {
      form = await beginApp(organisation);
      // The button that was pressed is gone: the next step's takes the focus.
      await tick();
      make?.focus();
    } catch (err) {
      if (codeOf(err) === 'signed_out') {
        onSignedOut();
        return;
      }
      connection.problem = words[codeOf(err)] ?? t.failed;
    } finally {
      busy = false;
    }
  }

  // GitHub answers a code once, so the two values are taken before they are sent. They are
  // put back only when the session had ended, which the instance says before it reads them.
  onMount(async () => {
    const back = connection.returned;
    if (!back) {
      return;
    }
    connection.returned = null;
    connection.problem = '';
    connection.finishing = true;
    try {
      connection.made = await finishApp(back.code, back.state);
    } catch (err) {
      if (codeOf(err) === 'signed_out') {
        connection.returned = back;
        onSignedOut();
        return;
      }
      connection.problem = words[codeOf(err)] ?? words.github_unreachable;
    } finally {
      connection.finishing = false;
    }
  });

  async function copyKey() {
    try {
      await navigator.clipboard.writeText(connection.made?.private_key ?? '');
      copied = t.copied;
    } catch {
      field?.select();
      copied = t.copyFailed;
    }
  }
</script>

<section class="card" aria-labelledby="connect-heading">
  <h2 id="connect-heading">{t.heading}</h2>
  {#if connection.made}
    <p role="status">{t.made}</p>
    <p>{t.appID}: <span class="value">{connection.made.app_id}</span></p>
    <label for="app-key">{t.key}</label>
    <textarea
      id="app-key"
      bind:this={field}
      readonly
      rows="8"
      autocomplete="off"
      spellcheck="false"
      value={connection.made.private_key}
    ></textarea>
    <button class="primary" type="button" onclick={copyKey}>{t.copy}</button>
    <p role="status">{copied}</p>
    <p>{t.variables}</p>
    <a href={connection.made.install_page} target="_blank" rel="noreferrer">{t.install}</a>
  {:else if connection.finishing}
    <p role="status">{t.finishing}</p>
  {:else if repository === ''}
    <p>{t.explain}</p>
    <p>{t.noRepository}</p>
  {:else}
    <p>{t.explain}</p>
    <p>{t.repository}<span class="value">{repository}</span></p>
    {#if form}
      <p id="app-ready">{t.ready}</p>
      <form method="post" action={form.address}>
        <input type="hidden" name="manifest" value={form.manifest} />
        <button class="primary" type="submit" bind:this={make} aria-describedby="app-ready">{t.make}</button>
      </form>
    {:else}
      <form onsubmit={begin}>
        <fieldset>
          <legend>{t.owner}</legend>
          <label class="choice">
            <input type="radio" name="owner" value={false} bind:group={organisation} />
            {t.person}
          </label>
          <label class="choice">
            <input type="radio" name="owner" value={true} bind:group={organisation} />
            {t.organisation}
          </label>
        </fieldset>
        <button class="primary" type="submit" disabled={busy}>{t.begin}</button>
      </form>
    {/if}
    <p role="status">{connection.problem}</p>
  {/if}
</section>

<style>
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
    overflow-wrap: anywhere;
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
  form {
    display: grid;
    justify-items: start;
    gap: var(--space-3);
  }
  fieldset {
    margin: 0;
    padding: 0;
    border: 0;
  }
  legend {
    padding: 0;
  }
  .choice {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--space-touch-min);
    font-weight: 400;
    color: var(--fg-2);
  }
  .value {
    color: var(--fg-1);
    overflow-wrap: anywhere;
  }
  textarea {
    box-sizing: border-box;
    width: 100%;
    padding: var(--space-3) var(--space-4);
    border: 1px solid var(--border-control);
    border-radius: var(--radius-sm);
    background: var(--bg);
    color: var(--fg-1);
    font-family: monospace;
    font-size: var(--type-caption-font-size);
    resize: vertical;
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
  button:disabled {
    cursor: default;
    opacity: 0.6;
  }
</style>
