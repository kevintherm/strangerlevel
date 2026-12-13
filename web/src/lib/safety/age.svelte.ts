const key = 'adult';

/**
 * The one-tap 18+ check (AGENTS.md §2, "Safety and law"). It is asked once
 * per device, before the first match.
 */
class Age {
  agreed = $state(typeof localStorage !== 'undefined' && localStorage.getItem(key) === 'yes');

  agree = () => {
    this.agreed = true;
    localStorage.setItem(key, 'yes');
  };
}

export const age = new Age();
