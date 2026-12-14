import type { Ink } from '$lib/realtime/protocol';

/** One line of the drawing: its colour, width and points (x, y on a 0–1000 square). */
export type Stroke = { s: number; c: number; w: number; p: number[] };

/** Line widths on the 0–1000 square, by Ink.w. */
export const widths = [8, 16, 32];
export const side = 1000;

/**
 * The Doodle Duel drawing of this round. The drawer's own lines and the
 * pieces that arrive from the server both land here; the canvas redraws from
 * it. Pieces of one stroke share its number and join up.
 */
class Drawing {
  strokes: Stroke[] = [];
  /** Bumps on every change, so the canvas knows to draw. */
  version = $state(0);
  /** Bumps when lines went away (undo, clear, a new round): the canvas starts over. */
  cleared = $state(0);

  add(ink: Ink) {
    if (ink.clear) {
      this.strokes = [];
      this.cleared++;
    } else if (ink.undo) {
      this.strokes = this.strokes.filter((s) => s.s !== ink.s);
      this.cleared++;
    } else if (ink.p?.length) {
      const stroke = this.strokes.find((s) => s.s === ink.s);
      if (stroke) stroke.p.push(...ink.p);
      else this.strokes.push({ s: ink.s, c: ink.c ?? 0, w: ink.w ?? 0, p: [...ink.p] });
    }
    this.version++;
  }

  /** The round's drawing so far, after a reconnect. */
  load(inks: Ink[]) {
    this.strokes = [];
    this.cleared++;
    for (const ink of inks) this.add(ink);
  }

  /** A number no stroke of this round has yet. */
  nextStroke() {
    return this.strokes.reduce((top, s) => Math.max(top, s.s), 0) + 1;
  }

  /** The newest stroke, for undo. */
  last() {
    return this.strokes.at(-1)?.s;
  }

  reset() {
    this.strokes = [];
    this.cleared++;
    this.version++;
  }
}

export const drawing = new Drawing();
