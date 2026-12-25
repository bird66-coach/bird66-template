<script lang="ts">
  import { onMount } from 'svelte';
  import {
    business,
    hosts,
    markets,
    processors,
    Refused,
    signOut,
    type Business as Draft,
    type Hosts,
    type Markets,
    type Processors as Terms,
  } from './api';
  import { forget } from './connection.svelte';
  import { tabs } from './tabs';
  import Business from './Business.svelte';
  import MarketsAndSafety from './MarketsAndSafety.svelte';
  import Knowledge from './Knowledge.svelte';
  import Overview from './Overview.svelte';
  import PersonaAndVoice from './PersonaAndVoice.svelte';
  import Processors from './Processors.svelte';
  import Revisions from './Revisions.svelte';
  import SignInAndHosts from './SignInAndHosts.svelte';
  import copy from './copy.json';

  // Every word this component shows is a row of copy.json, its own or a tab's.
  const t = {
    eyebrow: copy['console.eyebrow'],
    signOut: copy['console.frame.sign_out'],
    navLabel: copy['console.frame.nav_label'],
    emptyList: copy['console.frame.empty_list'],
  };

  let { onSignedOut }: { onSignedOut: () => void } = $props();

  const ids = new Set(tabs.map((t) => t.id));
  const fromHash = () => {
    const id = location.hash.replace(/^#/, '');
    return ids.has(id) ? id : 'overview';
  };

  let active = $state(fromHash());
  const tab = $derived(tabs.find((t) => t.id === active) ?? tabs[0]);

  onMount(() => {
    const follow = () => {
      active = fromHash();
      if (location.hash !== '#' + active) {
        // An unknown hash shows the Overview; the address says so too.
        history.replaceState(null, '', '#' + active);
      }
    };
    follow();
    addEventListener('hashchange', follow);
    return () => removeEventListener('hashchange', follow);
  });

  // The head draft: its name stands in the bar on every tab, and its colours over the
  // theme's. The link names the revision, so that a save changes it and the page fetches it.
  let draft = $state<Draft | null>(null);
  let unavailable = $state(false);

  // The parties and their records, as the Vendors and processors tab last read them. They are
  // held here as the draft is, so that a save which answers after the tab was left and opened
  // again is seen in the new one.
  let terms = $state<Terms | null>(null);
  let termsUnavailable = $state(false);

  // reading runs one read of the head and reports whether it answered.
  async function reading(get: () => Promise<void>): Promise<boolean> {
    try {
      await get();
      return true;
    } catch (err) {
      if (err instanceof Refused && err.code === 'signed_out') {
        onSignedOut();
      }
      return false;
    }
  }

  // read reads the head again and reports whether it did.
  async function read(): Promise<boolean> {
    const done = await reading(async () => void (draft = await business()));
    unavailable = !done;
    return done;
  }

  async function readTerms(): Promise<boolean> {
    const done = await reading(async () => void (terms = await processors()));
    termsUnavailable = !done;
    return done;
  }

  // The Sign-in and hosts tab's read, held for the same reason.
  let doors = $state<Hosts | null>(null);
  let doorsUnavailable = $state(false);
  async function readDoors(): Promise<boolean> {
    const done = await reading(async () => void (doors = await hosts()));
    doorsUnavailable = !done;
    return done;
  }

  // The Markets and safety tab's read is held here for the same reason. The tab says why a
  // read failed, so its failure is the tab's to catch.
  let safety = $state<Markets | null>(null);
  const readSafety = async () => void (safety = await markets());

  onMount(() => void read());

  async function leave() {
    forget();
    try {
      await signOut();
    } finally {
      onSignedOut();
    }
  }
</script>

<svelte:head>
  {#if draft?.revision_id}
    <link rel="stylesheet" href={'/v1/console/theme.css?r=' + draft.revision_id} />
  {/if}
</svelte:head>

<header class="bar">
  <div class="identity">
    <p class="eyebrow">{t.eyebrow}</p>
    <span class="business">{draft?.name ?? ''}</span>
    <button class="text" onclick={leave}>{t.signOut}</button>
  </div>
  <nav aria-label={t.navLabel}>
    <ul>
      {#each tabs as row (row.id)}
        <li>
          <a href={'#' + row.id} class:active={row.id === active} aria-current={row.id === active ? 'page' : undefined}>
            {row.name}
          </a>
        </li>
      {/each}
    </ul>
  </nav>
</header>

<main class="page">
  <h1>{tab.name}</h1>
  {#if tab.id === 'overview'}
    <Overview onSignedOut={onSignedOut} />
  {:else if tab.id === 'business'}
    <Business {draft} {unavailable} {read} {onSignedOut} />
  {:else if tab.id === 'markets-and-safety'}
    <MarketsAndSafety data={safety} load={readSafety} head={read} {onSignedOut} />
  {:else if tab.id === 'knowledge-base'}
    <Knowledge {read} {onSignedOut} />
  {:else if tab.id === 'persona-and-voice'}
    <PersonaAndVoice {read} {onSignedOut} />
  {:else if tab.id === 'vendors-and-processors'}
    <Processors view={terms} unavailable={termsUnavailable} read={readTerms} moved={read} {onSignedOut} />
  {:else if tab.id === 'sign-in-and-hosts'}
    <SignInAndHosts view={doors} unavailable={doorsUnavailable} read={readDoors} moved={read} {onSignedOut} />
  {:else if tab.id === 'revisions'}
    <Revisions {onSignedOut} />
  {:else}
    <div class="list-detail">
      <section class="list card" aria-label={tab.listLabel}>
        <p>{t.emptyList}</p>
      </section>
      <section class="detail card" aria-label={tab.detailLabel}>
        <p>{tab.holds}</p>
      </section>
    </div>
  {/if}
</main>

<style>
  .bar {
    border-bottom: 1px solid var(--border);
    padding: var(--space-4) var(--space-6) 0;
  }
  .identity {
    display: flex;
    align-items: center;
    gap: var(--space-4);
  }
  .eyebrow {
    margin: 0;
    font-family: var(--type-eyebrow-font-family);
    font-size: var(--type-eyebrow-font-size);
    font-weight: var(--type-eyebrow-font-weight);
    letter-spacing: var(--type-eyebrow-letter-spacing);
    text-transform: uppercase;
    color: var(--fg-3);
  }
  .business {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
    color: var(--fg-1);
  }
  nav ul {
    display: flex;
    flex-wrap: wrap;
    gap: 0 var(--space-5);
    margin: 0;
    padding: 0;
    list-style: none;
  }
  nav a {
    display: inline-flex;
    align-items: center;
    min-height: var(--space-touch-min);
    border-bottom: 2px solid transparent;
    color: var(--fg-2);
    text-decoration: none;
  }
  nav a:hover {
    color: var(--fg-1);
  }
  nav a.active {
    border-bottom-color: var(--accent-500);
    color: var(--fg-1);
  }
  .page {
    max-width: 61.25rem;
    margin: 0 auto;
    padding: var(--space-6);
  }
  h1 {
    margin: 0 0 var(--space-5);
    font-family: var(--type-h4-font-family);
    font-size: var(--type-h4-font-size);
    font-weight: var(--type-h4-font-weight);
    line-height: var(--type-h4-line-height);
    letter-spacing: var(--type-h4-letter-spacing);
    color: var(--fg-1);
  }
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
  .card p {
    margin: 0;
    color: var(--fg-2);
  }
  .list p {
    color: var(--fg-3);
  }
  .text {
    min-height: var(--space-touch-min);
    padding: var(--space-2) 0;
    border: 0;
    background: none;
    color: var(--link);
    font: inherit;
    cursor: pointer;
  }
  .text:hover {
    color: var(--link-hover);
  }
</style>
