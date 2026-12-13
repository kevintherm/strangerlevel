import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import type { Plugin } from 'vite';

const id = 'virtual:emoji';
const resolved = `\0${id}`;
const require = createRequire(import.meta.url);

// Newer emoji show as empty boxes on phones that don't know them yet.
// 14.0 (2021) works on Android 13 and iOS 15.4 and later.
const maxVersion = 14;

// The sheet's tabs, each made of Unicode's groups.
const tabs: Record<string, string[]> = {
  smileys: ['Smileys & Emotion', 'People & Body'],
  nature: ['Animals & Nature'],
  food: ['Food & Drink'],
  activities: ['Activities'],
  travel: ['Travel & Places'],
  objects: ['Objects'],
  symbols: ['Symbols', 'Flags'],
};

type Group = { name: string; emojis: { emoji: string; name: string; emoji_version: string }[] };
type Annotations = Record<string, { default?: string[]; tts?: string[] }>;

const json = (path: string) => JSON.parse(readFileSync(require.resolve(path), 'utf8'));
const annotations = (lang: string): Annotations =>
  json(`cldr-annotations-full/annotations/${lang}/annotations.json`).annotations.annotations;

/** A flag's country, from its two regional indicators, or undefined. */
function country(emoji: string) {
  const points = [...emoji].map((c) => c.codePointAt(0)! - 0x1f1e6);
  if (points.length !== 2 || points.some((p) => p < 0 || p > 25)) return undefined;
  return String.fromCharCode(...points.map((p) => p + 65));
}

/**
 * Every emoji the sheet offers, by tab: [emoji, English name, Indonesian name,
 * search words in both]. Built from Unicode's data at build time, loaded by
 * the phone only when someone opens the sheet.
 */
function build() {
  const groups: Group[] = json('unicode-emoji-json/data-by-group.json');
  const names = { en: annotations('en'), id: annotations('id') };
  const regions = { en: new Intl.DisplayNames(['en'], { type: 'region' }), id: new Intl.DisplayNames(['id'], { type: 'region' }) };

  const entry = (emoji: string, fallback: string) => {
    const find = (lang: 'en' | 'id') => names[lang][emoji] ?? names[lang][emoji.replace(/️/g, '')];
    const code = country(emoji);
    const en = find('en')?.tts?.[0] ?? fallback;
    const ind = find('id')?.tts?.[0] ?? (code ? `bendera ${regions.id.of(code)}` : en);
    const words = new Set([...(find('en')?.default ?? []), ...(find('id')?.default ?? [])]);
    if (code) words.add(`${regions.en.of(code)}`);
    return [emoji, en, ind, [...words].join(' ').toLowerCase()];
  };

  return Object.entries(tabs).map(([tab, from]) => [
    tab,
    groups
      .filter((g) => from.includes(g.name))
      .flatMap((g) => g.emojis)
      .filter((e) => parseFloat(e.emoji_version) <= maxVersion)
      .map((e) => entry(e.emoji, e.name)),
  ]);
}

/** Serves the emoji list as a module of its own, so it stays out of the main bundle. */
export function emojiData(): Plugin {
  return {
    name: 'emoji-data',
    resolveId: (source) => (source === id ? resolved : undefined),
    load: (source) => (source === resolved ? `export default ${JSON.stringify(build())};` : undefined),
  };
}
