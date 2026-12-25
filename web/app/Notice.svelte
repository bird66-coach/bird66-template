<script lang="ts">
  import { privacyNotice, Refused } from './api';
  import copy from './copy.json';
  import Paragraphs from './Paragraphs.svelte';
  import { wordsFor } from './words';

  // The privacy notice, behind its button: on the sign-in screen, where an address is asked
  // for, and beside the terms.

  // Every word this component shows of its own is a row of copy.json.
  const t = { open: copy['privacy.open'], close: copy['privacy.close'], missing: copy['privacy.missing'] };

  let text = $state<string | null>(null);
  let problem = $state('');
  let busy = $state(false);

  async function toggle() {
    problem = '';
    if (text !== null) {
      text = null;
      return;
    }
    busy = true;
    try {
      text = await privacyNotice();
    } catch (err) {
      problem = err instanceof Refused && err.code === 'not_found' ? t.missing : wordsFor(err);
    }
    busy = false;
  }
</script>

<div class="notice">
  <button type="button" aria-expanded={text !== null} aria-disabled={busy} onclick={() => busy || toggle()}>{text === null ? t.open : t.close}</button>
  <p class="problem" role="status">{problem}</p>
  {#if text !== null}
    <section aria-label={t.open}><Paragraphs {text} /></section>
  {/if}
</div>

<style>
  .notice,
  section {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
  .problem {
    margin: 0;
  }
  .problem:empty {
    margin-bottom: calc(-1 * var(--space-4));
  }
  button {
    align-self: flex-start;
    min-height: var(--space-touch-min);
    padding: var(--space-2) 0;
    border: 0;
    background: none;
    color: var(--link);
    font: inherit;
    text-decoration: underline;
    cursor: pointer;
  }
  button:hover {
    color: var(--link-hover);
  }
</style>
