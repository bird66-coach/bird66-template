import { Refused } from './api';
import copy from './copy.json';
import { supported } from '../passkey/passkey';

const words: Record<string, string> = {
  bad_address: copy['sign_in.bad_address'],
  code_wrong: copy['sign_in.code_wrong'],
  code_spent: copy['sign_in.code_spent'],
  code_gone: copy['sign_in.code_gone'],
  too_many_requests: copy['sign_in.too_many'],
  sign_in_closed: supported() ? copy['passkey.email_closed'] : copy['sign_in.closed'],
  sign_up_closed: copy['sign_in.no_sign_up'],
  passkey_refused: copy['passkey.refused'],
  passkey_cancelled: copy['passkey.cancelled'],
  passkey_exists: copy['passkey.already'],
  passkey_failed: copy['passkey.not_added'],
  passkey_stale: copy['passkey.stale'],
  passkey_full: copy['passkey.full'],
  continue_gone: copy['continue.none'],
  provider_refused: copy['provider.refused'],
  provider_closed: copy['provider.refused'],
  provider_taken: copy['provider.taken'],
  not_ready: copy['app.unreachable'],
  unavailable: copy['app.unreachable'],
};

// wordsFor is what the page says of a call that failed. provider is the name of the operator's
// own provider, when people may sign in with it.
export function wordsFor(err: unknown, provider = ''): string {
  const code = err instanceof Refused ? err.code : '';
  if (code === 'provider_unavailable') {
    return provider ? copy['provider.unavailable'].replace('{provider}', () => provider) : copy['provider.refused'];
  }
  if (code === 'sign_in_closed' && provider) {
    return copy['provider.email_closed'].replace('{provider}', () => provider);
  }
  return (err instanceof Refused && words[err.code]) || copy['sign_in.failed'];
}
