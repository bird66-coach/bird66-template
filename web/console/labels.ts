import copy from './copy.json';

// Each field's label, for a refusal that quotes a passage of a field another tab holds.
export const businessLabels: Record<string, string> = {
  name: copy['console.business.name.label'],
  tagline: copy['console.business.tagline.label'],
  domain: copy['console.business.domain.label'],
  intended_purpose: copy['console.business.purpose.label'],
  member_terms: copy['console.business.documents.terms'],
  privacy_notice: copy['console.business.documents.privacy'],
  suitability_statement: copy['console.business.documents.suitability'],
  colours: copy['console.business.colours.heading'],
  profile: copy['console.business.profile.heading'],
};

// A passage in a document is shown with the document's name after this.
export const knowledgeLabels: Record<string, string> = { document: copy['console.knowledge.document'] };

export const personaLabels: Record<string, string> = {
  persona: copy['console.persona.persona.label'],
  manner: copy['console.persona.manner.label'],
  rationale: copy['console.persona.rationale.label'],
};

export const marketsLabels: Record<string, string> = {
  markets: copy['console.markets.served.heading'],
  crisis_resources: copy['console.markets.resources.heading'],
  crisis_statements: copy['console.markets.statements.heading'],
  closures: copy['console.markets.closures.heading'],
  break_prompt_minutes: copy['console.markets.break.heading'],
  spend_ceiling_usd: copy['console.markets.ceiling.heading'],
};
