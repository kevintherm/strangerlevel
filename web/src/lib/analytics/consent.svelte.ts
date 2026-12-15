import * as ga from './ga';

const key = 'analytics';

/**
 * Whether this phone said yes to Google Analytics (AGENTS.md §2,
 * "Analytics"). The server says whether GA is set up at all (`/online`'s
 * `ga`); without it there's no banner and nothing loads.
 */
class Consent {
  id = $state('');
  answer = $state<'' | 'yes' | 'no'>(read());
  sheet = $state(false);
  room = $state(0); // the banner's height, kept free under home's page

  /** The banner shows until this phone answers. */
  get asking() {
    return !!this.id && this.answer === '';
  }

  setup(id: string) {
    this.id = id;
    if (id && this.answer === 'yes') ga.start(id);
  }

  choose(yes: boolean) {
    this.answer = yes ? 'yes' : 'no';
    try {
      localStorage.setItem(key, this.answer);
    } catch {
      // Private mode: the answer lasts this visit.
    }
    if (!this.id) return;
    if (yes) ga.start(this.id);
    else ga.stop(this.id);
  }
}

function read(): '' | 'yes' | 'no' {
  try {
    const v = localStorage.getItem(key);
    return v === 'yes' || v === 'no' ? v : '';
  } catch {
    return '';
  }
}

export const consent = new Consent();
