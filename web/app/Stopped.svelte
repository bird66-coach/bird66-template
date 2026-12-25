<script lang="ts">
  import { onMount } from 'svelte';
  import { Refused, signOut } from './api';
  import copy from './copy.json';
  import { wordsFor } from './words';

  // The quiet screen where the front door stops: by the member's choice, or because it is
  // closed or cannot be read. A closed front door cannot be started again from here.
  let { text, onAgain, onSignedOut }: { text: string; onAgain?: () => void; onSignedOut: () => void } = $props();

  // Every word this component shows of its own is a row of copy.json.
  const t = { again: copy['front_door.again'], signOut: copy['home.sign_out'] };

  let said: HTMLParagraphElement;
  let busy = $state(false);
  let problem = $state('');

  // The page has changed under whoever is here: the sentence is read out.
  onMount(() => said.focus());

  async function leave() {
    busy = true;
    problem = '';
    try {
      await signOut();
      onSignedOut();
    } catch (err) {
      if (err instanceof Refused && err.code === 'signed_out') onSignedOut();
      else problem = wordsFor(err);
    } finally {
      busy = false;
    }
  }
</script>

<main>
  <p bind:this={said} class="said" tabindex="-1">{text}</p>
  {#if onAgain}
    <button class="primary" disabled={busy} onclick={onAgain}>{t.again}</button>
  {/if}
  <button class="text" disabled={busy} onclick={leave}>{t.signOut}</button>
  <p role="status">{problem}</p>
</main>

<style>
  main {
    max-width: 28rem;
    margin: 0 auto;
    padding: var(--space-8) var(--space-4);
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-4);
  }
  p {
    margin: 0;
  }
  .said {
    outline: none;
  }
  .primary {
    width: 100%;
    min-height: var(--space-touch-min);
    padding: var(--space-3) var(--space-6);
    border: 0;
    border-radius: var(--radius-full);
    background: var(--btn-primary-bg);
    color: var(--btn-primary-fg);
    font-family: var(--type-ui-font-family);
    font-size: var(--type-ui-font-size);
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
    text-decoration: underline;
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
