import type { Key } from '$lib/i18n/i18n.svelte';
import { isEmoji, isQuick, type Emoji } from './reactions.svelte';

/** One emoji in the sheet: the emoji, its English and Indonesian names, search words. */
export type Entry = [Emoji, string, string, string];
export type Tab = 'smileys' | 'nature' | 'food' | 'activities' | 'travel' | 'objects' | 'symbols';

/** Each tab's name, in the sheet's order. */
export const tabNames: Record<Tab, Key> = {
  smileys: 'emojiSmileys',
  nature: 'emojiNature',
  food: 'emojiFood',
  activities: 'emojiActivities',
  travel: 'emojiTravel',
  objects: 'emojiObjects',
  symbols: 'emojiSymbols',
};

let loading: Promise<[Tab, Entry[]][]> | undefined;

/** Every emoji by tab. Loaded on first use, so the app itself stays small. */
export function load() {
  loading ??= import('virtual:emoji').then((m) => m.default as [Tab, Entry[]][]);
  loading.catch(() => (loading = undefined));
  return loading;
}

/** Whether every word of query starts a word of entry's names, in either language. */
export function matches(entry: Entry, query: string) {
  const words = query.toLowerCase().split(/\s+/).filter(Boolean);
  const hay = ` ${entry[1]} ${entry[2]} ${entry[3]}`.toLowerCase().replace(/[-:,()]/g, ' ');
  return words.every((w) => hay.includes(` ${w}`));
}

const key = 'emoji-recent';
const keep = 8;

/** The last emoji picked from the sheet, newest first, kept on the phone. */
class Recent {
  list = $state<Emoji[]>(read());

  add(emoji: Emoji) {
    if (isQuick(emoji)) return;
    this.list = [emoji, ...this.list.filter((e) => e !== emoji)].slice(0, keep);
    try {
      localStorage.setItem(key, JSON.stringify(this.list));
    } catch {
      // Private mode or full storage: remembered until the tab closes.
    }
  }
}

function read(): Emoji[] {
  try {
    const list: unknown = JSON.parse(localStorage.getItem(key) ?? '[]');
    return Array.isArray(list) ? list.filter((e): e is Emoji => typeof e === 'string' && isEmoji(e)).slice(0, keep) : [];
  } catch {
    return [];
  }
}

export const recent = new Recent();
