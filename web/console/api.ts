// The console's calls to its own origin. Every path is relative: the console loads nothing
// from another origin.

import { create, get, type Options } from '../passkey/passkey';

export type State = { enrolled: boolean; signed_in: boolean; ticket: boolean };

export type Overview = {
  pack: { state: 'verified' | 'refused'; version?: string; hash?: string; draft?: boolean; reason?: string };
  gpu: { configured: boolean };
  sessions: string;
  publishing: { known: boolean; gate: string; page: string; served: string; unserved: string };
  spend_ceiling: { served: number | null; draft: number | null };
  consent_retention_days: number; // 0 while the variable is not set
  sign_up: { open: boolean; missing: string[] } | null; // null where the instance runs no app
};

export type Image = 'logo' | 'backdrop';

// The three texts the operator writes for members. default is the scaffold's own draft of one,
// and version what the draft's text would be recorded as, empty where none is.
export type DocumentField = 'member_terms' | 'privacy_notice' | 'suitability_statement';

export type Business = {
  revision_id: string;
  name: string;
  tagline: string;
  domain: string;
  intended_purpose: string;
  colours: Record<string, string>;
  logo: boolean;
  backdrop: boolean;
  profile: '' | 'core' | 'teaching_profile';
  course_position: '' | 'hidden' | 'shown';
  defaults: { role: string; ground: 'light' | 'dark' | 'dark_card'; value: string }[];
  limits: Record<Image, { bytes: number; side: number }>;
  host: string;
  documents: Record<DocumentField, { text: string; default: string; version: string }>;
};

// Knowledge is the Knowledge base tab's read. Every size is in words, and an estimate.
export type Knowledge = {
  revision_id: string;
  documents: { id: string; name: string; words: number }[];
  words: number;
  budget_words: number;
  over_budget: boolean;
  model_known: boolean;
  limits: { file_bytes: number; documents: number };
};

// label is the row of a list a passage stands in, its number, its language or its country, or
// the name of a document.
export type Finding = { field: string; label: string; passage: string; rule: string; statement: string; withheld: boolean };

// What a save comes to when the instance read the value: stored, refused by the checks with
// what they found, or not of the field's shape, with the field and the reason word. A save
// that is unchanged stored nothing, since the draft holds the same already. An upload that is
// stored says how many pages held no text; one there is no room for, its size and the room.
// A new platform and a new secret are answered with the secret, once.
export type Saved =
  | { kind: 'saved'; unchanged: boolean; empty_pages?: number; client_id?: string; secret?: string }
  | { kind: 'refused'; findings: Finding[]; more: number }
  | { kind: 'invalid'; field: string; reason: string; row?: number; size?: number; room?: number };

export type Service = { name: string; phone: string; text: string; url: string; hours: string; verified_on: string };
export type ResourceRow = { country: string; language: string; age_bands: string[]; services: Service[] };
export type StatementSet = {
  language: string;
  risk_to_self: string;
  risk_to_another: string;
  medical_alcohol: string;
  medical_sedative: string;
  beyond_scope: string;
};
export type Market = { country: string; covered: boolean; lacks: string; language: string; closed: boolean };
export type Closed = { code: string; already_closed: boolean; profiles: string[]; citations: string[] };
export type Bounded = { value: number; least: number; most: number; default: number };
export type Option = { id: string; field: string; value: string; default: string; words: string[]; reason: string };

// The Markets and safety tab's read: the draft's values beside the pack's rows.
export type Markets = {
  revision_id: string;
  markets: Market[];
  covered: string[];
  lacking: Market[];
  crisis_resources: ResourceRow[];
  pack_resources: ResourceRow[];
  crisis_statements: (StatementSet & { needs_key: boolean })[];
  pack_statements: StatementSet[];
  closures: Closed[];
  pack_closures: Closed[];
  break_prompt_minutes: Bounded;
  spend_ceiling_usd: Bounded;
  options: Option[];
  approval_list: string[];
  floor: { id: string; reason: string }[];
  refused: { field: string; detail: string }[];
  countries: string[];
  languages: string[];
  regions: string[];
  age_bands: string[];
};

export type PersonaTexts = { persona: string; manner: string; rationale: string };
export type Persona = PersonaTexts & {
  revision_id: string;
  limits: { persona: number; manner: number; rationale: number };
};

