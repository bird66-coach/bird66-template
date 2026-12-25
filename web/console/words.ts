import copy from './copy.json';

// What is said for each word the instance answers with about publishing: why it is off, why
// a publish was refused, and why a revision waits, failed, or passed and is not served.
const words: Record<string, string> = {
  github_not_connected: copy['console.publish.word.github_not_connected'],
  build_unknown: copy['console.publish.word.build_unknown'],
  not_read_yet: copy['console.publish.word.not_read_yet'],
  github_unreachable: copy['console.publish.word.github_unreachable'],
  github_refused: copy['console.publish.word.github_refused'],
  revision_checking: copy['console.publish.word.revision_checking'],
  code_checking: copy['console.publish.word.code_checking'],
  code_failed: copy['console.publish.word.code_failed'],
  code_not_deployed: copy['console.publish.word.code_not_deployed'],
  nothing_to_publish: copy['console.publish.word.nothing_to_publish'],
  branch_moved: copy['console.publish.word.branch_moved'],
  rerun_needed: copy['console.publish.word.rerun_needed'],
  overlay_refused: copy['console.publish.word.overlay_refused'],
  market_uncovered: copy['console.publish.word.market_uncovered'],
  profile_refused: copy['console.publish.word.profile_refused'],
  colours_refused: copy['console.publish.word.colours_refused'],
  processor_terms_refused: copy['console.publish.word.processor_terms_refused'],
  snapshot_damaged: copy['console.publish.word.snapshot_damaged'],
  not_landed: copy['console.publish.word.not_landed'],
  not_ready: copy['console.publish.word.not_ready'],
  stopping: copy['console.publish.word.stopping'],
  draft_moved: copy['console.publish.word.draft_moved'],
  checks_unavailable: copy['console.publish.word.checks_unavailable'],
  no_status: copy['console.publish.word.no_status'],
  status_not_ci: copy['console.publish.word.status_not_ci'],
  status_pending: copy['console.publish.word.status_pending'],
  other_build: copy['console.publish.word.other_build'],
  report_missing: copy['console.publish.word.report_missing'],
  report_differs: copy['console.publish.word.report_differs'],
  commit_differs: copy['console.publish.word.commit_differs'],
  checks_failed: copy['console.publish.word.checks_failed'],
  tag_refused: copy['console.publish.word.tag_refused'],
  not_read: copy['console.publish.word.not_read'],
};

export const sentence = (word: string) => words[word] ?? copy['console.publish.word.other'];

// short is as much of an identifier or a hash as a line of the console shows.
export const short = (id: string) => id.slice(0, 12);
