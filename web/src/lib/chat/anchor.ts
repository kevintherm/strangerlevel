import { talking } from './talk.svelte';

/** The key of the last chat item at or before message seq, like the contacts card. */
export function anchor(seq: number) {
  const items = talking.now.items;
  const newer = items.findIndex((i) => i.kind !== 'level' && (i.seq === 0 || i.seq > seq));
  return items[(newer === -1 ? items.length : newer) - 1]?.key ?? '';
}