// A processor terms record: what the operator recorded of a party's terms. An empty value is
// not recorded.
export type ProcessorRecord = {
  name: string;
  terms_version: string;
  training: string;
  human_access: string;
  dpa: string;
  retention: string;
};

export type MayServe = { may_serve: boolean; missing: string[] };

// A party, and the draft's record that speaks for it, which was made for record_host. draft
// is what the draft would let the party do, and served what the instance lets it do now.
export type Party = {
  role: string;
  vendor: string;
  host: string;
  in_use: boolean;
  record: ProcessorRecord | null;
  record_host: string;
  draft: MayServe;
  served: MayServe;
  label: 'may_serve' | 'may_not_serve' | 'fixtures_only';
};

// A kind of party a record can be made for, and the answers it takes.
export type PartyKind = {
  role: string;
  vendor: string;
  training: string[];
  human_access: string[];
  retention: string[];
  needs_retention: boolean;
};

export type Processors = {
  revision_id: string;
  parties: Party[];
  options: PartyKind[];
  limits: { records: number; name: number; terms_version: number };
};

// A host that members' data can reach through a platform or the provider.
export type PartyHost = { host: string; draft: MayServe; served: MayServe };
export type Platform = { client_id: string; name: string; addresses: string[]; served: boolean; hosts: PartyHost[] };
export type KeyName = 'id_token' | 'sign_in_token';

// The Sign-in and hosts tab's read. app_origin is empty where there is no app, and then the
// rest is empty too. document is about the provider that is served.
export type Hosts = {
  revision_id: string;
  app_origin: string;
  platforms: Platform[];
  provider: {
    issuer: string;
    client_id: string;
    served: boolean;
    host: PartyHost;
    document: { asked: boolean; answered: boolean; hosts: string[] };
  } | null;
  give: { discovery: string; authorize: string; token: string; userinfo: string };
  return_address: string;
  secret_set: boolean;
  keys: { key: KeyName; since: string; until: string }[];
  limits: { platforms: number; addresses: number };
};

export type Revision = {
  revision_id: string;
  author: string;
  created_at: string;
  content_hash: string;
  checks: { check: string; result: string }[];
  commit: string;
  commit_page: string;
  status: string;
  reason: string;
  detail: string;
  overdue: boolean;
  served: boolean;
};

// Where publishing stands: gate is the word of why it is off, empty when it is on.
export type Standing = {
  repository: string;
  connected: boolean;
  gate: string;
  gate_page: string;
  draft: Revision | null;
  checking: Revision | null;
  served: string;
  unserved: string;
};

export type Registered = { app_id: string; install_page: string; private_key: string };

export class Refused extends Error {
  constructor(
    readonly code: string,
    readonly body: unknown = null,
  ) {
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
    throw new Refused(json.error ?? 'unavailable', json);
  }
  return json as T;
}

export const fetchState = () => call<State>('GET', '/v1/console/state');
export const overview = () => call<Overview>('GET', '/v1/console/overview');
export const sendCode = () => call<unknown>('POST', '/v1/console/enrolment/code');
export const verifyCode = (code: string) => call<unknown>('POST', '/v1/console/enrolment/verify', { code });
export const business = () => call<Business>('GET', '/v1/console/business');
export const processors = () => call<Processors>('GET', '/v1/console/processors');

export const markets = () => call<Markets>('GET', '/v1/console/markets');

async function save(path: string, body: unknown): Promise<Saved> {
  try {
    return { ...(await call<{ unchanged: boolean }>('POST', path, body)), kind: 'saved' };
  } catch (err) {
    if (err instanceof Refused && (err.code === 'refused' || err.code === 'invalid')) {
      return { ...(err.body as object), kind: err.code } as Saved;
    }
    throw err;
  }
}

// saveValue saves one field on the revision the form was read from: a text, a choice by its
// stored word, or the colours by role.
export const saveValue = (parent: string, field: string, value: string | Record<string, string>) =>
  save('/v1/console/business', { parent, field, value });

// saveMarkets saves one field of the Markets and safety tab: a list whole, or a text.
export const saveMarkets = (parent: string, field: string, value: unknown) =>
  save('/v1/console/markets', { parent, field, value });

