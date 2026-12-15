import { i18n } from '$lib/i18n/i18n.svelte';
import type { GameKind, Named } from '$lib/realtime/protocol';
import type { IconName } from '$lib/components/Icon.svelte';

/** Game names stay English in both languages (AGENTS.md §2). */
export const gameNames: Record<GameKind, string> = {
  doodle: 'Doodle Duel',
  chain: 'Word Chain',
  quiz: 'Quiz Duel',
  four: 'Four in a Row',
  wordle: 'Wordle Duel',
  same: 'Same Question',
  thisor: 'This or That',
  truths: 'Two Truths and a Lie',
  rate: 'Rate It',
};
export const gameIcons: Record<GameKind, IconName> = {
  doodle: 'brush',
  chain: 'chain',
  quiz: 'quiz',
  four: 'four',
  wordle: 'wordle',
  same: 'same',
  thisor: 'thisor',
  truths: 'truths',
  rate: 'rate',
};
export const gameAbout = {
  doodle: 'gameDoodleAbout',
  chain: 'gameChainAbout',
  quiz: 'gameQuizAbout',
  four: 'gameFourAbout',
  wordle: 'gameWordleAbout',
  same: 'gameSameAbout',
  thisor: 'gameThisOrAbout',
  truths: 'gameTruthsAbout',
  rate: 'gameRateAbout',
} as const satisfies Record<GameKind, string>;
/** Adu: real-time 1v1 on the game screen. Ngobrol: a card in the chat. */
export const kinds: GameKind[] = ['doodle', 'chain', 'quiz', 'four', 'wordle'];
export const talkKinds: GameKind[] = ['same', 'thisor', 'truths', 'rate'];

/** "3 – 2", mine first. */
export const tally = (p: { me: number; them: number } | undefined) => `${p?.me ?? 0} – ${p?.them ?? 0}`;

/** Game text in the app's language. */
export const named = (n: Named | undefined) => n?.[i18n.lang] ?? '';
