<script lang="ts">
  import { onDestroy, onMount, tick } from 'svelte';
  import { askCode, Refused, signInWithPasskey, toProvider, verifyCode } from './api';
  import copy from './copy.json';
  import Notice from './Notice.svelte';
  import { supported } from '../passkey/passkey';
  import { wordsFor } from './words';

  let {
    open,
    signUp,
    onCode,
    onPasskey,
    announce,
    provider,
    came = '',
    within = false,
  }: {
    open: boolean;
    signUp: boolean; // somebody new can make an account here now
    onCode: () => void;
    onPasskey: () => Promise<void>;
    announce: boolean;
    provider: string; // the operator's own provider, by name, or empty
    came?: string; // what became of a sign-in through it
    within?: boolean; // the door stands in another page, under its heading
  } = $props();

  const LENGTH = 6;
  const AGAIN_AFTER_MS = 30_000;

  // Every word this component shows is a row of copy.json.
  const t = {
    heading: copy['sign_in.heading'],
    intro: copy['sign_in.intro'],
    email: copy['sign_in.email'],
    send: copy['sign_in.send'],
    closed: copy['sign_in.closed'],
    noSignUp: copy['sign_in.no_sign_up'],
    codeHeading: copy['sign_in.code_heading'],
    sent: copy['sign_in.sent'],
    share: copy['sign_in.share'],
    code: copy['sign_in.code'],
    digit: copy['sign_in.digit'],
    stay: copy['sign_in.stay'],
    verify: copy['sign_in.verify'],
    again: copy['sign_in.again'],
    other: copy['sign_in.other'],
    incomplete: copy['sign_in.code_wrong'],
    havePasskey: copy['passkey.have'],
    failed: copy['sign_in.failed'],
    usePasskey: copy['passkey.sign_in'],
    emailClosed: copy['passkey.email_closed'],
    goProvider: copy['provider.go'],
    providerEmailClosed: copy['provider.email_closed'],
  };

  let step = $state<'email' | 'code'>('email');
  let email = $state('');
  let digits = $state<string[]>(Array(LENGTH).fill(''));
  let busy = $state(false);
  let sent = $state('');
  let problem = $state('');
  let badAddress = $state(false); // the problem is the address itself
  let passkeyProblem = $state('');
  // svelte-ignore state_referenced_locally
  let providerProblem = $state(came); // the door is made anew at each return
  let spent = $state(false); // the code can no longer sign in: only a new one is offered
  let mayAskAgain = $state(false);

  let heading = $state<HTMLHeadingElement>();
  let emailField = $state<HTMLInputElement>();
  let againButton = $state<HTMLButtonElement>();
  let passkeyButton = $state<HTMLButtonElement>();
  let providerButton = $state<HTMLButtonElement>();
  const fields = $state<(HTMLInputElement | undefined)[]>([]);

  let timer: ReturnType<typeof setTimeout> | undefined;
  onDestroy(() => clearTimeout(timer));

  // After a sign-out the page has changed under whoever did it: the heading is read out.
  onMount(() => {
    if (announce) heading?.focus();
  });

  const focusDigit = (i: number) => fields[Math.min(i, LENGTH - 1)]?.focus();

  const named = (text: string) => text.replace('{provider}', () => provider);

  const digitLabel = (i: number) => t.digit.replace('{n}', String(i + 1));

  // toNext puts the focus on what the code step wants next.
  const toNext = () => (spent ? againButton?.focus() : focusDigit(0));

  // send asks for a code, the first or a new one. A refused one leaves the code before it as
  // it was.
  async function send(event?: SubmitEvent) {
    event?.preventDefault();
    busy = true;
    problem = '';
    passkeyProblem = '';
    providerProblem = '';
    badAddress = false;
    sent = '';
    let asked = false;
    try {
      await askCode(email);
      asked = true;
      step = 'code';
      digits = Array(LENGTH).fill('');
      spent = false;
      mayAskAgain = false;
      clearTimeout(timer);
      timer = setTimeout(() => (mayAskAgain = true), AGAIN_AFTER_MS);
    } catch (err) {
      problem = wordsFor(err, provider);
      badAddress = err instanceof Refused && err.code === 'bad_address';
    }
    busy = false;
    await tick();
    if (step === 'email') {
      emailField?.focus();
      return;
    }
    if (asked) sent = t.sent;
    toNext();
  }

  async function verify(event: SubmitEvent) {
    event.preventDefault();
    problem = '';
    const empty = digits.indexOf('');
    if (empty >= 0) {
      // Not sent: it would be refused, and there are only five tries.
      await tick();
      problem = t.incomplete;
      focusDigit(empty);
      return;
    }
    busy = true;
    try {
      await verifyCode(digits.join(''));
      onCode();
      return;
    } catch (err) {
      problem = wordsFor(err, provider);
      const code = err instanceof Refused ? err.code : '';
      spent = code === 'code_spent' || code === 'code_gone';
      if (spent || code === 'code_wrong') {
        digits = Array(LENGTH).fill('');
      }
    }
    busy = false;
    await tick();
    toNext();
  }

  async function passkey() {
    busy = true;
    problem = '';
    passkeyProblem = '';
    providerProblem = '';
    badAddress = false;
    try {
      await signInWithPasskey();
      await onPasskey();
      passkeyProblem = t.failed; // still here: the browser did not keep the sign-in
    } catch (err) {
      passkeyProblem = wordsFor(err);
    }
    busy = false;
    await tick();
    passkeyButton?.focus();
  }

  // away goes to the operator's provider. The page is left, so only a refusal comes back here.
  async function away() {
    busy = true;
    problem = '';
    passkeyProblem = '';
    providerProblem = '';
    badAddress = false;
    try {
      await toProvider();
      return;
    } catch (err) {
      providerProblem = wordsFor(err, provider);
    }
    busy = false;
    await tick();
    providerButton?.focus();
  }

  function another() {
    clearTimeout(timer);
    step = 'email';
    problem = '';
    badAddress = false;
    void tick().then(() => emailField?.focus());
  }

  const digitsIn = (text: string) => text.replace(/[^0-9]/g, '');

  // put spreads the digits that came in one field over the six: from the first when they are
  // a whole code, and otherwise from that field.
  function put(i: number, given: string) {
    const from = given.length >= LENGTH ? 0 : i;
    for (let n = 0; n < given.length && from + n < LENGTH; n++) {
      digits[from + n] = given[n];
    }
    focusDigit(from + given.length);
  }

  function typed(i: number, event: Event & { currentTarget: HTMLInputElement }) {
    const field = event.currentTarget;
    let given = digitsIn(field.value);
    if (given.length > 1 && given.length < LENGTH) {
      // A digit typed beside the one there takes its place.
      given = digitsIn((event as unknown as InputEvent).data ?? '').slice(-1) || given.slice(-1);
    }
    if (given === '') {
      digits[i] = '';
    } else {
      put(i, given);
    }
    field.value = digits[i]; // whatever else was typed goes
  }

  function pasted(i: number, event: ClipboardEvent) {
    event.preventDefault();
    const given = digitsIn(event.clipboardData?.getData('text') ?? '');
    if (given !== '') {
      put(i, given);
    }
  }

  function pressed(i: number, event: KeyboardEvent) {
    if (event.key === 'Backspace' && digits[i] === '' && i > 0) {
      event.preventDefault();
      focusDigit(i - 1);
    }
  }
