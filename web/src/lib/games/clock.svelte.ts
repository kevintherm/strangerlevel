import { games } from './games.svelte';

/** Seconds left in the game's current phase, ticking while something shows it. */
export function secondsLeft() {
  let now = $state(Date.now());
  $effect(() => {
    const timer = setInterval(() => (now = Date.now()), 250);
    return () => clearInterval(timer);
  });

  return {
    get left() {
      return Math.max(0, Math.ceil((games.until - now) / 1000));
    },
    get ms() {
      return Math.max(0, games.until - now);
    },
  };
}

/** m:ss */
export const clock = (s: number) => `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
