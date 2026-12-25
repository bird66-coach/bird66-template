<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchState, type State } from './api';
  import Door from './Door.svelte';
  import Home from './Home.svelte';
  import Offer from './Offer.svelte';
  import copy from './copy.json';
  import { supported } from '../passkey/passkey';

  // Every word this component shows is a row of copy.json.
  const t = { loading: copy['app.loading'], unreachable: copy['app.unreachable'] };

  let current = $state<State | null>(null);
  let unreachable = $state(false);
  let left = $state(false); // whoever is here has just signed out
  let offering = $state(false); // a code has just signed them in, and a passkey is offered

  async function refresh() {
    try {
      current = await fetchState();
      unreachable = false;
    } catch {
      unreachable = true;
    }
  }

  // signedInByCode offers a passkey first. Only this page remembers it: a reload goes on.
  function signedInByCode() {
    offering = supported();
    if (!offering) void refresh();
  }

  // offered goes on to the signed-in view, once the instance has said who is here: the door
  // does not show in between.
  async function offered() {
    await refresh();
    offering = false;
  }

  function signedOut() {
    left = true;
    offering = false;
    void refresh();
  }

  onMount(refresh);
</script>

<div class="ground-light app">
  {#if unreachable}
    <p class="notice" role="status">{t.unreachable}</p>
  {:else if current === null}
    <p class="notice" role="status">{t.loading}</p>
  {:else if offering}
    <Offer onDone={offered} onSignedOut={signedOut} />
  {:else if current.signed_in}
    <Home onSignedOut={signedOut} />
  {:else}
    <Door open={current.open} onCode={signedInByCode} onPasskey={refresh} announce={left} />
  {/if}
</div>

<style>
  .app {
    min-height: 100vh;
    font-size: var(--type-body-font-size);
    line-height: var(--type-body-line-height);
  }
  .notice {
    margin: 0;
    padding: var(--space-6) var(--space-4);
  }
</style>
