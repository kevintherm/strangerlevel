import { tokens } from '$design';
import type { Milestone } from '$lib/realtime/protocol';

/** The room's level and turns, as the server last sent them. */
class Score {
  level = $state(1);
  turns = $state(0);
  start = $state(0);
  next = $state(0);
  /** Set for a few seconds after a milestone, while the bar shows. */
  milestone = $state<Milestone | ''>('');

  #timer: ReturnType<typeof setTimeout> | undefined;

  set(level: number, turns = 0, start = 0, next = 0) {
    this.level = level;
    this.turns = turns;
    this.start = start;
    this.next = next;
  }

  celebrate(milestone: Milestone) {
    this.milestone = milestone;
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => (this.milestone = ''), tokens.duration.milestone);
  }

  reset() {
    this.set(1);
    this.milestone = '';
  }
}

export const score = new Score();
