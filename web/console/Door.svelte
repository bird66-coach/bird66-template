<script lang="ts">
  import { createPasskey, Refused, sendCode, signInWithPasskey, verifyCode } from './api';
  import copy from './copy.json';

  let { enrolled, ticket, onSignedIn }: { enrolled: boolean; ticket: boolean; onSignedIn: () => void } = $props();

  // A live enrolment ticket (the code was checked, the passkey not yet made) resumes at the
  // passkey step: a reload does not cost another code.
  // svelte-ignore state_referenced_locally
  let view = $state<'sign-in' | 'enrol'>(ticket ? 'enrol' : 'sign-in');
  // svelte-ignore state_referenced_locally
  let step = $state<'send' | 'code' | 'passkey'>(ticket ? 'passkey' : 'send');
  let code = $state('');
  let message = $state('');
  let busy = $state(false);

  const showing = $derived(enrolled ? view : 'enrol');

  // Every word this component shows is a row of copy.json.
  const t = {
    eyebrow: copy['console.eyebrow'],
    signInHeading: copy['console.door.sign_in.heading'],
    signInWithPasskey: copy['console.door.sign_in.with_passkey'],
    setUp: copy['console.door.sign_in.set_up'],
    enrolHeading: copy['console.door.enrol.heading'],
    explain: copy['console.door.enrol.explain'],
    send: copy['console.door.enrol.send'],
    codeLabel: copy['console.door.enrol.code_label'],
    check: copy['console.door.enrol.check'],
    sendAgain: copy['console.door.enrol.send_again'],
    codeRight: copy['console.door.enrol.code_right'],
    create: copy['console.door.enrol.create'],
    back: copy['console.door.enrol.back'],
    failed: copy['console.door.status.failed'],
    codeSent: copy['console.door.status.code_sent'],
  };

  // What the status line says for each refusal the instance names.
  const words: Record<string, string> = {
    code_wrong: copy['console.door.status.code_wrong'],
    code_spent: copy['console.door.status.code_spent'],
    no_ticket: copy['console.door.status.no_ticket'],
    operator_email_changed: copy['console.door.status.operator_email_changed'],
    sign_in_refused: copy['console.door.status.sign_in_refused'],
    ceremony_failed: copy['console.door.status.ceremony_failed'],
  };

  function say(err: unknown) {
    message = err instanceof Refused ? (words[err.code] ?? t.failed) : t.failed;
    if (err instanceof Refused && err.code === 'no_ticket') {
      // The ticket is gone: the only way on is a new code.
      step = 'send';
    }
  }

  async function run(action: () => Promise<void>) {
    busy = true;
    message = '';
    try {
      await action();
    } catch (err) {
      say(err);
    } finally {
      busy = false;
    }
  }

  const signIn = () =>
    run(async () => {
      await signInWithPasskey();
      onSignedIn();
    });

  const send = () =>
    run(async () => {
      await sendCode();
      step = 'code';
      message = t.codeSent;
    });

  const verify = (event: SubmitEvent) => {
    event.preventDefault();
    return run(async () => {
      await verifyCode(code);
      step = 'passkey';
    });
  };

  const create = () =>
    run(async () => {
      await createPasskey();
      onSignedIn();
    });
</script>

<main class="door">
  <p class="eyebrow">{t.eyebrow}</p>
  {#if showing === 'sign-in'}
    <h1>{t.signInHeading}</h1>
    <button class="primary" disabled={busy} onclick={signIn}>{t.signInWithPasskey}</button>
    <button class="text" disabled={busy} onclick={() => ((view = 'enrol'), (step = 'send'), (message = ''))}>
      {t.setUp}
    </button>
  {:else}
    <h1>{t.enrolHeading}</h1>
    <p>{t.explain}</p>
    {#if step === 'send'}
      <button class="primary" disabled={busy} onclick={send}>{t.send}</button>
    {:else if step === 'code'}
      <form onsubmit={verify}>
        <label for="code">{t.codeLabel}</label>
        <input
          id="code"
          bind:value={code}
          inputmode="numeric"
          autocomplete="one-time-code"
          maxlength="6"
          pattern={'[0-9]{6}'}
          required
        />
        <button class="primary" disabled={busy} type="submit">{t.check}</button>
      </form>
      <button class="text" disabled={busy} onclick={send}>{t.sendAgain}</button>
    {:else}
      <p>{t.codeRight}</p>
      <button class="primary" disabled={busy} onclick={create}>{t.create}</button>
      <button class="text" disabled={busy} onclick={send}>{t.sendAgain}</button>
    {/if}
    {#if enrolled}
      <button class="text" disabled={busy} onclick={() => ((view = 'sign-in'), (message = ''))}>{t.back}</button>
    {/if}
  {/if}
  <p class="message" role="status" aria-live="polite">{message}</p>
</main>

<style>
  .door {
    max-width: 28rem;
    margin: 0 auto;
    padding: var(--space-9) var(--space-5);
    display: flex;
    flex-direction: column;
    align-items: flex-start;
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
  h1 {
    margin: 0;
    font-family: var(--type-sheet-heading-font-family);
    font-size: var(--type-sheet-heading-font-size);
    font-weight: var(--type-sheet-heading-font-weight);
    line-height: var(--type-sheet-heading-line-height);
    color: var(--fg-1);
  }
  p {
    margin: 0;
    color: var(--fg-2);
  }
  form {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
    width: 100%;
  }
  label {
    font-family: var(--type-label-font-family);
    font-size: var(--type-label-font-size);
    font-weight: var(--type-label-font-weight);
    letter-spacing: var(--type-label-letter-spacing);
    color: var(--fg-1);
  }
  input {
    min-height: var(--space-touch-min);
    padding: var(--space-3) var(--space-4);
    border: 1px solid var(--border-control);
    border-radius: var(--radius-sm);
    background: var(--bg);
    color: var(--fg-1);
    font: inherit;
    letter-spacing: 0.3em;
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
  button:disabled {
    cursor: default;
    opacity: 0.6;
  }
  .message {
    min-height: 1.4em;
    color: var(--fg-3);
  }
</style>
