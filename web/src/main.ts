import '@fontsource-variable/familjen-grotesk';
import 'virtual:design-tokens.css';
import './design/global.css';
import { mount } from 'svelte';
import App from './App.svelte';
import { i18n } from './lib/i18n/i18n.svelte';
import { socket } from './lib/realtime/socket.svelte';

document.documentElement.lang = i18n.lang;
// index.html is a static file, so the device cookie arrives with the first
// /online response; the socket is refused without it.
fetch('/online', { cache: 'no-store' }).finally(() => socket.connect());

export default mount(App, { target: document.getElementById('app')! });
