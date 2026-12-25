<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { answer, Refused, type State, type Waiting } from './api';
  import copy from './copy.json';
  import Door from './Door.svelte';
  import { wordsFor } from './words';

  // A platform's request, and the member's answer to it. Nothing is answered without a press.
  let {
    current,
    waiting,
    came,
    onCode,
    onSignedIn,
  }: { current: State; waiting: Waiting; came: string; onCode: () => Promise<void>; onSignedIn: () => Promise<void> } = $props();

  // Every word this component shows is a row of copy.json.
  const t = {
    heading: copy['continue.heading'],
    receives: copy['continue.receives'],
    asksEmail: copy['continue.asks_email'],
    noEmail: copy['continue.no_email'],
    first: copy['continue.first'],
    again: copy['continue.again'],
    go: copy['continue.go'],
    goEmail: copy['continue.go_email'],
    goWithout: copy['continue.go_without'],
    cancel: copy['continue.cancel'],
    none: copy['continue.none'],
    closed: copy['continue.closed'],
  };

  let busy = $state(false);
  let problem = $state('');
  let gone = $state(false); // the request on the screen can no longer be answered
  let shut = $state(false); // its platform was closed while the screen was open
  let again = $state(false); // the instance asked for a newer sign-in at the press

  const held = $derived(waiting.waiting && !gone ? waiting : null);
  const door = $derived(held !== null && held.open && !shut && (!held.signed_in || held.again || again));
  const named = (text: string) => text.replace('{platform}', () => held?.platform ?? '');

  // The page has changed under whoever is here: the heading is read out, now and each time
  // the question becomes another one.
  let heading = $state<HTMLHeadingElement>();
  onMount(() => heading?.focus());
  async function toHeading() {
    await tick();
    heading?.focus();
  }

  async function press(yes: { shareEmail: boolean } | null) {
    if (!held) return;
    busy = true;
    problem = '';
    try {
      await answer(held.request, yes);
      return; // the page is being left
    } catch (err) {
      const code = err instanceof Refused ? err.code : '';
      gone = code === 'continue_gone';
      shut = shut || code === 'platform_closed';
      again = again || code === 'sign_in_again';
      if (code === 'signed_out') {
        await onSignedIn(); // asks again who is here, which is nobody
      } else if (!gone && !shut && code !== 'sign_in_again') {
        problem = wordsFor(err);
      }
    }
    busy = false;
    await toHeading();
  }

  // With no passkey to offer, the page stays, and the question takes the door's place.
  async function byCode() {
    await onCode();
    again = false;
    await toHeading();
  }

  async function signedIn() {
    await onSignedIn();
    again = false;
    await toHeading();
  }
</script>

<main>
  {#if !held}
    <h1 class="plain" bind:this={heading} tabindex="-1">{t.none}</h1>
  {:else}
    <h1 bind:this={heading} tabindex="-1">{named(t.heading)}</h1>
    {#if !held.open || shut}
      <p>{named(t.closed)}</p>
    {:else if door}
      <p>{named(held.signed_in ? t.again : t.first)}</p>
      <Door
        open={current.open}
        signUp={current.sign_up}
        provider={current.provider}
        {came}
        onCode={byCode}
        onPasskey={signedIn}
        announce={false}
        within
      />
    {:else}
      <p>{named(t.receives)}</p>
      {#if held.asks_email}
        <p>{held.has_email ? t.asksEmail : t.noEmail}</p>
      {/if}
      <p class="problem" role="status">{problem}</p>
      {#if held.asks_email && held.has_email}
        <button class="choice" disabled={busy} onclick={() => press({ shareEmail: true })}>{t.goEmail}</button>
        <button class="choice" disabled={busy} onclick={() => press({ shareEmail: false })}>{t.goWithout}</button>
      {:else}
        <button class="choice" disabled={busy} onclick={() => press({ shareEmail: false })}>{t.go}</button>
      {/if}
    {/if}
    {#if door || !held.open || shut}
      <p class="problem" role="status">{problem}</p>
    {/if}
    <button class="text" disabled={busy} onclick={() => press(null)}>{t.cancel}</button>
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
    overflow-wrap: anywhere;
  }
  h1.plain {
    font: inherit;
  }
  p {
    margin: 0;
    overflow-wrap: anywhere;
  }
  .problem {
    min-height: calc(1em * var(--type-body-line-height));
  }
  .choice {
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
  .choice:hover {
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
