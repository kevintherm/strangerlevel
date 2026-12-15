import '@fontsource-variable/familjen-grotesk';
import 'virtual:design-tokens.css';
import './design/global.css';
import { mount } from 'svelte';
import App from './App.svelte';
import { i18n } from './lib/i18n/i18n.svelte';
import { socket } from './lib/realtime/socket.svelte';
import { consent } from './lib/analytics/consent.svelte';
import { listen } from './lib/analytics/events';

document.documentElement.lang = i18n.lang;

const target = document.getElementById('app')!;
if (location.pathname === '/admin' || location.pathname.startsWith('/admin/')) {
  // The owner's dashboard: its own code, loaded only here, and no socket.
  void import('./screens/Admin.svelte').then(({ default: Admin }) => mount(Admin, { target }));
} else {
  // index.html is a static file, so the device cookie arrives with the first
  // /online response; the socket is refused without it.
  fetch('/online', { cache: 'no-store' })
    .then((r) => r.json())
    .then((body: { ga?: string }) => consent.setup(body.ga ?? ''))
    .catch(() => {})
    .finally(() => socket.connect());
  listen();
  mount(App, { target });
}
