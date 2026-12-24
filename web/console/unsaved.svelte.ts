// What the operator has typed or chosen on the Business tab and the Persona and voice tab and not yet saved. It is held here, and
// not in the form, because a session that ends puts the door in the form's place: after the
// sign-in the form finds it again. It is held in memory only, never in the browser's
// storage, so a reload loses it. It is the one copy: a save that answers after the form was
// replaced sees what was typed in the new one.
export type TextField = 'name' | 'tagline' | 'domain' | 'intended_purpose';
export type ChoiceField = 'profile' | 'course_position';
export type PersonaField = 'persona' | 'manner' | 'rationale';

export const unsaved = $state<{
  texts: Partial<Record<TextField, string>>;
  choices: Partial<Record<ChoiceField, string>>;
  colours: Record<string, string> | null;
  persona: Partial<Record<PersonaField, string>>;
}>({
  texts: {},
  choices: {},
  colours: null,
  persona: {},
});
