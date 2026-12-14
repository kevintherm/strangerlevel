<script lang="ts">
  import { chat } from '$lib/chat/chat.svelte';
  import { nav } from '$lib/contacts/nav.svelte';
  import { socket } from '$lib/realtime/socket.svelte';
  import Chat from './screens/Chat.svelte';
  import ContactChat from './screens/ContactChat.svelte';
  import Contacts from './screens/Contacts.svelte';
  import Home from './screens/Home.svelte';
  import Replaced from './screens/Replaced.svelte';
  import Searching from './screens/Searching.svelte';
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
{:else}
  <Home />
{/if}
