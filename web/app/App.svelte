<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchState, fetchWaiting, type State, type Waiting } from './api';
  import { arrival } from './arrival';
  import Continue from './Continue.svelte';
  import Door from './Door.svelte';
  import FrontDoor from './FrontDoor.svelte';
  import Offer from './Offer.svelte';
  import Return from './Return.svelte';
  import copy from './copy.json';
  import { supported } from '../passkey/passkey';
  import { wordsFor } from './words';

  // Every word this component shows is a row of copy.json.
  const t = { loading: copy['app.loading'], unreachable: copy['app.unreachable'] };

  // A platform sends its members to this address, and then the page is about that alone.
  const continuing = location.pathname === '/continue';

  let current = $state<State | null>(null);
  let waiting = $state<Waiting>({ waiting: false });
  let unreachable = $state(false);
  let returning = $state(arrival !== null); // back from the operator's provider
  let came = $state(''); // what became of that sign-in, when it was refused
  let left = $state(false); // whoever is here has just signed out
  let offering = $state<'' | 'email' | 'provider'>(''); // how they have just signed in, while a passkey is offered

  // refresh asks who is here, and for the platform's request this browser may have to answer.
  // It asks on every page: a member who came back from the operator's provider is at the
  // app's own address, and a reload there must still find the request.
  async function refresh() {
    try {
      const held: Waiting = await fetchWaiting();
      current = await fetchState();
      waiting = held;
      unreachable = false;
    } catch {
      unreachable = true;
    }
  }
  function signedIn() {
    came = '';
    return refresh();
  }

  // offer offers a passkey first, after a code and after the operator's provider. Only this
  // page remembers it: a reload goes on.
  async function offer(by: 'email' | 'provider') {
    returning = false;
    came = '';
    if (supported()) offering = by;
    else await signedIn();
  }

  // offered goes on, once the instance has said who is here: the door does not show in
  // between.
  async function offered() {
    await signedIn();
    offering = '';
  }

  // refused goes on to the door, with the platform's request if one still waits.
  async function refused(err: unknown) {
    await refresh();
    came = wordsFor(err, current?.provider);
    returning = false;
  }

  function signedOut() {
    left = true;
    came = '';
    offering = '';
    void refresh();
  }

  onMount(() => {
    if (!returning) void refresh();
    // A page the browser kept while another one was open is as it was left: ask again.
    const back = (event: PageTransitionEvent) => event.persisted && location.reload();
    addEventListener('pageshow', back);
    return () => removeEventListener('pageshow', back);
  });
</script>

<div class="ground-light app">
  {#if returning && arrival}
    <Return {arrival} onDone={() => offer('provider')} onRefused={refused} />
  {:else if offering}
    <Offer onDone={offered} onSignedOut={signedOut} hasEmail={offering === 'email'} />
  {:else if unreachable}
    <p class="notice" role="status">{t.unreachable}</p>
  {:else if current === null}
    <p class="notice" role="status">{t.loading}</p>
  {:else if continuing || waiting.waiting}
    <Continue {current} {waiting} {came} onCode={() => offer('email')} onSignedIn={signedIn} />
  {:else if current.signed_in}
    <FrontDoor onSignedOut={signedOut} />
  {:else}
    <Door
      open={current.open}
      signUp={current.sign_up}
      provider={current.provider}
      {came}
      onCode={() => offer('email')}
      onPasskey={signedIn}
      announce={left || came !== ''}
    />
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
