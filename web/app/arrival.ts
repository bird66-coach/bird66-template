// What the address held when the page was opened. The operator's provider sends a person back
// with a code in the address, which works once and is nobody else's to see: it is taken out
// before anything else runs, so that the address bar, the history and a reload hold none.

export type Arrival = { code: string; state: string };

function take(): Arrival | null {
  if (location.pathname !== '/sign-in/return') return null;
  const given = new URLSearchParams(location.search);
  history.replaceState(null, '', '/');
  // An address with no code is how a provider says that the person cancelled.
  return { code: given.get('code') ?? '', state: given.get('state') ?? '' };
}

export const arrival = take();
