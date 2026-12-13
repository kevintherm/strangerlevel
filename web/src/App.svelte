<script lang="ts">
  import { chat } from '$lib/chat/chat.svelte';
  import { socket } from '$lib/realtime/socket.svelte';
  import Chat from './screens/Chat.svelte';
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
{:else}
  <Home />
{/if}
