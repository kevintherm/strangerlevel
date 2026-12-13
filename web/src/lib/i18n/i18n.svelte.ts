import en from './en.json';
import id from './id.json';

export type Lang = 'id' | 'en';
export type Key = keyof typeof id;

const dictionaries: Record<Lang, Record<Key, string>> = { id, en };

/**
 * The person's own pick from the language button wins. Otherwise the phone's
 * languages decide, in its order of preference: the first one we have.
 * English when it has neither.
 */
function initial(): Lang {
  const stored = typeof localStorage === 'undefined' ? null : localStorage.getItem('lang');
  if (stored === 'id' || stored === 'en') return stored;
  const languages = typeof navigator === 'undefined' ? [] : navigator.languages;
  for (const language of languages) {
    const code = language.toLowerCase().slice(0, 2);
    if (code === 'id' || code === 'en') return code;
  }
  return 'en';
}

class I18n {
  lang = $state<Lang>(initial());

  /** The string for key in the current language, with {name} placeholders filled. */
  t = (key: Key, values: Record<string, string | number> = {}) =>
    dictionaries[this.lang][key].replace(/\{(\w+)\}/g, (_, name: string) =>
      name in values ? String(values[name]) : `{${name}}`,
    );

  toggle = () => {
    this.lang = this.lang === 'id' ? 'en' : 'id';
    localStorage.setItem('lang', this.lang);
    document.documentElement.lang = this.lang;
  };
}

export const i18n = new I18n();
