import type { ResourceRow, StatementSet } from './api';

// What the operator has typed or chosen on the Business tab and not yet saved. It is held here, and
// not in the form, because a session that ends puts the door in the form's place: after the
// sign-in the form finds it again. It is held in memory only, never in the browser's
// storage, so a reload loses it. It is the one copy: a save that answers after the form was
// replaced sees what was typed in the new one.
export type TextField = 'name' | 'tagline' | 'domain' | 'intended_purpose';
export type ChoiceField = 'profile' | 'course_position';

export const unsaved = $state<{
  texts: Partial<Record<TextField, string>>;
  choices: Partial<Record<ChoiceField, string>>;
  colours: Record<string, string> | null;
}>({
  texts: {},
  choices: {},
  colours: null,
});

// The same for the Markets and safety tab. A list is null until the operator changes a row of
// it, and is then the whole list as the form shows it.
export type Lists = {
  markets: string[];
  crisis_resources: ResourceRow[];
  crisis_statements: StatementSet[];
  closures: string[];
};

export const unsavedMarkets = $state<{ lists: { [F in keyof Lists]: Lists[F] | null }; texts: Record<string, string> }>({
  lists: { markets: null, crisis_resources: null, crisis_statements: null, closures: null },
  texts: {},
});
