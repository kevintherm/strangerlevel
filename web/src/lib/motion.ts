import type { TransitionConfig } from 'svelte/transition';
import { tokens } from '$design';

// Svelte transitions for the app's motion, built from the motion tokens.
// Every one of them stands still when the phone asks for reduced motion.

type Options = { direction: 'in' | 'out' | 'both' };

export const still = () => matchMedia('(prefers-reduced-motion: reduce)').matches;
const none: TransitionConfig = { duration: 0 };

/** A CSS cubic-bezier() token as an easing function, solved by bisection. */
function curve(css: string): (x: number) => number {
  const [x1 = 0, y1 = 0, x2 = 1, y2 = 1] = (css.match(/-?[\d.]+/g) ?? []).map(Number);
  const at = (t: number, p1: number, p2: number) => 3 * p1 * t * (1 - t) ** 2 + 3 * p2 * t ** 2 * (1 - t) + t ** 3;

  return (x) => {
    if (x <= 0 || x >= 1) return x <= 0 ? 0 : 1;
    let lo = 0;
    let hi = 1;
    let t = x;
    for (let i = 0; i < 20; i++) {
      t = (lo + hi) / 2;
      if (at(t, x1, x2) < x) lo = t;
      else hi = t;
    }
    return at(t, y1, y2);
  };
}

const ease = {
  standard: curve(tokens.easing.standard),
  emphasized: curve(tokens.easing.emphasized),
  exit: curve(tokens.easing.exit),
  spring: curve(tokens.easing.spring),
};

/** Floating glass slides in from its edge: sheets and the composer up, the header down. */
export function glide(_: Element, from: 'up' | 'down' | undefined, { direction }: Options): TransitionConfig {
  if (!from || still()) return none;
  const out = direction === 'out';
  const sign = from === 'up' ? 1 : -1;
  return {
    duration: out ? tokens.duration.base : tokens.duration.slow,
    easing: out ? ease.exit : ease.emphasized,
    css: (t, u) => `transform: translateY(${sign * u * 110}%); opacity: ${Math.min(1, t * 2)}`,
  };
}

/** A plain fade: scrims and whole screens. */
export function dim(_?: Element): TransitionConfig {
  if (still()) return none;
  return { duration: tokens.duration.base, easing: ease.standard, css: (t) => `opacity: ${t}` };
}

/** Rises a little into place: messages, cards, hints. origin is where it grows from. */
export function rise(_: Element, origin?: string): TransitionConfig {
  if (still()) return none;
  const at = typeof origin === 'string' ? origin : 'center bottom';
  return {
    duration: tokens.duration.base,
    easing: ease.emphasized,
    css: (t, u) => `opacity: ${t}; transform: translateY(${u * 8}px) scale(${0.96 + 0.04 * t}); transform-origin: ${at}`,
  };
}

/** Pops out of a point with a little overshoot: the reaction picker and badge. */
export function pop(_: Element, origin?: string, { direction }: Options = { direction: 'in' }): TransitionConfig {
  if (still()) return none;
  const at = typeof origin === 'string' ? origin : 'center';
  const out = direction === 'out';
  return {
    duration: out ? tokens.duration.fast : tokens.duration.slow,
    easing: out ? ease.exit : ease.spring,
    css: (t) => `opacity: ${Math.min(1, t * 2)}; transform: scale(${0.4 + 0.6 * t}); transform-origin: ${at}`,
  };
}

/** Opens downward, pushing what's below: the level bar after a milestone. */
export function unfold(node: Element, _?: unknown, { direction }: Options = { direction: 'in' }): TransitionConfig {
  if (still()) return none;
  const height = (node as HTMLElement).offsetHeight;
  const out = direction === 'out';
  return {
    duration: tokens.duration.slow,
    easing: out ? ease.exit : ease.emphasized,
    css: (t) => `overflow: hidden; height: ${t * height}px; opacity: ${t}`,
  };
}
