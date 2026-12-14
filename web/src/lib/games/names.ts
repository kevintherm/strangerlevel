import { i18n } from '$lib/i18n/i18n.svelte';
import type { GameKind, Named } from '$lib/realtime/protocol';
import type { IconName } from '$lib/components/Icon.svelte';

/** Game names stay English in both languages (AGENTS.md §2). */
export const gameNames: Record<GameKind, string> = {
  doodle: 'Doodle Duel',
  chain: 'Word Chain',
  same: 'Same Question',
  thisor: 'This or That',
  truths: 'Two Truths and a Lie',
};
export const gameIcons: Record<GameKind, IconName> = { doodle: 'brush', chain: 'chain', same: 'same', thisor: 'thisor', truths: 'truths' };
export const gameAbout = {
  doodle: 'gameDoodleAbout',
  chain: 'gameChainAbout',
  same: 'gameSameAbout',
  thisor: 'gameThisOrAbout',
  truths: 'gameTruthsAbout',
} as const satisfies Record<GameKind, string>;
/** Adu: real-time 1v1 on the game screen. Ngobrol: a card in the chat. */
export const kinds: GameKind[] = ['doodle', 'chain'];
export const talkKinds: GameKind[] = ['same', 'thisor', 'truths'];

/** "3 – 2", mine first. */
export const tally = (p: { me: number; them: number } | undefined) => `${p?.me ?? 0} – ${p?.them ?? 0}`;

/** Game text in the app's language. */
export const named = (n: Named | undefined) => n?.[i18n.lang] ?? '';
