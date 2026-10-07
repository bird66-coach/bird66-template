<script lang="ts">
  import { onMount } from 'svelte';
  import { overview, Refused, type Overview } from './api';

  let { onSignedOut }: { onSignedOut: () => void } = $props();

  let data = $state<Overview | null>(null);
  let unavailable = $state(false);

  onMount(async () => {
    try {
      data = await overview();
    } catch (err) {
      if (err instanceof Refused && err.code === 'signed_out') {
        // The session ended while the frame was open: back to the door.
        onSignedOut();
        return;
      }
      unavailable = true;
    }
  });
</script>

<div class="list-detail">
  <section class="list card" aria-label="Overview list">
    <ul>
      <li>Pack</li>
      <li>GPU</li>
      <li>Sessions</li>
    </ul>
  </section>
  <section class="detail card" aria-label="Overview detail" aria-live="polite">
    {#if unavailable}
      <p>The overview cannot be read right now.</p>
    {:else if data}
      <dl>
        <dt>Pack</dt>
        {#if data.pack.state === 'verified'}
          <dd>
            version <span class="value">{data.pack.version}</span>, hash
            <span class="value hash">{data.pack.hash}</span>{data.pack.draft ? ' — draft' : ''}
          </dd>
        {:else}
          <dd>the pack failed verification — <span class="value">{data.pack.reason}</span></dd>
        {/if}
        <dt>GPU</dt>
        {#if data.gpu.configured}
          <dd>a GPU is configured; its state is shown here once the voice service reports it</dd>
        {:else}
          <dd>voice and recognition are unavailable until a GPU is configured</dd>
        {/if}
        <dt>Sessions</dt>
        <dd>no session can start</dd>
      </dl>
    {:else}
      <p>Reading the overview.</p>
    {/if}
  </section>
</div>

<style>
  .list-detail {
    display: grid;
    grid-template-columns: minmax(12rem, 1fr) 2fr;
    gap: var(--space-5);
  }
  @media (max-width: 767.98px) {
    .list-detail {
      grid-template-columns: 1fr;
    }
  }
  .card {
    padding: var(--space-5);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--bg-card);
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
    display: grid;
    gap: var(--space-3);
    color: var(--fg-2);
  }
  dl {
    margin: 0;
    display: grid;
    gap: var(--space-2) var(--space-4);
  }
  dt {
    font-family: var(--type-label-font-family);
    font-size: var(--type-label-font-size);
    font-weight: var(--type-label-font-weight);
    letter-spacing: var(--type-label-letter-spacing);
    color: var(--fg-1);
  }
  dd {
    margin: 0 0 var(--space-3);
    color: var(--fg-2);
  }
  p {
    margin: 0;
    color: var(--fg-3);
  }
  .value {
    color: var(--fg-1);
  }
  .hash {
    overflow-wrap: anywhere;
  }
</style>
