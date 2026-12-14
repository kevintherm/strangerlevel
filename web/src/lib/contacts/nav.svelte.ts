export type Page = 'home' | 'contacts' | 'contact';
type State = { page?: Page; contact?: number } | null;

/**
 * Which page shows when no stranger chat is on: home, the contacts or one
 * contact's chat. Each is a history entry, so the phone's back button steps
 * back through them instead of leaving the app.
 */
class Nav {
  page = $state<Page>('home');
  contact = $state(0);
  /** Set after coming back from Google, signed in. */
  signedNow = $state(false);

  constructor() {
    if (typeof window === 'undefined') return;
    addEventListener('popstate', (e) => this.#apply(e.state as State));
    // A reload stays on the page it was on.
    this.#apply(history.state as State);
    const back = new URLSearchParams(location.search).get('contacts');
    if (back !== null) {
      history.replaceState({ page: 'home' }, '', '/');
      this.signedNow = back === 'signed';
      this.go('contacts');
    }
  }

  go(page: Page, contact = 0) {
    history.pushState({ page, contact }, '');
    this.#apply({ page, contact });
  }

  back() {
    if (history.state?.page && history.state.page !== 'home') history.back();
    else this.#apply(null);
  }

  #apply(state: State) {
    this.page = state?.page ?? 'home';
    this.contact = state?.contact ?? 0;
  }
}

export const nav = new Nav();
