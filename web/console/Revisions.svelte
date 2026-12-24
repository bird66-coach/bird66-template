<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { exportPath, publish, Refused, revisions, standing, type Finding, type Revision, type Standing } from './api';
  import Connect from './Connect.svelte';
  import Refusal from './Refusal.svelte';
  import { sentence, short } from './words';
  import copy from './copy.json';

  // The Revisions tab: where publishing stands and the publish itself, then the history.
  let { onSignedOut }: { onSignedOut: () => void } = $props();

  // Every word this component shows is a row of copy.json, but for a check's name and result,
  // a finding's own text and GitHub's description of a failure, which the instance sends.
  const t = {
    publishHeading: copy['console.revisions.publish.heading'],
    publish: copy['console.revisions.publish.button'],
    draft: copy['console.revisions.publish.draft'],
    draftChecks: copy['console.revisions.publish.checks'],
    seeCommit: copy['console.revisions.publish.see_commit'],
    checking: copy['console.revisions.publish.checking'],
    served: copy['console.revisions.publish.served'],
    noneServed: copy['console.revisions.publish.none_served'],
    unserved: copy['console.revisions.publish.unserved'],
    sent: copy['console.revisions.publish.sent'],
    unconfirmed: copy['console.revisions.publish.unconfirmed'],
    failed: copy['console.revisions.publish.failed'],
    overdue: copy['console.revisions.overdue'],
    heading: copy['console.revisions.heading'],
    reading: copy['console.revisions.reading'],
    unavailable: copy['console.revisions.unavailable'],
    none: copy['console.revisions.none'],
    export: copy['console.revisions.export'],
    olderBefore: copy['console.revisions.older.before'],
    olderAfter: copy['console.revisions.older.after'],
    hash: copy['console.revisions.hash'],
    commit: copy['console.revisions.commit'],
    details: copy['console.revisions.details'],
    detailsRevision: copy['console.revisions.details.revision'],
    detailsHash: copy['console.revisions.details.hash'],
    detailsChecks: copy['console.revisions.details.checks'],
    detailsCommit: copy['console.revisions.details.commit'],
    noChecks: copy['console.revisions.details.no_checks'],
    servedLabel: copy['console.revisions.status.served'],
  };

  // Each field's label: a publish refusal quotes passages of the whole snapshot, so every
  // finding is shown under the field it stands in.
  const fieldLabels: Record<string, string> = {
    name: copy['console.business.name.label'],
    tagline: copy['console.business.tagline.label'],
    domain: copy['console.business.domain.label'],
    intended_purpose: copy['console.business.purpose.label'],
    colours: copy['console.business.colours.heading'],
    profile: copy['console.business.profile.heading'],
    document: copy['console.knowledge.document'],
    persona: copy['console.persona.persona.label'],
    manner: copy['console.persona.manner.label'],
    rationale: copy['console.persona.rationale.label'],
  };
  const authors: Record<string, string> = {
    operator: copy['console.revisions.author.operator'],
    setup_agent: copy['console.revisions.author.setup_agent'],
  };
  const labels: Record<string, string> = {
    draft: copy['console.revisions.status.draft'],
    checking: copy['console.revisions.status.checking'],
    passed: copy['console.revisions.status.passed'],
    failed: copy['console.revisions.status.failed'],
    skipped: copy['console.revisions.status.skipped'],
  };

  // askEvery is how often the tab asks again while a revision is being checked.
  const askEvery = 15_000;

  let now = $state<Standing | null>(null);
  let history = $state<{ revisions: Revision[]; older: number } | null>(null);
  let unavailable = $state(false);
  let busy = $state(false);
  type Answer = { message: string; page?: string } | { findings: Finding[]; more: number };
  let answer = $state<Answer | null>(null);
  let said = $state<HTMLElement>();

  // The tab asks again while a revision is being checked, and once more after: the row is
  // settled a moment before the gate is read again, and that answer may fall between.
  let settling = $state(false);
  const checking = $derived(now?.checking != null);
  const asking = $derived(checking || settling);

  // load reads both answers. Of two that overlap, the one asked for last is shown.
  let asked = 0;
  async function load() {
    const mine = ++asked;
    try {
      const [state, list] = await Promise.all([standing(), revisions()]);
      if (mine === asked) {
        if (checking && !state.checking) {
          // The publish this answer was about is settled, and its row says how.
          answer = null;
        }
        settling = checking && !state.checking;
        now = state;
        history = list;
        unavailable = false;
      }
    } catch (err) {
      if (err instanceof Refused && err.code === 'signed_out') {
        onSignedOut();
        return;
      }
      if (mine === asked) {
        unavailable = true;
      }
    }
  }

  onMount(() => void load());

  $effect(() => {
    if (!asking) {
      return;
    }
    const timer = setInterval(() => {
      if (!document.hidden) {
        void load();
      }
    }, askEvery);
    return () => clearInterval(timer);
  });

  async function send() {
    if (!now?.draft) {
      return;
    }
    busy = true;
    answer = null;
    let given: Answer;
    try {
      const done = await publish(now.draft.revision_id);
      given = { message: done.confirmed ? t.sent : t.unconfirmed };
    } catch (err) {
      if (err instanceof Refused && err.code === 'signed_out') {
        onSignedOut();
        return;
      }
      const body = (err instanceof Refused ? err.body : null) as
        | { findings?: Finding[]; more?: number; page?: string }
        | null;
      if (err instanceof Refused && err.code === 'refused') {
        given = { findings: body?.findings ?? [], more: body?.more ?? 0 };
      } else if (err instanceof Refused && !['not_published', 'unavailable', 'bad_request'].includes(err.code)) {
        given = { message: sentence(err.code), page: body?.page };
      } else {
        given = { message: t.failed };
      }
    } finally {
      busy = false;
    }
    await load();
    answer = given;
    // The button may be off now, and would drop the focus: the answer takes it.
    await tick();
    said?.focus();
  }

  const when = new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' });
  const checksOf = (r: Revision) => r.checks.map((c) => c.check + ' ' + c.result).join(', ');
