<script lang="ts">
  import { tokens } from '$design';
  import { chat } from '$lib/chat/chat.svelte';
  import { games } from './games.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';

  // Their newest chat message pops over the game for a few seconds, so the
  // chat goes on while you play (or over a video call, with its own label).
  let { label }: { label?: string } = $props();

  let shown = $state<{ key: string; text: string } | null>(null);
  let seen = chat.items.at(-1)?.key ?? '';

  $effect(() => {
    const last = chat.items.at(-1);
    if (!last || last.key === seen || last.kind === 'level' || last.from !== 'them') return;
    seen = last.key;
    // A missed guess is already on the board.
    const said = last.kind === 'msg' ? last.text.trim().toLowerCase() : '';
    if (said && games.view.guesses?.some((g) => g.text.toLowerCase() === said)) return;
    shown = { key: last.key, text: last.kind === 'msg' ? last.text : i18n.t('gameVoiceNote') };
    const timer = setTimeout(() => (shown = null), tokens.duration.milestone);
    return () => clearTimeout(timer);
  });
</script>

{#if shown}
  {#key shown.key}
    <div class="bubble" role="status" transition:rise={'left bottom'}>
      <span>{label ?? i18n.t('gameThem')}</span>
      <p>{shown.text}</p>
    </div>
  {/key}
{/if}

<style>
  .bubble {
    position: absolute;
    left: var(--spacing-m);
    bottom: calc(var(--dock, 0px) + var(--spacing-l));
    max-width: 70%;
    padding: var(--spacing-xs) var(--spacing-m) var(--spacing-s);
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-bubble) var(--radius-xs);
    background: var(--color-surface2);
    box-shadow: var(--glass-shadow);
    z-index: var(--layer-sticky);
  }

  span {
    color: var(--color-muted);
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
  }

  p {
    font-size: var(--text-m);
    overflow-wrap: anywhere;
  }
</style>