</script>

<svelte:element this={within ? 'section' : 'main'} class="door" class:within>
  {#if step === 'email'}
    <svelte:element this={within ? 'h2' : 'h1'} class="title" bind:this={heading} tabindex="-1">{t.heading}</svelte:element>
    {#if !signUp && (open || provider) && came !== t.noSignUp}
      <p>{t.noSignUp}</p>
    {/if}
    {#if open}
      <p>{t.intro}</p>
      <form novalidate onsubmit={send}>
        <div class="field">
          <label for="email">{t.email}</label>
          <input
            id="email"
            type="email"
            autocomplete="email"
            bind:value={email}
            bind:this={emailField}
            aria-describedby="problem"
            aria-invalid={badAddress}
          />
          <p class="problem" id="problem" role="status">{problem}</p>
        </div>
        <button class="primary" disabled={busy} type="submit">{t.send}</button>
      </form>
    {:else}
      <p>{provider ? named(t.providerEmailClosed) : supported() ? t.emailClosed : t.closed}</p>
    {/if}
    {#if supported()}
      <div class="passkey">
        {#if open}<p>{t.havePasskey}</p>{/if}
        <button class="secondary" disabled={busy} bind:this={passkeyButton} onclick={passkey}>{t.usePasskey}</button>
        <p class="problem" role="status">{passkeyProblem}</p>
      </div>
    {/if}
    {#if provider}
      <div class="passkey">
        <button class="secondary" disabled={busy} bind:this={providerButton} onclick={away}>{named(t.goProvider)}</button>
        <p class="problem" role="status">{providerProblem}</p>
      </div>
    {:else if came}
      <p class="problem" role="status">{came}</p>
    {/if}
    <Notice />
  {:else}
    <svelte:element this={within ? 'h2' : 'h1'} class="title">{t.codeHeading}</svelte:element>
    <p class="sent" role="status">{sent}</p>
    <form novalidate onsubmit={verify}>
      <fieldset disabled={spent} aria-describedby="problem">
        <legend>{t.code}</legend>
        <div class="digits">
          {#each digits as digit, i (i)}
            <input
              type="text"
              inputmode="numeric"
              autocomplete={i === 0 ? 'one-time-code' : 'off'}
              aria-label={digitLabel(i)}
              value={digit}
              bind:this={fields[i]}
              oninput={(event) => typed(i, event)}
              onpaste={(event) => pasted(i, event)}
              onkeydown={(event) => pressed(i, event)}
              onfocus={(event) => event.currentTarget.select()}
            />
          {/each}
        </div>
      </fieldset>
      <p class="problem" id="problem" role="status">{problem}</p>
      {#if !spent}
        <p class="note">{t.stay}</p>
        <button class="primary" disabled={busy} type="submit">{t.verify}</button>
      {/if}
    </form>
    {#if spent}
      <button class="primary" disabled={busy} bind:this={againButton} onclick={() => send()}>{t.again}</button>
    {:else if mayAskAgain}
      <button class="text" disabled={busy} onclick={() => send()}>{t.again}</button>
    {/if}
    <button class="text" disabled={busy} onclick={another}>{t.other}</button>
    <p class="note">{t.share}</p>
  {/if}
</svelte:element>

<style>
  .door {
    max-width: 28rem;
    margin: 0 auto;
    padding: var(--space-8) var(--space-4);
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
  .door.within {
    width: 100%;
    padding: var(--space-4) 0 0;
  }
  .title {
    margin: 0;
    font-family: var(--type-h4-font-family);
    font-size: var(--type-h4-font-size);
    font-weight: var(--type-h4-font-weight);
    line-height: var(--type-h4-line-height);
    color: var(--fg-1);
    outline: none;
    overflow-wrap: anywhere;
  }
  p {
    margin: 0;
  }
  form {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
  }
  .field {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }
  fieldset {
    min-width: 0;
    margin: 0;
    padding: 0;
    border: 0;
  }
  label,
  legend {
    padding: 0;
    font-family: var(--type-label-font-family);
    font-size: var(--type-label-font-size);
    font-weight: var(--type-label-font-weight);
    letter-spacing: var(--type-label-letter-spacing);
    color: var(--fg-1);
  }
  input {
    box-sizing: border-box;
    width: 100%;
    min-width: 0;
    min-height: var(--space-touch-min);
    padding: var(--space-3) var(--space-4);
    border: 1px solid var(--border-control);
    border-radius: var(--radius-sm);
    background: var(--bg);
    color: var(--fg-1);
    font: inherit;
  }
  .digits {
    display: flex;
    gap: var(--space-1);
    margin-top: var(--space-2);
  }
  .digits input {
    padding: var(--space-3) 0;
    text-align: center;
  }
  .digits input:disabled {
    opacity: 0.6;
  }
  .sent,
  .problem {
    min-height: calc(1em * var(--type-body-line-height));
  }
  .note {
    font-family: var(--type-ui-font-family);
    font-size: var(--type-ui-font-size);
    line-height: var(--type-ui-line-height);
    color: var(--fg-3);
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
  .passkey {
    display: flex;
    flex-direction: column;
    gap: var(--space-2);
  }
  .secondary {
    width: 100%;
    min-height: var(--space-touch-min);
    padding: var(--space-3) var(--space-6);
    border: 1px solid var(--border-control);
    border-radius: var(--radius-full);
    background: var(--bg);
    color: var(--link);
    font-family: var(--type-ui-font-family);
    font-size: var(--type-ui-font-size);
    font-weight: 500;
    cursor: pointer;
  }
  .secondary:hover {
    color: var(--link-hover);
  }
  .text {
    align-self: flex-start;
    min-height: var(--space-touch-min);
    padding: var(--space-2) 0;
    border: 0;
    background: none;
    color: var(--link);
    font: inherit;
    text-decoration: underline;
    cursor: pointer;
  }
  .text:hover {
    color: var(--link-hover);
  }
  button:disabled {
    cursor: default;
    opacity: 0.6;
  }
</style>
