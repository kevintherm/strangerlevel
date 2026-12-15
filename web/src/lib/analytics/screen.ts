import { send, set } from './ga';

/** A screen change, sent as a page view: the app is one page, `/`. */
export function view(name: string, lang: string) {
  set({ lang, theme: matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light' });
  send('page_view', { page_title: name, page_location: `${location.origin}/${name}` });
}
