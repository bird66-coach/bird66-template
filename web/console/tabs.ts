// The console's ten tabs (EXPERIENCE.md §5.1), and what each empty one will hold. The words
// are draft chrome copy the operator may edit.
export type Tab = { id: string; name: string; holds: string };

export const tabs: Tab[] = [
  { id: 'overview', name: 'Overview', holds: '' },
  {
    id: 'business',
    name: 'Business',
    holds: 'Your business’s name, logo, colours and domain, its profile, its intended-purpose statement and a backdrop image will be set here.',
  },
  {
    id: 'knowledge-base',
    name: 'Knowledge base',
    holds: 'Your uploads will be listed here, with the room they take in the model’s context.',
  },
  {
    id: 'courses',
    name: 'Courses',
    holds: 'Your courses and their units will be built here, with the examples each gate is checked against.',
  },
  {
    id: 'persona-and-voice',
    name: 'Persona and voice',
    holds: 'The mentor’s persona, the model it runs on and the voice it speaks with will be chosen here.',
  },
  {
    id: 'markets-and-safety',
    name: 'Markets and safety',
    holds: 'The markets you serve, the crisis resources you add, your statements for uncovered markets and the session options will be set here.',
  },
  {
    id: 'vendors-and-processors',
    name: 'Vendors and processors',
    holds: 'A processor terms record for each vendor and processor will be kept here.',
  },
  {
    id: 'sign-in-and-hosts',
    name: 'Sign-in and hosts',
    holds: 'Sign-in clients, embed hosts, host keys and setup-agent tokens will be managed here.',
  },
  {
    id: 'member-requests',
    name: 'Member requests',
    holds: 'Verified correction and deletion requests from members will be acted on here.',
  },
  {
    id: 'revisions',
    name: 'Revisions',
    holds: 'Every revision of your content will be listed here, with its checks, its commit and its status.',
  },
];
