export type Page = 'home' | 'contacts' | 'contact' | 'privacy';
type State = { page?: Page; contact?: number } | null;

/**
 * Which page shows when no stranger chat is on: home, the contacts, one
 * contact's chat, or /privacy. Each is a history entry so Back works cleanly.
 */
class Nav {
  page = $state<Page>('home');
  contact = $state(0);
  /** Set after coming back from Google, signed in. */
  signedNow = $state(false);

  constructor() {
    if (typeof window === 'undefined') return;
    addEventListener('popstate', (e) => this.#apply(e.state as State));
    if (location.pathname === '/privacy') {
      this.page = 'privacy';
    } else {
      this.#apply(history.state as State);
    }
    const back = new URLSearchParams(location.search).get('contacts');
    if (back !== null) {
      history.replaceState({ page: 'home' }, '', '/');
      this.signedNow = back === 'signed';
      this.go('contacts');
    }
  }

  go(page: Page, contact = 0) {
    history.pushState({ page, contact }, '', page === 'privacy' ? '/privacy' : '/');
    this.#apply({ page, contact });
  }

  back() {
    if (history.state?.page && history.state.page !== 'home') {
      history.back();
    } else {
      if (location.pathname !== '/') history.replaceState({ page: 'home' }, '', '/');
      this.#apply(null);
    }
  }

  #apply(state: State) {
    this.page = state?.page ?? (location.pathname === '/privacy' ? 'privacy' : 'home');
    this.contact = state?.contact ?? 0;
  }
}

export const nav = new Nav();
