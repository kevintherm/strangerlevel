import { tokens } from '$design';
import type { Item } from '$lib/chat/items';
import { still } from '$lib/motion';
import { answers, type AnswerQuote } from '$lib/ngobrol/answers.svelte';

export type Quotable = Extract<Item, { kind: 'msg' | 'voice' }> | AnswerQuote;

/** The message or Ngobrol answer a reply quotes, from this phone's own copy. */
export const quoted = (items: Item[], seq: number): Quotable | undefined =>
  seq < 0 ? answers.get(seq) : items.find((i): i is Extract<Item, { kind: 'msg' | 'voice' }> => i.kind !== 'level' && i.seq === seq);

/**
 * Swipe to reply. The server only ever learns the quoted message's number:
 * each phone draws the quote from its own copy, so encrypted text stays so.
 */
class Reply {
  /** The seq of the message being replied to, 0 when none is. */
  to = $state(0);
  /** The seq lit up after tapping a quote of it, 0 when none is. */
  flash = $state(0);
  #timer: ReturnType<typeof setTimeout> | undefined;

  start(seq: number) {
    if (!seq) return;
    this.to = seq;
    document.getElementById('chat-input')?.focus();
  }

  /** The reply for the message being sent now, which ends it. */
  take() {
    const re = this.to || undefined;
    this.to = 0;
    return re;
  }

  /** Scrolls to the quoted message and lights it up. */
  show(seq: number) {
    const message = document.querySelector(`[data-seq="${seq}"]`);
    if (!message) return;
    message.scrollIntoView({ block: 'center', behavior: still() ? 'auto' : 'smooth' });
    this.flash = seq;
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => (this.flash = 0), tokens.duration.flash);
  }

  clear() {
    this.to = this.flash = 0;
  }
}

export const reply = new Reply();
