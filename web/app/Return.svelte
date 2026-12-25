<script lang="ts">
  import { onMount } from 'svelte';
  import { finishProvider, Refused } from './api';
  import type { Arrival } from './arrival';
  import copy from './copy.json';

  // The end of a sign-in through the operator's provider. arrival.ts has already taken the
  // code out of the address.
  let { arrival, onDone, onRefused }: { arrival: Arrival; onDone: () => void; onRefused: (err: unknown) => void } =
    $props();
  const returning = copy['provider.returning'];

  onMount(async () => {
    try {
      if (!arrival.code) throw new Refused('provider_refused');
      await finishProvider(arrival.code, arrival.state);
      onDone();
    } catch (err) {
      onRefused(err);
    }
  });
</script>

<p role="status">{returning}</p>

<style>
  p {
    margin: 0;
    padding: var(--space-6) var(--space-4);
  }
</style>
