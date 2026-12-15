import { tokens } from '$design';
import { minVoiceMs } from '$lib/realtime/protocol';
import { recorder } from '$lib/voice/recorder.svelte';
import { talking } from './talk.svelte';

const clamp = (n: number) => Math.min(1, Math.max(0, n));

/**
 * Hold the composer's button to record a voice note, like WhatsApp: let go to
 * send, slide left to throw it away, slide up to keep recording without
 * holding (then the bin and send buttons finish it).
 */
class Hold {
  /** Recording while the finger is down. */
  held = $state(false);
  /** How far it slid toward cancelling and toward locking, 0 to 1. */
  left = $state(0);
  up = $state(0);

  #id = -1;
  #x = 0;
  #y = 0;
  #at = 0;
  #timer: ReturnType<typeof setTimeout> | undefined;
  #swallow = false;
  #short: () => void = () => {};

  /**
   * A press on the button. With text in the field it records only once held
   * for `duration.hold`; a shorter press is the send it always was.
   */
  press(e: PointerEvent, wait: boolean, short: () => void) {
    if (e.button !== 0 || this.#id !== -1) return;
    this.#id = e.pointerId;
    this.#x = e.clientX;
    this.#y = e.clientY;
    this.#short = short;
    this.#swallow = false;
    addEventListener('pointermove', this.#move);
    addEventListener('pointerup', this.#up);
    addEventListener('pointercancel', this.#up);
    if (wait) this.#timer = setTimeout(this.#begin, tokens.duration.hold);
    else this.#begin();
  }

  /** The click that ends a hold isn't a send or a tap. */
  swallow() {
    return this.#swallow;
  }

  #begin = () => {
    this.#swallow = true;
    this.held = true;
    this.#at = performance.now();
    navigator.vibrate?.(10);
    void recorder.start();
  };

  #move = (e: PointerEvent) => {
    if (e.pointerId !== this.#id) return;
    const dx = e.clientX - this.#x;
    const dy = e.clientY - this.#y;
    if (!this.held) {
      // Moved before the hold began: a scroll or a slip, not a recording.
      if (Math.hypot(dx, dy) > tokens.size.dragSlop) this.#end();
      return;
    }
    this.left = clamp(-dx / tokens.size.slideCancel);
    this.up = clamp(-dy / tokens.size.slideLock);
    if (this.left >= 1) {
      recorder.cancel();
      this.#end();
    } else if (this.up >= 1) {
      navigator.vibrate?.(10);
      this.#end(); // still recording: the bin and send take over
    }
  };

  #up = (e: PointerEvent) => {
    if (e.pointerId !== this.#id) return;
    const held = this.held;
    this.#end();
    if (!held) return;
    if (e.type === 'pointercancel') return recorder.cancel();
    if (recorder.state === 'starting') {
      recorder.drop();
      if (!recorder.waiting) this.#short();
    } else if (recorder.state === 'recording' && performance.now() - this.#at < minVoiceMs) {
      recorder.cancel();
      this.#short();
    } else if (recorder.state === 'recording') {
      void recorder.finish().then((note) => note && talking.now.sayVoice(note));
    }
    // 'full': a minute is up; it waits for send or delete.
  };

  #end() {
    clearTimeout(this.#timer);
    removeEventListener('pointermove', this.#move);
    removeEventListener('pointerup', this.#up);
    removeEventListener('pointercancel', this.#up);
    this.#id = -1;
    this.held = false;
    this.left = this.up = 0;
    // The click that follows this release, if any, comes before any timer.
    setTimeout(() => (this.#swallow = false));
  }
}

export const hold = new Hold();
