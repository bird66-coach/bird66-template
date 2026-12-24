import copy from './copy.json';

// The console's ten tabs (EXPERIENCE.md §5.1). Each row's words are rows of copy.json: the
// tab's name, what the empty tab will hold, and the labels of its two cards. The Overview
// holds its own detail, so it has no such sentence. The words are draft chrome copy the
// operator may edit.
export type Tab = { id: string; name: string; holds: string; listLabel: string; detailLabel: string };

export const tabs: Tab[] = [
  {
    id: 'overview',
    name: copy['console.tabs.overview.name'],
    holds: '',
    listLabel: copy['console.tabs.overview.list_label'],
    detailLabel: copy['console.tabs.overview.detail_label'],
  },
  {
    id: 'business',
    name: copy['console.tabs.business.name'],
    holds: copy['console.tabs.business.holds'],
    listLabel: copy['console.tabs.business.list_label'],
    detailLabel: copy['console.tabs.business.detail_label'],
  },
  {
    id: 'knowledge-base',
    name: copy['console.tabs.knowledge-base.name'],
    holds: copy['console.tabs.knowledge-base.holds'],
    listLabel: copy['console.tabs.knowledge-base.list_label'],
    detailLabel: copy['console.tabs.knowledge-base.detail_label'],
  },
  {
    id: 'courses',
    name: copy['console.tabs.courses.name'],
    holds: copy['console.tabs.courses.holds'],
    listLabel: copy['console.tabs.courses.list_label'],
    detailLabel: copy['console.tabs.courses.detail_label'],
  },
  {
    id: 'persona-and-voice',
    name: copy['console.tabs.persona-and-voice.name'],
    holds: copy['console.tabs.persona-and-voice.holds'],
    listLabel: copy['console.tabs.persona-and-voice.list_label'],
    detailLabel: copy['console.tabs.persona-and-voice.detail_label'],
  },
  {
    id: 'markets-and-safety',
    name: copy['console.tabs.markets-and-safety.name'],
    holds: copy['console.tabs.markets-and-safety.holds'],
    listLabel: copy['console.tabs.markets-and-safety.list_label'],
    detailLabel: copy['console.tabs.markets-and-safety.detail_label'],
  },
  {
    id: 'vendors-and-processors',
    name: copy['console.tabs.vendors-and-processors.name'],
    holds: copy['console.tabs.vendors-and-processors.holds'],
    listLabel: copy['console.tabs.vendors-and-processors.list_label'],
    detailLabel: copy['console.tabs.vendors-and-processors.detail_label'],
  },
  {
    id: 'sign-in-and-hosts',
    name: copy['console.tabs.sign-in-and-hosts.name'],
    holds: copy['console.tabs.sign-in-and-hosts.holds'],
    listLabel: copy['console.tabs.sign-in-and-hosts.list_label'],
    detailLabel: copy['console.tabs.sign-in-and-hosts.detail_label'],
  },
  {
    id: 'member-requests',
    name: copy['console.tabs.member-requests.name'],
    holds: copy['console.tabs.member-requests.holds'],
    listLabel: copy['console.tabs.member-requests.list_label'],
    detailLabel: copy['console.tabs.member-requests.detail_label'],
  },
  {
    id: 'revisions',
    name: copy['console.tabs.revisions.name'],
    holds: copy['console.tabs.revisions.holds'],
    listLabel: copy['console.tabs.revisions.list_label'],
    detailLabel: copy['console.tabs.revisions.detail_label'],
  },
];
