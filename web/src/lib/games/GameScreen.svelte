<script lang="ts">
  import { tokens } from '$design';
  import { dim } from '$lib/motion';
  import Bubble from './Bubble.svelte';
  import Chain from './Chain.svelte';
  import ChainIntro from './ChainIntro.svelte';
  import Doodle from './Doodle.svelte';
  import Four from './Four.svelte';
  import GameBar from './GameBar.svelte';
  import GameDock from './GameDock.svelte';
  import { games } from './games.svelte';
  import { gameNames } from './names';
  import Players from './Players.svelte';
  import Quiz from './Quiz.svelte';
  import Result from './Result.svelte';
  import Versus from './Versus.svelte';

  // A game, full screen over the chat: versus, the game, the result.
  let ink = $state(0);
  let bottom = $state(0);
  let actions = $state(0);
  let chainHelp = $state(false);

  const phase = $derived(games.view.phase);
  const introKey = 'sl.chain.intro';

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
    <GameBar onhelp={() => (chainHelp = true)} />
    <div class="board">
      <Players />
      {#if games.view.kind === 'chain'}<Chain />{:else if games.view.kind === 'quiz'}<Quiz />{:else if games.view.kind === 'four'}<Four />{:else}<Doodle {ink} />{/if}
    </div>
    <GameDock bind:ink bind:height={bottom} />
  {/if}
  {#if chainHelp}<ChainIntro onclose={closeHelp} />{/if}
  <Bubble />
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
</style>
