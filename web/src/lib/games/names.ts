import type { GameKind } from '$lib/realtime/protocol';
import type { IconName } from '$lib/components/Icon.svelte';

/** Game names stay English in both languages (AGENTS.md §2). */
export const gameNames: Record<GameKind, string> = { doodle: 'Doodle Duel', chain: 'Word Chain' };
export const gameIcons: Record<GameKind, IconName> = { doodle: 'brush', chain: 'chain' };
export const kinds: GameKind[] = ['doodle', 'chain'];

/** "3 – 2", mine first. */
export const tally = (p: { me: number; them: number } | undefined) => `${p?.me ?? 0} – ${p?.them ?? 0}`;
