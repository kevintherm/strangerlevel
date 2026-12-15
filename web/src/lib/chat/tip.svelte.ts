import { tokens } from '$design';

export type TipName = '' | 'mic' | 'game' | 'save' | 'hold' | 'offline' | 'photo';

/** A short hint over the composer: a locked choice says when it opens. */
class Tip {
  now = $state<TipName>('');
  #timer: ReturnType<typeof setTimeout> | undefined;

  show(which: TipName) {
    this.now = which;
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => (this.now = ''), tokens.duration.hint);
  }

  clear() {
    clearTimeout(this.#timer);
    this.now = '';
  }
}

export const tip = new Tip();
