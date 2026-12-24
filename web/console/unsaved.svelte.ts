import type { Finding, Knowledge, ProcessorRecord, ResourceRow, StatementSet } from './api';

// What the operator has typed or chosen on a tab and not yet saved. It is held here, and not
// in the form, because a session that ends puts the door in the form's place: after the
// sign-in the form finds it again. It is held in memory only, never in the browser's
// storage, so a reload loses it. It is the one copy: a save that answers after the form was
// replaced sees what was typed in the new one.
export type TextField = 'name' | 'tagline' | 'domain' | 'intended_purpose';
export type ChoiceField = 'profile' | 'course_position';

export const unsaved = $state<{
  texts: Partial<Record<TextField, string>>;
  choices: Partial<Record<ChoiceField, string>>;
  colours: Record<string, string> | null;
  // The processor terms: the changes to each record, by the party it is made for, and the
  // record being added.
  records: Record<string, Partial<ProcessorRecord>>;
  adding: Partial<ProcessorRecord & { role: string; vendor: string; host: string }>;
}>({
  texts: {},
  choices: {},
  colours: null,
  records: {},
  adding: {},
});

// The same for the Markets and safety tab. A list is null until the operator changes a row of
// it, and is then the whole list as the form shows it.
export type Lists = {
  markets: string[];
  crisis_resources: ResourceRow[];
  crisis_statements: StatementSet[];
  closures: string[];
};

// began is the draft's list, as text, that the operator started from: a draft that holds
// another one by now was changed somewhere else, and the form says so before it is saved over.
export const unsavedMarkets = $state<{
  lists: { [F in keyof Lists]: Lists[F] | null };
  began: Partial<Record<keyof Lists, string>>;
  texts: Record<string, string>;
}>({
  lists: { markets: null, crisis_resources: null, crisis_statements: null, closures: null },
  began: {},
  texts: {},
});

// The Knowledge base tab's own: the list as it was last read, the file chosen and its name,
// and what the last upload came to. Reading a long file takes minutes, and an operator who
// has looked at another tab meanwhile finds the answer here.
export type Answer = { message: string } | { findings: Finding[]; more: number };

export const shelf = $state<{
  tab: Knowledge | null;
  unavailable: boolean;
  file: File | null;
  name: string;
  busy: '' | 'upload' | 'remove';
  uploaded: Answer | null;
  removed: Answer | null;
}>({
  tab: null,
  unavailable: false,
  file: null,
  name: '',
  busy: '',
  uploaded: null,
  removed: null,
});
