<script lang="ts">
  import type { Snippet } from 'svelte';

  // One sheet over the page's dark ground: a heading, a text, a primary action and a quiet
  // one. The sheet scrolls inside itself.
  let {
    heading,
    before = '',
    note = '',
    primary,
    quiet,
    busy,
    problem,
    onPrimary,
    onQuiet,
    text,
    children,
  }: {
    heading: string;
    before?: string; // the small line above the heading
    note?: string; // what is said of the sheet itself, above it all
    primary: string;
    quiet: string;
    busy: boolean;
    problem: string;
    onPrimary: () => void;
    onQuiet: () => void;
    text: Snippet;
    children?: Snippet; // what stands between the text and the buttons
  } = $props();

  let sheet: HTMLElement;
  let title: HTMLHeadingElement;
  let pressed: HTMLButtonElement | undefined;

  // toHeading goes to the top of the sheet and has its heading read out.
  export function toHeading() {
    sheet.scrollTop = 0;
    title.focus({ preventScroll: true });
  }

  // toPressed gives the focus back to the button whose press came to nothing: it was off
  // while the press was on its way, and a button that is off holds no focus.
  export function toPressed() {
    pressed?.focus();
  }

  function press(event: MouseEvent & { currentTarget: HTMLButtonElement }, act: () => void) {
    pressed = event.currentTarget;
    act();
  }
</script>

<main class="ground-dark page">
  <div class="ground-light sheet" role="dialog" aria-modal="true" aria-labelledby="sheet-heading" bind:this={sheet}>
    <p class="note" role="status">{note}</p>
    {#if before}<p class="small">{before}</p>{/if}
    <h1 id="sheet-heading" bind:this={title} tabindex="-1">{heading}</h1>
    <!-- The text takes the focus, so that a keyboard can scroll a long one. -->
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div class="text" role="region" aria-labelledby="sheet-heading" tabindex="0">{@render text()}</div>
    {@render children?.()}
    <p class="problem" role="status">{problem}</p>
    <button class="primary" disabled={busy} onclick={(event) => press(event, onPrimary)}>{primary}</button>
    <button class="quiet" disabled={busy} onclick={(event) => press(event, onQuiet)}>{quiet}</button>
  </div>
</main>

<style>
  .page {
    position: fixed;
    inset: 0;
    display: flex;
    justify-content: center;
    align-items: flex-end;
    padding-top: var(--space-6);
  }
  .sheet {
    box-sizing: border-box;
    width: 100%;
    max-width: 34rem;
    max-height: 100%;
    overflow-y: auto;
    padding: 30px 28px 34px;
    border-radius: var(--radius-sheet) var(--radius-sheet) 0 0;
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    overflow-wrap: anywhere;
  }
  .sheet > :global(*) {
    flex-shrink: 0;
  }
  h1 {
    margin: 0;
    font-family: var(--type-sheet-heading-font-family);
    font-size: var(--type-sheet-heading-font-size);
    font-weight: var(--type-sheet-heading-font-weight);
    line-height: var(--type-sheet-heading-line-height);
    color: var(--fg-1);
    outline: none;
  }
  p {
    margin: 0;
  }
  .note:empty,
  .problem:empty {
    margin-bottom: calc(-1 * var(--space-4));
  }
  .small {
    font-family: var(--type-ui-font-family);
    font-size: var(--type-ui-font-size);
    line-height: var(--type-ui-line-height);
    color: var(--fg-3);
  }
  .text {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
  .primary {
    width: 100%;
    min-height: var(--space-touch-min);
    padding: var(--space-3) var(--space-6);
    border: 0;
    border-radius: var(--radius-full);
    background: var(--btn-primary-bg);
    color: var(--btn-primary-fg);
    font-family: var(--type-ui-font-family);
    font-size: var(--type-ui-font-size);
    font-weight: 500;
    cursor: pointer;
  }
  .primary:hover {
    background: var(--btn-primary-hover);
  }
  .quiet {
    align-self: center;
    min-height: var(--space-touch-min);
    padding: var(--space-2) var(--space-4);
    border: 0;
    background: none;
    color: var(--link);
    font: inherit;
    text-decoration: underline;
    cursor: pointer;
  }
  .quiet:hover {
    color: var(--link-hover);
  }
  button:disabled {
    cursor: default;
    opacity: 0.6;
  }
</style>
