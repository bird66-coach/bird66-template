// The app's calls to its own origin. Every path is relative: the app loads nothing from
// another origin. The sign-in lives in a cookie that no script reads, so nothing here holds
// a token.

import { create, get, type Options } from '../passkey/passkey';

// provider is the name of the operator's own provider, empty when nobody may sign in with it.
export type State = { signed_in: boolean; open: boolean; provider: string };

// Waiting is the platform's request this browser holds, for the member to answer.
export type Waiting =
  | { waiting: false }
  | {
      waiting: true;
      request: string;
      platform: string;
      open: boolean;
      signed_in: boolean;
      again: boolean;
      asks_email: boolean;
      has_email: boolean;
    };

// Refused is an answer that is not a yes, with the instance's word for it. unavailable
// stands for an instance that did not answer, or not in its own words.
export class Refused extends Error {
  constructor(readonly code: string) {
    super(code);
  }
}

async function call<T>(method: 'GET' | 'POST', path: string, body?: unknown): Promise<T> {
  const init: RequestInit = { method, credentials: 'same-origin' };
  if (method === 'POST') {
    init.headers = { 'Content-Type': 'application/json' };
    init.body = JSON.stringify(body ?? {});
  }
  const res = await fetch(path, init).catch(() => {
    throw new Refused('unavailable');
  });
  const json = (await res.json().catch(() => ({}))) as { error?: string };
  if (!res.ok) {
    throw new Refused(json.error ?? 'unavailable');
  }
  return json as T;
}

export const fetchState = () => call<State>('GET', '/v1/member/state');
export const askCode = (email: string) => call<unknown>('POST', '/v1/sign-in/code', { email });
export const verifyCode = (code: string) => call<unknown>('POST', '/v1/sign-in/verify', { code });

export const fetchWaiting = () => call<Waiting>('GET', '/v1/continue');

// answer gives the member's yes or no to one request, and goes back to the platform.
export async function answer(request: string, yes: { shareEmail: boolean } | null): Promise<void> {
  const to = yes
    ? await call<{ location: string }>('POST', '/v1/continue', { request, share_email: yes.shareEmail })
    : await call<{ location: string }>('POST', '/v1/continue/cancel', { request });
  location.assign(to.location);
}

// toProvider goes to the operator's provider, and finishProvider ends that sign-in here.
export async function toProvider(): Promise<void> {
  const to = await call<{ location: string }>('POST', '/v1/sign-in/provider/begin');
  location.assign(to.location);
}
export const finishProvider = (code: string, state: string) =>
  call<unknown>('POST', '/v1/sign-in/provider/finish', { code, state });

export const signOut = () => call<unknown>('POST', '/v1/sign-out');

type Begun = { ceremony: string; options: Options };

// addPasskey adds a passkey for whoever is signed in. passkey_exists stands for a device that
// holds one of theirs already, and passkey_failed for whatever else the browser says.
export async function addPasskey(): Promise<void> {
  const begun = await call<Begun>('POST', '/v1/member/passkey/begin');
  const credential = await create(begun.options).catch((err: unknown) => {
    throw new Refused(named(err, 'InvalidStateError') ? 'passkey_exists' : 'passkey_failed');
  });
  if (!credential) {
    throw new Refused('passkey_failed');
  }
  await call('POST', '/v1/member/passkey/finish', { ceremony: begun.ceremony, credential });
}

// signInWithPasskey signs in with any passkey the browser holds for this app.
// passkey_cancelled stands for a browser that used none.
export async function signInWithPasskey(): Promise<void> {
  const begun = await call<Begun>('POST', '/v1/sign-in/passkey/begin');
  const credential = await get(begun.options).catch((err: unknown) => {
    throw named(err, 'NotAllowedError') ? new Refused('passkey_cancelled') : err;
  });
  if (!credential) {
    throw new Refused('passkey_cancelled');
  }
  await call('POST', '/v1/sign-in/passkey/finish', { ceremony: begun.ceremony, credential });
}

const named = (err: unknown, name: string) => err instanceof DOMException && err.name === name;
