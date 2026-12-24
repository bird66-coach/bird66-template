<script lang="ts">
  import { onMount } from 'svelte';
  import { overview, Refused, type Overview } from './api';
  import copy from './copy.json';

  // Every word this component shows is a row of copy.json. The pack's line is runs of
  // words round values the instance sends: each run is its own row, with its own spacing.
  const t = {
    listLabel: copy['console.tabs.overview.list_label'],
    detailLabel: copy['console.tabs.overview.detail_label'],
    pack: copy['console.overview.pack.label'],
    gpu: copy['console.overview.gpu.label'],
    sessions: copy['console.overview.sessions.label'],
    unavailable: copy['console.overview.unavailable'],
    reading: copy['console.overview.reading'],
    packVersion: copy['console.overview.pack.version'],
    packHash: copy['console.overview.pack.hash'],
    packDraft: copy['console.overview.pack.draft'],
    packRefused: copy['console.overview.pack.refused'],
    gpuConfigured: copy['console.overview.gpu.configured'],
    gpuNotConfigured: copy['console.overview.gpu.not_configured'],
    noSession: copy['console.overview.sessions.none'],
  };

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
  <section class="list card" aria-label={t.listLabel}>
    <ul>
      <li>{t.pack}</li>
      <li>{t.gpu}</li>
      <li>{t.sessions}</li>
    </ul>
  </section>
  <section class="detail card" aria-label={t.detailLabel} aria-live="polite">
    {#if unavailable}
      <p>{t.unavailable}</p>
    {:else if data}
      <dl>
        <dt>{t.pack}</dt>
        {#if data.pack.state === 'verified'}
          <dd>
            {t.packVersion}<span class="value">{data.pack.version}</span>{t.packHash}<span class="value hash">{data.pack.hash}</span>{data.pack.draft ? t.packDraft : ''}
          </dd>
        {:else}
          <dd>{t.packRefused}<span class="value">{data.pack.reason}</span></dd>
        {/if}
        <dt>{t.gpu}</dt>
        {#if data.gpu.configured}
          <dd>{t.gpuConfigured}</dd>
        {:else}
          <dd>{t.gpuNotConfigured}</dd>
        {/if}
        <dt>{t.sessions}</dt>
        <dd>{t.noSession}</dd>
      </dl>
    {:else}
      <p>{t.reading}</p>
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
