/** The six quick reactions, in the picker's order, with their label keys. */
export const emojis = [
  ['❤️', 'emojiLove'],
  ['😂', 'emojiLaugh'],
  ['😮', 'emojiWow'],
  ['😢', 'emojiSad'],
  ['🔥', 'emojiFire'],
  ['👍', 'emojiLike'],
] as const;

/** One emoji: a quick reaction, or any other from the "+" sheet. */
export type Emoji = string;
export type Pair = { me?: Emoji; them?: Emoji };

// Matches exactly one emoji. Older browsers lack the v flag: they fall back
// to one grapheme that is a pictograph, a flag or a keycap.
let rgi: RegExp | undefined;
try {
  rgi = new RegExp('^\\p{RGI_Emoji}$', 'v');
} catch {
  rgi = undefined;
}
const graphemes = new Intl.Segmenter();
const pictograph = /\p{Extended_Pictographic}|\p{Regional_Indicator}|⃣/u;

/** Whether s is a single emoji, the only thing a reaction may be. */
export function isEmoji(s: string | null | undefined): s is Emoji {
  if (!s || s.length > 32) return false;
  if (rgi) return rgi.test(s);
  return [...graphemes.segment(s)].length === 1 && pictograph.test(s);
}

export const isQuick = (s: Emoji) => emojis.some(([e]) => e === s);

/** Each message's reactions by seq, as the server last told, and what's open. */
class Reactions {
  #by = $state<Record<number, Pair>>({});
  /** The seq whose picker is open, 0 when none is. */
  open = $state(0);
  /** The seq whose "+" sheet of every emoji is open, 0 when none is. */
  all = $state(0);

  of(seq: number): Pair {
    return this.#by[seq] ?? {};
  }

  set(seq: number, from: 'me' | 'them', emoji: Emoji | undefined) {
    this.#by[seq] = { ...this.#by[seq], [from]: emoji };
  }

  /** Swaps the picker for the sheet of every emoji. */
  more(seq: number) {
    this.open = 0;
    this.all = seq;
  }

  clear() {
    this.#by = {};
    this.open = 0;
    this.all = 0;
  }
}

export const reactions = new Reactions();
