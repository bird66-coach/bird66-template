<script lang="ts">
  import { onMount } from 'svelte';
  import { signOut } from './api';
  import copy from './copy.json';
  import { wordsFor } from './words';

  let { onSignedOut }: { onSignedOut: () => void } = $props();

  // Every word this component shows is a row of copy.json.
  const t = { heading: copy['home.heading'], empty: copy['home.empty'], signOut: copy['home.sign_out'] };

  let heading: HTMLHeadingElement;
  let busy = $state(false);
  let problem = $state('');

  // The page has changed under whoever just signed in: the heading is read out.
  onMount(() => heading.focus());

  async function leave() {
    busy = true;
    problem = '';
    try {
      await signOut();
      onSignedOut();
    } catch (err) {
      problem = wordsFor(err);
    } finally {
      busy = false;
    }
  }
</script>

<main>
  <h1 bind:this={heading} tabindex="-1">{t.heading}</h1>
  <p>{t.empty}</p>
  <button disabled={busy} onclick={leave}>{t.signOut}</button>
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
  h1 {
    margin: 0;
    font-family: var(--type-h4-font-family);
    font-size: var(--type-h4-font-size);
    font-weight: var(--type-h4-font-weight);
    line-height: var(--type-h4-line-height);
    color: var(--fg-1);
    outline: none;
  }
  p {
    margin: 0;
  }
  button {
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
  button:disabled {
    cursor: default;
    opacity: 0.6;
  }
</style>
