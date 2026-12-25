<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { declineSheet, nextSheet, passSheet, Refused, type FrontDoor, type SheetStep } from './api';
  import copy from './copy.json';
  import Home from './Home.svelte';
  import Notice from './Notice.svelte';
  import Paragraphs from './Paragraphs.svelte';
  import Sheet from './Sheet.svelte';
  import Stopped from './Stopped.svelte';
  import { wordsFor } from './words';

  // The front door: the sheets a member has left, one at a time, each as the instance sends
  // it. What comes next is always the instance's answer and never worked out here.
  let { onSignedOut }: { onSignedOut: () => void } = $props();

  // Every word this component shows of its own is a row of copy.json.
  const t = {
    loading: copy['app.loading'],
    step: copy['front_door.step'],
    purpose: copy['front_door.purpose_heading'],
    version: copy['front_door.version'],
    attest: copy['front_door.attest'],
    attestFirst: copy['front_door.attest_first'],
    moved: copy['front_door.moved'],
    closed: copy['front_door.closed'],
    tooMany: copy['front_door.too_many'],
    stopped: copy['front_door.stopped'],
  };
  const words: Record<SheetStep, { heading: string; primary: string; quiet: string }> = {
    disclosure: { heading: '', primary: copy['front_door.continue'], quiet: copy['front_door.not_now'] },
    terms: {
      heading: copy['front_door.terms_heading'],
      primary: copy['front_door.accept'],
      quiet: copy['front_door.decline'],
    },
    adults_only: { heading: '', primary: copy['front_door.adult'], quiet: copy['front_door.not_now'] },
    suitability: {
      heading: copy['front_door.suitability_heading'],
      primary: copy['front_door.continue'],
      quiet: copy['front_door.not_now'],
    },
  };

  let now = $state<FrontDoor | null>(null);
  let stop = $state<{ text: string; again: boolean } | null>(null);
  let busy = $state(false);
  let note = $state('');
  let problem = $state('');
  let attested = $state(false);
  let sheet = $state<Sheet>();
  let box = $state<HTMLInputElement>();

  const shown = $derived(now?.status === 'sheet' ? now : null);

  onMount(read);

  // show puts an answer on the screen, from its top, with nothing left of the sheet before.
  async function show(next: FrontDoor, said = '') {
    // An answer cut short on its way is no answer, and never a front door passed.
    if (next.status !== 'sheet' && next.status !== 'passed') throw new Error();
    // Nor is a sheet this page has no words for: an instance newer than the page asks for a reload.
    if (next.status === 'sheet' && !Object.hasOwn(words, next.step)) throw new Error();
    now = next;
    stop = null;
    note = said;
    problem = '';
    attested = false;
    busy = false;
    await tick();
    sheet?.toHeading();
  }

  // read asks which sheet comes next. With none on the screen, a failure is the screen.
  async function read(said = '') {
    busy = true;
    try {
      await show(await nextSheet(), said);
    } catch (err) {
      refused(err);
    }
  }

  function refused(err: unknown) {
    busy = false;
    const code = err instanceof Refused ? err.code : '';
    if (code === 'signed_out') onSignedOut();
    else if (code === 'front_door_closed') stop = { text: t.closed, again: false };
    else if (code === 'front_door_moved') void read(t.moved);
    else if (shown && !stop) {
      problem = code === 'too_many_requests' ? t.tooMany : wordsFor(err);
      void tick().then(() => sheet?.toPressed());
    }
    else stop = { text: wordsFor(err), again: true }; // a read that failed can be asked again
  }

  async function pass() {
    if (!shown) return;
    if (shown.step === 'suitability' && !attested) {
      problem = '';
      await tick(); // said again at each press
      problem = t.attestFirst;
      box?.focus();
      return;
    }
    busy = true;
    problem = '';
    try {
      await show(await passSheet(shown.step, shown.version, attested));
    } catch (err) {
      refused(err);
    }
  }

  async function decline() {
    if (!shown) return;
    busy = true;
    problem = '';
    try {
      await declineSheet(shown.step);
      stop = { text: t.stopped, again: true };
      busy = false;
    } catch (err) {
      refused(err);
    }
  }

  const numbered = (n: number, total: number) => t.step.replace('{n}', String(n)).replace('{total}', String(total));
  const versionLine = (version: string) => t.version.replace('{version}', version.slice(0, 12));
</script>

{#if stop}
  {#key stop}
    <Stopped text={stop.text} onAgain={stop.again ? () => busy || read() : undefined} {onSignedOut} />
  {/key}
{:else if shown}
  <Sheet
    bind:this={sheet}
    before={numbered(shown.number, shown.total)}
    heading={shown.heading || words[shown.step].heading}
    primary={words[shown.step].primary}
    quiet={words[shown.step].quiet}
    {note}
    {busy}
    {problem}
    onPrimary={pass}
    onQuiet={decline}
  >
    {#snippet text()}
      {#if shown.purpose}
        <h2>{t.purpose}</h2>
        <Paragraphs text={shown.purpose} />
        <h2>{words[shown.step].heading}</h2>
      {/if}
      <Paragraphs text={shown.body} />
      {#if shown.step === 'disclosure'}
        <!-- The place of the spoken disclosure. It shows nothing while there is none (Story 5.10 fills it). -->
        <div class="audio" data-slot="audio" hidden={shown.audio === null}></div>
      {/if}
      {#if shown.step === 'terms'}
        <p class="version">{versionLine(shown.version)}</p>
      {/if}
    {/snippet}
    {#if shown.step === 'terms'}
      {#key shown}<Notice />{/key}
    {:else if shown.step === 'suitability'}
      <label>
        <input type="checkbox" bind:checked={attested} bind:this={box} />
        <span>{t.attest}</span>
      </label>
    {/if}
  </Sheet>
{:else if now}
  <Home {onSignedOut} />
{:else}
  <p class="notice" role="status">{t.loading}</p>
{/if}

<style>
  h2 {
    margin: 0;
    font-family: var(--type-label-font-family);
    font-size: var(--type-label-font-size);
    font-weight: var(--type-label-font-weight);
    letter-spacing: var(--type-label-letter-spacing);
    color: var(--fg-1);
  }
  .version {
    margin: 0;
    font-family: var(--type-ui-font-family);
    font-size: var(--type-ui-font-size);
    line-height: var(--type-ui-line-height);
    color: var(--fg-3);
  }
  label {
    display: flex;
    align-items: flex-start;
    gap: var(--space-3);
    min-height: var(--space-touch-min);
    cursor: pointer;
  }
  input {
    flex: none;
    width: var(--space-5);
    height: var(--space-5);
    margin: 0;
    accent-color: var(--btn-primary-bg);
  }
  .notice {
    margin: 0;
    padding: var(--space-6) var(--space-4);
  }
</style>