</script>

{#snippet time(at: string)}<time datetime={at}>{when.format(new Date(at))}</time>{/snippet}

{#snippet page(address: string, words: string)}<a href={address} target="_blank" rel="noreferrer">{words}</a>{/snippet}

{#snippet why(r: Revision)}
  {#if r.reason}
    <p class="note">
      {sentence(r.reason)}
      {#if r.detail}<span class="value">{r.detail}</span>{/if}
    </p>
  {/if}
  {#if r.overdue}
    <p class="note">{t.overdue}</p>
  {/if}
{/snippet}

{#if unavailable}
  <p class="notice" role="status">{t.unavailable}</p>
{:else if !now || !history}
  <p class="notice" role="status">{t.reading}</p>
{/if}

{#if now && history}
  <div class="stack">
    {#if !now.connected}
      <Connect repository={now.repository} {onSignedOut} />
    {/if}

    <section class="card" aria-labelledby="publish-heading">
      <h2 id="publish-heading">{t.publishHeading}</h2>
      {#if now.draft}
        <p>{t.draft}{@render time(now.draft.created_at)}</p>
        {#if now.draft.checks.length > 0}
          <p class="note">{t.draftChecks}{checksOf(now.draft)}</p>
        {/if}
        {@render why(now.draft)}
      {/if}
      <p id="gate" role="status">
        {#if now.gate}
          {sentence(now.gate)}
          {#if now.gate_page && now.gate_page !== now.checking?.commit_page}{@render page(now.gate_page, t.seeCommit)}{/if}
        {/if}
      </p>
      <button
        class="primary"
        type="button"
        disabled={busy || now.gate !== '' || !now.draft}
        aria-describedby="gate"
        onclick={send}>{t.publish}</button
      >
      <div class="answer" aria-live="polite" tabindex="-1" bind:this={said}>
        {#if answer && 'message' in answer}
          <p>
            {answer.message}
            {#if answer.page}{@render page(answer.page, t.seeCommit)}{/if}
          </p>
        {:else if answer}
          <Refusal findings={answer.findings} more={answer.more} field="" labels={fieldLabels} />
        {/if}
      </div>
      {#if now.checking}
        <p>
          {t.checking}<span class="value">{short(now.checking.revision_id)}</span>
          {#if now.checking.commit_page}{@render page(now.checking.commit_page, t.seeCommit)}{/if}
        </p>
        {@render why(now.checking)}
      {/if}
      <p class="note">
        {#if now.served}
          {t.served}<span class="value">{short(now.served)}</span>
        {:else}
          {t.noneServed}
        {/if}
      </p>
      {#if now.unserved}
        <p class="note">{t.unserved}{sentence(now.unserved)}</p>
      {/if}
    </section>

    <section class="card" aria-labelledby="history-heading">
      <h2 id="history-heading">{t.heading}</h2>
      {#if history.revisions.length === 0}
        <p class="note">{t.none}</p>
      {:else}
        <a class="line" href={exportPath} download>{t.export}</a>
        <ol>
          {#each history.revisions as r (r.revision_id)}
            <li>
              <p class="head">
                <span class="status">{labels[r.status] ?? r.status}</span>
                {#if r.served}<span class="status">{t.servedLabel}</span>{/if}
                {@render time(r.created_at)}
                <span>{authors[r.author] ?? r.author}</span>
              </p>
              {@render why(r)}
              <p class="note">
                {t.hash}<span class="value">{short(r.content_hash)}</span>
              </p>
              {#if r.checks.length > 0}
                <p class="note">{t.draftChecks}{checksOf(r)}</p>
              {/if}
              {#if r.commit}
                <p class="note">
                  {t.commit}{#if r.commit_page}{@render page(r.commit_page, short(r.commit))}{:else}<span class="value"
                      >{short(r.commit)}</span
                    >{/if}
                </p>
              {/if}
              <details>
                <summary>{t.details}</summary>
                <dl>
                  <dt>{t.detailsRevision}</dt>
                  <dd>{r.revision_id}</dd>
                  <dt>{t.detailsHash}</dt>
                  <dd>{r.content_hash}</dd>
                  {#if r.commit}
                    <dt>{t.detailsCommit}</dt>
                    <dd>{r.commit}</dd>
                  {/if}
                  {#if r.checks.length === 0}
                    <dt>{t.detailsChecks}</dt>
                    <dd>{t.noChecks}</dd>
                  {/if}
                </dl>
              </details>
            </li>
          {/each}
        </ol>
        {#if history.older > 0}
          <p class="note">{t.olderBefore}{history.older}{t.olderAfter}</p>
        {/if}
      {/if}
    </section>
  </div>
{/if}

<style>
  .stack {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--space-5);
    max-width: var(--space-reading-max);
  }
  .card {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    justify-items: start;
    gap: var(--space-3);
    padding: var(--space-5);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    background: var(--bg-card);
  }
  h2,
  p {
    margin: 0;
  }
  h2,
  dt {
    font-family: var(--type-label-font-family);
    font-size: var(--type-label-font-size);
    font-weight: var(--type-label-font-weight);
    letter-spacing: var(--type-label-letter-spacing);
    color: var(--fg-1);
  }
  .notice {
    margin: 0 0 var(--space-4);
    color: var(--fg-3);
  }
  .note {
    color: var(--fg-3);
    overflow-wrap: anywhere;
  }
  .value {
    color: var(--fg-1);
    overflow-wrap: anywhere;
  }
  .answer {
    width: 100%;
  }
  ol {
    display: grid;
    gap: var(--space-4);
    width: 100%;
    margin: 0;
    padding: 0;
    list-style: none;
  }
  li {
    display: grid;
    gap: var(--space-1);
    padding-top: var(--space-4);
    border-top: 1px solid var(--border);
  }
  .head {
    display: flex;
    flex-wrap: wrap;
    gap: 0 var(--space-3);
  }
  .status {
    font-family: var(--type-caption-font-family);
    font-size: var(--type-caption-font-size);
    color: var(--fg-1);
  }
  summary {
    display: flex;
    align-items: center;
    min-height: var(--space-touch-min);
    color: var(--link);
    cursor: pointer;
  }
  dl {
    display: grid;
    gap: var(--space-1);
    margin: 0;
  }
  dd {
    margin: 0 0 var(--space-2);
    overflow-wrap: anywhere;
  }
  a {
    color: var(--link);
  }
  a:hover {
    color: var(--link-hover);
  }
  .line {
    display: inline-flex;
    align-items: center;
    min-height: var(--space-touch-min);
  }
  .primary {
    min-height: var(--space-touch-min);
    padding: var(--space-3) var(--space-6);
    border: 0;
    border-radius: var(--radius-full);
    background: var(--btn-primary-bg);
    color: var(--btn-primary-fg);
    font: inherit;
    font-weight: 500;
    cursor: pointer;
  }
  .primary:hover {
    background: var(--btn-primary-hover);
  }
  button:disabled {
    cursor: default;
    opacity: 0.6;
  }
</style>
