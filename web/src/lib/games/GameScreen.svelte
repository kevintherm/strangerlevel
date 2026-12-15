<script lang="ts">
  import { untrack } from 'svelte';
  import { tokens } from '$design';
  import { call } from '$lib/call/call.svelte';
  import { talking } from '$lib/chat/talk.svelte';
  import { dim } from '$lib/motion';
  import Bubble from './Bubble.svelte';
  import Chain from './Chain.svelte';
  import ChainIntro from './ChainIntro.svelte';
  import Doodle from './Doodle.svelte';
  import Four from './Four.svelte';
  import GameBar from './GameBar.svelte';
  import GameDock from './GameDock.svelte';
  import GameVoiceAsk from './GameVoiceAsk.svelte';
  import { games } from './games.svelte';
  import MiniChat from './MiniChat.svelte';
  import { gameNames } from './names';
  import Players from './Players.svelte';
  import Quiz from './Quiz.svelte';
  import Result from './Result.svelte';
  import Versus from './Versus.svelte';
  import Wordle from './Wordle.svelte';

  // A game, full screen over the chat: versus, the game, the result.
  let ink = $state(0);
  let bottom = $state(0);
  let actions = $state(0);
  let chainHelp = $state(false);
  let chatOpen = $state(false);
  let unread = $state(0);
  let preview = $state('');
  let seenKey = untrack(() => talking.now.items.at(-1)?.key ?? '');

  const phase = $derived(games.view.phase);
  const wordle = $derived(games.view.kind === 'wordle');
  const introKey = 'sl.chain.intro';

  $effect(() => {
    const last = talking.now.items.at(-1);
    if (!last || last.kind !== 'msg' || last.key === seenKey) return;
    seenKey = last.key;
    if (last.from === 'them' && wordle && !chatOpen) {
      unread++;
      preview = last.text;
    }
  });

  $effect(() => {
    if (games.view.kind === 'chain' && (phase === 'versus' || phase === 'play')) {
      try {
        if (localStorage.getItem(introKey) !== '1') chainHelp = true;
      } catch {
        // storage disabled
      }
    } else if (games.view.kind !== 'chain') {
      chainHelp = false;
    }
  });

  function closeHelp() {
    chainHelp = false;
    try {
      localStorage.setItem(introKey, '1');
    } catch {
      // storage disabled
    }
  }

  // The chat under the game can't be reached until the game is put away.
  function cover(node: HTMLElement) {
    const under = [...(node.parentElement?.children ?? [])].filter((el): el is HTMLElement => el !== node && el instanceof HTMLElement);
    const hide = (on: boolean) =>
      under.forEach((el) => {
        el.inert = on;
        if (on) el.setAttribute('aria-hidden', 'true');
        else el.removeAttribute('aria-hidden');
      });
    hide(true);
    return () => hide(false);
  }
  const board = $derived(phase === 'play' || phase === 'pause');
</script>

<div class="screen" {@attach cover} role="region" aria-label={gameNames[games.view.kind ?? 'doodle']} transition:dim style:--dock="{phase === 'over' ? actions + tokens.spacing.m : bottom}px">
  {#if phase === 'versus'}
    <Versus />
  {:else if phase === 'over'}
    <Result bind:height={actions} />
  {:else if board}
    <GameBar
      onhelp={() => (chainHelp = true)}
      onchat={() => {
        chatOpen = !chatOpen;
        if (chatOpen) unread = 0;
      }}
      {chatOpen}
      {unread}
    />
    <div class="board" class:wordle>
      {#if !wordle}<Players />{/if}
      {#if games.view.kind === 'chain'}<Chain />{:else if games.view.kind === 'quiz'}<Quiz />{:else if games.view.kind === 'four'}<Four />{:else if wordle}<Wordle muted={chatOpen} />{:else}<Doodle {ink} />{/if}
    </div>
    {#if !wordle}<GameDock bind:ink bind:height={bottom} />{/if}
    {#if wordle}
      <MiniChat
        open={chatOpen}
        {unread}
        {preview}
        onopen={() => {
          chatOpen = true;
          unread = 0;
        }}
        onmin={() => (chatOpen = false)}
      />
    {/if}
  {/if}
  {#if chainHelp}<ChainIntro onclose={closeHelp} />{/if}
  {#if board && call.ringing && call.audioOnly && call.view.by === 'them'}<GameVoiceAsk />{/if}
  {#if !wordle}<Bubble />{/if}
</div>

<style>
  .screen {
    position: absolute;
    inset: 0;
    overflow: hidden;
    background: var(--color-bg);
    z-index: var(--layer-overlay);
  }

  /* Under the top bar (a 44px row in a glass panel), over the dock. */
  .board {
    position: absolute;
    top: calc(var(--spacing-s) + var(--size-touch) + 2 * var(--layout-glass-pad) + var(--spacing-xs));
    left: var(--spacing-m);
    right: var(--spacing-m);
    bottom: calc(var(--dock) + var(--spacing-l));
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    overflow-y: auto;
    scrollbar-width: none;
  }

  .board > :global(*) {
    flex-shrink: 0;
  }

  .board.wordle {
    bottom: var(--spacing-s);
  }
</style>
