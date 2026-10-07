// The console's calls to its own origin. Every path is relative: the console loads nothing
// from another origin. A passkey's options and responses cross as base64url text, which the
// browser takes and gives as bytes.

export type State = { enrolled: boolean; signed_in: boolean; ticket: boolean };

export type Overview = {
  pack: { state: 'verified' | 'refused'; version?: string; hash?: string; draft?: boolean; reason?: string };
  gpu: { configured: boolean };
  sessions: string;
};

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
  const res = await fetch(path, init);
  if (res.status === 204) {
    return undefined as T;
  }
  const json = (await res.json().catch(() => ({}))) as { error?: string };
  if (!res.ok) {
    throw new Refused(json.error ?? 'unavailable');
  }
  return json as T;
}

export const fetchState = () => call<State>('GET', '/v1/console/state');
export const overview = () => call<Overview>('GET', '/v1/console/overview');
export const sendCode = () => call<unknown>('POST', '/v1/console/enrolment/code');
export const verifyCode = (code: string) => call<unknown>('POST', '/v1/console/enrolment/verify', { code });
export const signOut = () => call<unknown>('POST', '/v1/console/sign-out');

function fromB64url(s: string): ArrayBuffer {
  const b64 = s.replace(/-/g, '+').replace(/_/g, '/');
  const bin = atob(b64 + '='.repeat((4 - (b64.length % 4)) % 4));
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) {
    out[i] = bin.charCodeAt(i);
  }
  return out.buffer;
}

function toB64url(buf: ArrayBuffer | null): string {
  if (!buf) {
    return '';
  }
  let bin = '';
  for (const b of new Uint8Array(buf)) {
    bin += String.fromCharCode(b);
  }
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

type Begun = { ceremony: string; options: { publicKey: Record<string, unknown> } };
type Descriptor = { id: string; type: string; transports?: string[] };

// createPasskey registers a passkey under the enrolment ticket the console holds.
export async function createPasskey(): Promise<void> {
  const begun = await call<Begun>('POST', '/v1/console/passkey/begin');
  const pk = begun.options.publicKey as Record<string, unknown> & {
    challenge: string;
    user: { id: string; name: string; displayName: string };
    excludeCredentials?: Descriptor[];
  };
  const publicKey = {
    ...pk,
    challenge: fromB64url(pk.challenge),
    user: { ...pk.user, id: fromB64url(pk.user.id) },
    excludeCredentials: (pk.excludeCredentials ?? []).map((c) => ({ ...c, id: fromB64url(c.id) })),
  } as unknown as PublicKeyCredentialCreationOptions;
  const cred = (await navigator.credentials.create({ publicKey })) as PublicKeyCredential | null;
  if (!cred) {
    throw new Refused('ceremony_failed');
  }
  const res = cred.response as AuthenticatorAttestationResponse;
  await call('POST', '/v1/console/passkey/finish', {
    ceremony: begun.ceremony,
    credential: {
      id: cred.id,
      rawId: toB64url(cred.rawId),
      type: cred.type,
      response: { clientDataJSON: toB64url(res.clientDataJSON), attestationObject: toB64url(res.attestationObject) },
      clientExtensionResults: {},
    },
  });
}

// signInWithPasskey signs in with any passkey registered for this console.
export async function signInWithPasskey(): Promise<void> {
  const begun = await call<Begun>('POST', '/v1/console/sign-in/begin');
  const pk = begun.options.publicKey as Record<string, unknown> & { challenge: string; allowCredentials?: Descriptor[] };
  const publicKey = {
    ...pk,
    challenge: fromB64url(pk.challenge),
    allowCredentials: (pk.allowCredentials ?? []).map((c) => ({ ...c, id: fromB64url(c.id) })),
  } as unknown as PublicKeyCredentialRequestOptions;
  const cred = (await navigator.credentials.get({ publicKey })) as PublicKeyCredential | null;
  if (!cred) {
    throw new Refused('ceremony_failed');
  }
  const res = cred.response as AuthenticatorAssertionResponse;
  await call('POST', '/v1/console/sign-in/finish', {
    ceremony: begun.ceremony,
    credential: {
      id: cred.id,
      rawId: toB64url(cred.rawId),
      type: cred.type,
      response: {
        clientDataJSON: toB64url(res.clientDataJSON),
        authenticatorData: toB64url(res.authenticatorData),
        signature: toB64url(res.signature),
        userHandle: toB64url(res.userHandle),
      },
      clientExtensionResults: {},
    },
  });
}
