/** The six reactions, in the picker's order, with their label keys. */
export const emojis = [
  ['❤️', 'emojiLove'],
  ['😂', 'emojiLaugh'],
  ['😮', 'emojiWow'],
  ['😢', 'emojiSad'],
  ['🔥', 'emojiFire'],
  ['👍', 'emojiLike'],
] as const;

export type Emoji = (typeof emojis)[number][0];
export type Pair = { me?: Emoji; them?: Emoji };

export const isEmoji = (s: string | null | undefined): s is Emoji => emojis.some(([e]) => e === s);

/** Each message's reactions by seq, as the server last told, and the open picker. */
class Reactions {
  #by = $state<Record<number, Pair>>({});
  /** The seq whose picker is open, 0 when none is. */
  open = $state(0);

  of(seq: number): Pair {
    return this.#by[seq] ?? {};
  }

  set(seq: number, from: 'me' | 'them', emoji: Emoji | undefined) {
    this.#by[seq] = { ...this.#by[seq], [from]: emoji };
  }

  clear() {
    this.#by = {};
    this.open = 0;
  }
}

export const reactions = new Reactions();
