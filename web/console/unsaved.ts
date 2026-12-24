// What the operator has typed on the Business tab and not yet saved. It is held here, and
// not in the form, because a session that ends puts the door in the form's place: after the
// sign-in the form finds it again. It is held in memory only, never in the browser's
// storage, so a reload loses it.
export type TextField = 'name' | 'tagline' | 'domain' | 'intended_purpose';

export const unsaved: { texts: Partial<Record<TextField, string>>; colours: Record<string, string> | null } = {
  texts: {},
  colours: null,
};
