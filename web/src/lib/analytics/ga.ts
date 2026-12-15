/**
 * Google Analytics 4, loaded only after a yes on the consent banner
 * (AGENTS.md §2, "Analytics"). Nothing here sends message text, names,
 * device IDs or the Google account: callers pass fixed words and numbers.
 */

type Gtag = (...args: unknown[]) => void;
type Window = typeof window & { dataLayer?: unknown[]; gtag?: Gtag } & Record<string, unknown>;

const w = window as Window;
let loaded = '';

export type Params = Record<string, string | number | boolean>;

export function start(id: string) {
  w[`ga-disable-${id}`] = false;
  if (loaded === id) return;
  loaded = id;
  w.dataLayer = w.dataLayer ?? [];
  // gtag reads the arguments object itself, not an array: keep it a function.
  w.gtag = function gtag() {
    // eslint-disable-next-line prefer-rest-params
    w.dataLayer!.push(arguments);
  };
  w.gtag('consent', 'default', {
    analytics_storage: 'granted',
    ad_storage: 'denied',
    ad_user_data: 'denied',
    ad_personalization: 'denied',
  });
  w.gtag('js', new Date());
  w.gtag('config', id, {
    send_page_view: false,
    allow_google_signals: false,
    allow_ad_personalization_signals: false,
  });
  const script = document.createElement('script');
  script.async = true;
  script.src = `https://www.googletagmanager.com/gtag/js?id=${encodeURIComponent(id)}`;
  document.head.append(script);
}

/** Stops sending and removes the cookies GA set on this site. */
export function stop(id: string) {
  w[`ga-disable-${id}`] = true;
  const host = location.hostname;
  const parent = host.split('.').slice(-2).join('.');
  for (const part of document.cookie.split(';')) {
    const name = (part.split('=')[0] ?? '').trim();
    if (name !== '_ga' && !name.startsWith('_ga_')) continue;
    for (const domain of ['', `; domain=${host}`, `; domain=.${parent}`]) {
      document.cookie = `${name}=; max-age=0; path=/${domain}`;
    }
  }
}

export function send(name: string, params: Params = {}) {
  if (loaded && !w[`ga-disable-${loaded}`]) w.gtag?.('event', name, params);
}

export function set(props: Params) {
  if (loaded) w.gtag?.('set', 'user_properties', props);
}
