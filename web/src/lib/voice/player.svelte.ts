/**
 * Plays one voice note at a time: starting another pauses the first.
 * Progress comes from the note's own length, since recorded WebM often
 * reports no duration.
 */
class Player {
  key = $state('');
  playing = $state(false);
  /** Milliseconds played of the current note. */
  at = $state(0);

  #audio: HTMLAudioElement | null = null;
  #frame = 0;

  toggle(key: string, url: string) {
    if (this.key === key && this.#audio) {
      if (this.playing) this.#audio.pause();
      else void this.#audio.play();
      return;
    }
    this.stop();
    const audio = new Audio(url);
    this.#audio = audio;
    this.key = key;
    audio.onplay = () => {
      this.playing = true;
      this.#follow();
    };
    audio.onpause = () => (this.playing = false);
    audio.onended = () => this.stop();
    void audio.play().catch(() => this.stop());
  }

  stop() {
    this.#audio?.pause();
    this.#audio = null;
    cancelAnimationFrame(this.#frame);
    this.key = '';
    this.playing = false;
    this.at = 0;
  }

  #follow() {
    cancelAnimationFrame(this.#frame);
    const tick = () => {
      if (!this.#audio || !this.playing) return;
      this.at = this.#audio.currentTime * 1000;
      this.#frame = requestAnimationFrame(tick);
    };
    tick();
  }
}

export const player = new Player();

/** 0:07, 1:00 */
export function clock(ms: number) {
  const s = Math.floor(ms / 1000);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
}
