<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { addPasskey, Refused } from './api';
  import copy from './copy.json';
  import { wordsFor } from './words';

  // hasEmail is whether the sign-in was by an emailed code: a member who came by the
  // operator's provider has no address here, and the passkey is under none.
  let { onDone, onSignedOut, hasEmail }: { onDone: () => void; onSignedOut: () => void; hasEmail: boolean } = $props();

  // Every word this component shows is a row of copy.json.
  const t = {
    heading: copy['passkey.heading'],
    explain: copy['passkey.explain'],
    kept: copy['passkey.kept'],
    keptNoEmail: copy['passkey.kept_no_email'],
    ownDevice: copy['passkey.own_device'],
    add: copy['passkey.add'],
    notNow: copy['passkey.not_now'],
    failed: copy['sign_in.failed'],
    addedHeading: copy['passkey.added_heading'],
    added: copy['passkey.added'],
    next: copy['passkey.continue'],
  };

  let busy = $state(false);
  let added = $state(false);
  let problem = $state('');
  let over = $state(false); // no try from here can add one

  let heading = $state<HTMLHeadingElement>();
  let addButton = $state<HTMLButtonElement>();
  let laterButton = $state<HTMLButtonElement>();

  // The page has changed under whoever just signed in: the heading is read out.
  onMount(() => heading?.focus());

  async function add() {
    busy = true;
    problem = '';
    try {
      await addPasskey();
      added = true;
    } catch (err) {
      const code = err instanceof Refused ? err.code : '';
      if (code === 'signed_out') {
        onSignedOut();
        return;
      }
      // A reload would go on without the offer, so an instance that did not answer is not
      // answered with "Reload".
      problem = code === 'unavailable' || code === 'not_ready' ? t.failed : wordsFor(err);
      over = ['passkey_stale', 'passkey_full', 'too_many_requests'].includes(code);
    }
    busy = false;
    await tick();
    (added ? heading : over ? laterButton : addButton)?.focus();
  }
</script>

<main>
  {#if added}
    <h1 bind:this={heading} tabindex="-1">{t.addedHeading}</h1>
    <p>{t.added}</p>
    <button class="primary" onclick={onDone}>{t.next}</button>
  {:else}
    <h1 bind:this={heading} tabindex="-1">{t.heading}</h1>
    <p>{t.explain}</p>
    <p>{hasEmail ? t.kept : t.keptNoEmail}</p>
    <p>{t.ownDevice}</p>
    <p class="problem" role="status">{problem}</p>
    {#if !over}
      <button class="primary" disabled={busy} bind:this={addButton} onclick={add}>{t.add}</button>
    {/if}
    <button class="text" disabled={busy} bind:this={laterButton} onclick={onDone}>{t.notNow}</button>
  {/if}
</main>

<style>
  main {
    max-width: 28rem;
    margin: 0 auto;
    padding: var(--space-8) var(--space-4);
    display: flex;
    flex-direction: column;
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
  .problem {
    min-height: calc(1em * var(--type-body-line-height));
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
  .text:hover {
    color: var(--link-hover);
  }
  button:disabled {
    cursor: default;
    opacity: 0.6;
  }
</style>
