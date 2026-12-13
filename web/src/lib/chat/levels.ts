import type { IconName } from '$lib/components/Icon.svelte';
import type { Key } from '$lib/i18n/i18n.svelte';

// Display names for server/domain/level. The server decides the level; this
// only says how to show it. Change both together.
const names: Record<number, Key> = { 1: 'level1', 2: 'level2', 3: 'level3', 4: 'level4' };
const unlocks: Record<number, { text: Key; icon: IconName }> = {
  2: { text: 'unlock2', icon: 'mic' },
  3: { text: 'unlock3', icon: 'game' },
  4: { text: 'unlock4', icon: 'video' },
};

export const levelName = (level: number): Key => names[level] ?? 'level1';

/** What reaching level brings, if anything. */
export const unlockAt = (level: number) => unlocks[level];
