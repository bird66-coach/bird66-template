import type { Registered } from './api';

// What the flow that makes the GitHub App holds between GitHub's page and this one: the two
// values GitHub sent the browser back with, and then the App with its key. They are held in
// memory only, never in the browser's storage, and here rather than in a component, so that
// signing in again or looking at another tab does not lose them. A reload does.
export const connection = $state<{
  returned: { code: string; state: string } | null;
  finishing: boolean;
  problem: string;
  made: Registered | null;
}>({ returned: null, finishing: false, problem: '', made: null });

// takeReturn reads what GitHub's page put in the address and takes it out of the address and
// the history before anything else runs. The flow goes on in the Revisions tab.
export function takeReturn() {
  const query = new URLSearchParams(location.search);
  const code = query.get('code');
  const state = query.get('state');
  if (code === null && state === null) {
    return;
  }
  history.replaceState(null, '', location.pathname + '#revisions');
  if (code && state) {
    connection.returned = { code, state };
  }
}

// forget lets go of all of it, when the operator signs out.
export function forget() {
  connection.returned = null;
  connection.problem = '';
  connection.made = null;
}
