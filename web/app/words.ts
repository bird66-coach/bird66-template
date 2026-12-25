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
  passkey_refused: copy['passkey.refused'],
  passkey_cancelled: copy['passkey.cancelled'],
  passkey_exists: copy['passkey.already'],
  passkey_failed: copy['passkey.not_added'],
  passkey_stale: copy['passkey.stale'],
  passkey_full: copy['passkey.full'],
  not_ready: copy['app.unreachable'],
  unavailable: copy['app.unreachable'],
};

// wordsFor is what the page says of a call that failed.
export function wordsFor(err: unknown): string {
  return (err instanceof Refused && words[err.code]) || copy['sign_in.failed'];
}
