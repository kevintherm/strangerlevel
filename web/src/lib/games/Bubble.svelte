<script lang="ts">
  import { onDestroy, untrack } from 'svelte';
  import { tokens } from '$design';
  import { talking } from '$lib/chat/talk.svelte';
  import { games } from './games.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';

  // The newest chat messages, theirs and yours, pop over the game for a few
  // seconds, so the chat goes on while you play (or over a video call, where
  // theirs get its own label).
  let { label }: { label?: string } = $props();

  type Pop = { key: string; mine: boolean; text: string };
  let shown = $state<Pop[]>([]);
  let seen = untrack(() => talking.now.items.at(-1)?.key ?? '');
  const timers = new Set<ReturnType<typeof setTimeout>>();
  onDestroy(() => timers.forEach(clearTimeout));

  $effect(() => {
    const last = talking.now.items.at(-1);
    if (!last || last.key === seen || (last.kind !== 'msg' && last.kind !== 'voice')) return;
    seen = last.key;
    // A missed guess is already on the board.
    const said = last.kind === 'msg' ? last.text.trim().toLowerCase() : '';
    if (said && games.view.guesses?.some((g) => g.text.toLowerCase() === said)) return;
    const key = last.key;
    shown = [...shown.slice(-2), { key, mine: last.from === 'me', text: last.kind === 'msg' ? last.text : i18n.t('gameVoiceNote') }];
    const timer = setTimeout(() => {
      timers.delete(timer);
      shown = shown.filter((p) => p.key !== key);
    }, tokens.duration.milestone);
    timers.add(timer);
  });
</script>

<div class="pops" role="status">
  {#each shown as pop (pop.key)}
    <div class="bubble" class:mine={pop.mine} transition:rise={pop.mine ? 'right bottom' : 'left bottom'}>
      <span>{pop.mine ? i18n.t('gameYou') : (label ?? i18n.t('gameThem'))}</span>
      <p>{pop.text}</p>
    </div>
  {/each}
</div>

<style>
  .pops {
    position: absolute;
    left: var(--spacing-m);
    right: var(--spacing-m);
    bottom: calc(var(--dock, 0px) + var(--spacing-l));
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--spacing-xs);
    pointer-events: none;
    z-index: var(--layer-sticky);
  }

  .bubble {
    max-width: 70%;
    padding: var(--spacing-xs) var(--spacing-m) var(--spacing-s);
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-bubble) var(--radius-xs);
    background: var(--color-surface2);
    box-shadow: var(--glass-shadow);
  }

  .mine {
    align-self: flex-end;
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-xs) var(--radius-bubble);
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  span {
    color: var(--color-muted);
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
  }

  .mine span {
    color: inherit;
    opacity: 0.75;
  }

  p {
    font-size: var(--text-m);
    overflow-wrap: anywhere;
  }
</style>
