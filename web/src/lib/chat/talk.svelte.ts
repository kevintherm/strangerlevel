import type { Emoji } from '$lib/reactions/reactions.svelte';
import type { VoiceNote } from '$lib/voice/pack';
import { chat } from './chat.svelte';
import type { Item } from './items';
import { score, type Score } from './score.svelte';

/** A conversation the chat's parts can show: the stranger chat or a contact's. */
export interface Talk {
  readonly items: Item[];
  readonly score: Score;
  say(text: string): void;
  sayVoice(note: VoiceNote): void;
  retry(key: string): void;
  react(seq: number, emoji: Emoji | undefined): void;
}

const stranger: Talk = {
  get items() {
    return chat.items;
  },
  score,
  say: (text) => chat.say(text),
  sayVoice: (note) => chat.sayVoice(note),
  retry: (key) => chat.retry(key),
  react: (seq, emoji) => chat.react(seq, emoji),
};

/**
 * The conversation on screen. Messages, the composer, reactions and replies
 * work on it, so a contact's chat reuses all of them. Only one shows at a
 * time: a contact's chat opens from home, never during a stranger's.
 */
class Talking {
  now = $state<Talk>(stranger);

  show(talk: Talk) {
    this.now = talk;
  }

  /** Back to the stranger chat. */
  reset() {
    this.now = stranger;
  }
}

export const talking = new Talking();
