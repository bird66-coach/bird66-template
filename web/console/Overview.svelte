<script lang="ts">
  import { onMount } from 'svelte';
  import { overview, Refused, type Overview } from './api';
  import { sentence, short } from './words';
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
    publishing: copy['console.overview.publishing.label'],
    publishingUnknown: copy['console.overview.publishing.unknown'],
    ready: copy['console.overview.publishing.ready'],
    served: copy['console.overview.publishing.served'],
    noneServed: copy['console.overview.publishing.none_served'],
    unserved: copy['console.revisions.publish.unserved'],
    seeCommit: copy['console.revisions.publish.see_commit'],
    ceiling: copy['console.overview.ceiling.label'],
    ceilingUnit: copy['console.overview.ceiling.unit'],
    ceilingDraft: copy['console.overview.ceiling.draft'],
    ceilingExplain: copy['console.overview.ceiling.explain'],
    retention: copy['console.overview.retention.label'],
    retentionDays: copy['console.overview.retention.days'],
    retentionNotSet: copy['console.overview.retention.not_set'],
    provisional: copy['console.overview.retention.provisional'],
    signUp: copy['console.overview.sign_up.label'],
    signUpOpen: copy['console.overview.sign_up.open'],
    signUpClosed: copy['console.overview.sign_up.closed'],
    noSession: copy['console.overview.sessions.none'],
  };

  // What sign-up waits for, by the instance's word for it.
  const parts: Record<string, string> = {
    retention: copy['console.overview.sign_up.missing_retention'],
    profile: copy['console.overview.sign_up.missing_profile'],
    purpose: copy['console.overview.sign_up.missing_purpose'],
    terms: copy['console.overview.sign_up.missing_terms'],
    privacy: copy['console.overview.sign_up.missing_privacy'],
    suitability: copy['console.overview.sign_up.missing_suitability'],
  };
  const daysLine = (days: number) => t.retentionDays.replace('{n}', String(days));
  const waitsFor = (missing: string[]) => t.signUpClosed.replace('{missing}', missing.map((m) => parts[m] ?? m).join(', '));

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
      <li>{t.publishing}</li>
      <li>{t.ceiling}</li>
      <li>{t.retention}</li>
      {#if data?.sign_up}<li>{t.signUp}</li>{/if}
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
        <dt>{t.publishing}</dt>
        {#if data.publishing.known}
          <dd>
            {data.publishing.gate ? sentence(data.publishing.gate) : t.ready}
            {#if data.publishing.page}
              <a href={data.publishing.page} target="_blank" rel="noreferrer">{t.seeCommit}</a>
            {/if}
          </dd>
          <dd>
            {#if data.publishing.served}
              {t.served}<span class="value">{short(data.publishing.served)}</span>
            {:else}
              {t.noneServed}
            {/if}
          </dd>
          {#if data.publishing.unserved}
            <dd>{t.unserved}{sentence(data.publishing.unserved)}</dd>
          {/if}
        {:else}
          <dd>{t.publishingUnknown}</dd>
        {/if}
        <dt>{t.ceiling}</dt>
        {#if data.spend_ceiling.served !== null}
          <dd><span class="value">{data.spend_ceiling.served}</span>{t.ceilingUnit}</dd>
        {/if}
        {#if data.spend_ceiling.draft !== null && data.spend_ceiling.draft !== data.spend_ceiling.served}
          <dd>{t.ceilingDraft}<span class="value">{data.spend_ceiling.draft}</span>{t.ceilingUnit}</dd>
        {/if}
        <dd>{t.ceilingExplain}</dd>
        <dt>{t.retention}</dt>
        <dd>
          {data.consent_retention_days > 0
            ? daysLine(data.consent_retention_days)
            : t.retentionNotSet}
        </dd>
        <dd>{t.provisional}</dd>
        {#if data.sign_up}
          <dt>{t.signUp}</dt>
          <dd>{data.sign_up.open ? t.signUpOpen : waitsFor(data.sign_up.missing)}</dd>
        {/if}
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
  a {
    color: var(--link);
  }
  a:hover {
    color: var(--link-hover);
  }
  .value {
    color: var(--fg-1);
  }
  .hash {
    overflow-wrap: anywhere;
  }
</style>
