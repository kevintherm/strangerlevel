import { tokens } from '$design';
import type { Milestone } from '$lib/realtime/protocol';

/** The room's level and turns, as the server last sent them. */
export class Score {
  level = $state(1);
  turns = $state(0);
  start = $state(0);
  next = $state(0);
  /** Set for a few seconds after a milestone. */
  milestone = $state<Milestone | ''>('');
  /** Counts the turns gained in this chat: each one replays the "+1". */
  gain = $state(0);
  /** Set for a few seconds when someone keeps talking alone. */
  solo = $state(false);

  #timer: ReturnType<typeof setTimeout> | undefined;
  #soloTimer: ReturnType<typeof setTimeout> | undefined;
  #streak = 0; // my messages in a row, since they last spoke
  #told = false; // the solo tip shows once per chat

  set(level: number, turns = 0, start = 0, next = 0) {
    this.level = level;
    this.turns = turns;
    this.start = start;
    this.next = next;
  }

  /** A counted turn, from either person: the bar grows with a "+1" and a buzz. */
  earn(level: number, turns = 0, start = 0, next = 0) {
    if (turns > this.turns) {
      this.gain++;
      navigator.vibrate?.(10);
    }
    this.set(level, turns, start, next);
  }

  celebrate(milestone: Milestone) {
    this.milestone = milestone;
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => (this.milestone = ''), tokens.duration.milestone);
  }

  /** One of my messages reached the room. The third in a row explains why XP stopped. */
  said() {
    if (++this.#streak < 3 || this.#told) return;
    this.#told = this.solo = true;
    clearTimeout(this.#soloTimer);
    this.#soloTimer = setTimeout(() => (this.solo = false), tokens.duration.hint);
  }

  /** They spoke: my streak starts over. */
  heard() {
    this.#streak = 0;
  }

  reset() {
    this.set(1);
    this.milestone = '';
    this.gain = 0;
    this.solo = this.#told = false;
    this.#streak = 0;
    clearTimeout(this.#soloTimer);
  }
}

export const score = new Score();
