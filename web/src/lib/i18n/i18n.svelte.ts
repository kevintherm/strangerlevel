import en from './en.json';
import id from './id.json';

export type Lang = 'id' | 'en';
export type Key = keyof typeof id;

const dictionaries: Record<Lang, Record<Key, string>> = { id, en };
const stored = typeof localStorage === 'undefined' ? null : localStorage.getItem('lang');

class I18n {
  lang = $state<Lang>(stored === 'en' ? 'en' : 'id');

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
