// Passkeys as a browser takes and gives them, for the console and the member's app. The
// instance's options and answers are base64url text, and the browser's are bytes. Nothing
// here is shown to a person: a browser that says no throws its own error, and one that gives
// nothing is null.

export type Options = { publicKey: Record<string, unknown> };
type Descriptor = { id: string; type: string; transports?: string[] };

// supported is whether this browser has passkeys at all.
export const supported = () => typeof PublicKeyCredential === 'function';

// create makes a passkey from a registration's options, and returns what ends it.
export async function create(options: Options): Promise<unknown> {
  const pk = options.publicKey as Record<string, unknown> & {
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
    return null;
  }
  const res = cred.response as AuthenticatorAttestationResponse;
  return {
    id: cred.id,
    rawId: toB64url(cred.rawId),
    type: cred.type,
    response: { clientDataJSON: toB64url(res.clientDataJSON), attestationObject: toB64url(res.attestationObject) },
    clientExtensionResults: {},
  };
}

// get uses a passkey for a sign-in's options, and returns what ends it.
export async function get(options: Options): Promise<unknown> {
  const pk = options.publicKey as Record<string, unknown> & { challenge: string; allowCredentials?: Descriptor[] };
  const publicKey = {
    ...pk,
    challenge: fromB64url(pk.challenge),
    allowCredentials: (pk.allowCredentials ?? []).map((c) => ({ ...c, id: fromB64url(c.id) })),
  } as unknown as PublicKeyCredentialRequestOptions;
  const cred = (await navigator.credentials.get({ publicKey })) as PublicKeyCredential | null;
  if (!cred) {
    return null;
  }
  const res = cred.response as AuthenticatorAssertionResponse;
  return {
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
  };
}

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