// saveImage saves one image, or with no file removes it.
export async function saveImage(parent: string, field: Image, file: File | null): Promise<Saved> {
  let bin = '';
  if (file) {
    for (const b of new Uint8Array(await file.arrayBuffer())) {
      bin += String.fromCharCode(b);
    }
  }
  return save('/v1/console/business/image', { parent, field, data: btoa(bin) });
}

export const knowledge = () => call<Knowledge>('GET', '/v1/console/knowledge');

// addDocument uploads a file as a document of the draft, under a name.
export const addDocument = async (parent: string, name: string, file: File) =>
  save('/v1/console/knowledge', { parent, name, data: await base64(file) });

export const removeDocument = (parent: string, document: string) =>
  save('/v1/console/knowledge/remove', { parent, document });

// documentText is where a document's stored text is read.
export const documentText = (id: string) => '/v1/console/knowledge/' + id + '.txt';

// base64 is a file's bytes. The browser makes it from the file at once: a file here can be
// ten million bytes.
function base64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onerror = () => reject(reader.error);
    reader.onload = () => {
      const url = String(reader.result);
      resolve(file.size > 0 ? url.slice(url.indexOf(',') + 1) : '');
    };
    reader.readAsDataURL(file);
  });
}

export const persona = () => call<Persona>('GET', '/v1/console/persona');

// savePersona saves the persona, the manner and the reason for them, together.
export const savePersona = (parent: string, texts: PersonaTexts) =>
  save('/v1/console/persona', { parent, ...texts });

// saveProcessor saves one party's record, or with no record removes it.
export const saveProcessor = (
  parent: string,
  party: { role: string; vendor: string; host: string },
  record: ProcessorRecord | null,
) => save('/v1/console/processors', { parent, field: 'processor_terms', value: { ...party, record } });

export const hosts = () => call<Hosts>('GET', '/v1/console/hosts');

// savePlatform does one act on one platform of the draft.
export const savePlatform = (
  parent: string,
  act: 'add' | 'change' | 'new_secret' | 'remove',
  client_id: string,
  name = '',
  addresses: string[] = [],
) => save('/v1/console/hosts', { parent, field: 'oidc_clients', value: { act, client_id, name, addresses } });

// saveProvider sets the operator's own identity provider, or with null takes it away.
export const saveProvider = (parent: string, to: { issuer: string; client_id: string } | null) =>
  save('/v1/console/hosts', {
    parent,
    field: 'federation',
    value: { act: to ? 'set' : 'remove', issuer: to?.issuer ?? '', client_id: to?.client_id ?? '' },
  });

// turnKey makes a new key, or stops accepting the one before it. It takes effect at once.
export const turnKey = (act: 'rotate' | 'retire', key: KeyName) =>
  call<unknown>('POST', '/v1/console/keys/' + act, { key });

export const standing = () => call<Standing>('GET', '/v1/console/publish');
export const revisions = () => call<{ revisions: Revision[]; older: number }>('GET', '/v1/console/revisions');
export const exportPath = '/v1/console/revisions/export';
export const publish = (revision_id: string) =>
  call<{ commit: string; confirmed: boolean }>('POST', '/v1/console/publish', { revision_id });
export const beginApp = (organisation: boolean) =>
  call<{ address: string; manifest: string }>('POST', '/v1/console/github/begin', { organisation });
export const finishApp = (code: string, state: string) =>
  call<Registered>('POST', '/v1/console/github/finish', { code, state });

export const signOut = () => call<unknown>('POST', '/v1/console/sign-out');

type Begun = { ceremony: string; options: Options };

// createPasskey registers a passkey under the enrolment ticket the console holds.
export async function createPasskey(): Promise<void> {
  const begun = await call<Begun>('POST', '/v1/console/passkey/begin');
  const credential = await create(begun.options);
  if (!credential) {
    throw new Refused('ceremony_failed');
  }
  await call('POST', '/v1/console/passkey/finish', { ceremony: begun.ceremony, credential });
}

// signInWithPasskey signs in with any passkey registered for this console.
export async function signInWithPasskey(): Promise<void> {
  const begun = await call<Begun>('POST', '/v1/console/sign-in/begin');
  const credential = await get(begun.options);
  if (!credential) {
    throw new Refused('ceremony_failed');
  }
  await call('POST', '/v1/console/sign-in/finish', { ceremony: begun.ceremony, credential });
}
