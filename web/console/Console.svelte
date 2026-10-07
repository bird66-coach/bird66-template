<script lang="ts">
  import { onMount } from 'svelte';
  import { fetchState, type State } from './api';
  import Door from './Door.svelte';
  import Frame from './Frame.svelte';

  let current = $state<State | null>(null);
  let unavailable = $state(false);

  async function refresh() {
    try {
      current = await fetchState();
      unavailable = false;
    } catch {
      unavailable = true;
    }
  }

  onMount(refresh);
</script>

<div class="ground-alt console">
  {#if unavailable}
    <p class="notice" role="status">The console cannot reach its instance right now. Reload the page to try again.</p>
  {:else if current === null}
    <p class="notice" role="status">Loading the console.</p>
  {:else if current.signed_in}
    <Frame onSignedOut={refresh} />
  {:else}
    <Door enrolled={current.enrolled} ticket={current.ticket} onSignedIn={refresh} />
  {/if}
</div>

<style>
  .console {
    min-height: 100vh;
    font-family: var(--type-ui-font-family);
    font-size: var(--type-ui-font-size);
    line-height: var(--type-ui-line-height);
    color: var(--fg-2);
  }
  .notice {
    margin: 0;
    padding: var(--space-6);
    color: var(--fg-3);
  }
</style>
