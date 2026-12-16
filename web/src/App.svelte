<script lang="ts">
  import { chat } from '$lib/chat/chat.svelte';
  import { nav } from '$lib/contacts/nav.svelte';
  import { socket } from '$lib/realtime/socket.svelte';
  import { consent } from '$lib/analytics/consent.svelte';
  import { view } from '$lib/analytics/screen';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import Chat from './screens/Chat.svelte';
  import ContactChat from './screens/ContactChat.svelte';
  import Contacts from './screens/Contacts.svelte';
  import Home from './screens/Home.svelte';
  import Privacy from './screens/Privacy.svelte';
  import Replaced from './screens/Replaced.svelte';
  import Searching from './screens/Searching.svelte';

  const screen = $derived(
    socket.status === 'replaced'
      ? 'replaced'
      : chat.phase === 'searching'
        ? 'searching'
        : chat.phase === 'chat' || chat.phase === 'ended'
          ? 'chat'
          : nav.page === 'contact' && nav.contact
            ? 'contact_chat'
            : nav.page === 'contacts'
              ? 'contacts'
              : nav.page === 'privacy'
                ? 'privacy'
                : 'home',
  );

  // One page view per screen, once the person said yes.
  $effect(() => {
    if (consent.answer === 'yes' && consent.id) view(screen, i18n.lang);
  });
</script>

{#if socket.status === 'replaced'}
  <Replaced />
{:else if chat.phase === 'searching'}
  <Searching />
{:else if chat.phase === 'chat' || chat.phase === 'ended'}
  <Chat />
{:else if nav.page === 'contact' && nav.contact}
  {#key nav.contact}<ContactChat />{/key}
{:else if nav.page === 'contacts'}
  <Contacts />
{:else if nav.page === 'privacy'}
  <Privacy />
{:else}
  <Home />
{/if}
