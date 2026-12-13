<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { pop } from '$lib/motion';
  import type { Pair } from './reactions.svelte';

  // Both people's reactions, hanging under the bubble's inner corner.
  let { pair, from }: { pair: Pair; from: 'me' | 'them' } = $props();

  const badge = $derived(
    pair.me && pair.me === pair.them ? `${pair.me} 2` : [pair.them, pair.me].filter(Boolean).join(' '),
  );
  const label = $derived(
    [pair.them && i18n.t('reactThem', { emoji: pair.them }), pair.me && i18n.t('reactMe', { emoji: pair.me })]
      .filter(Boolean)
      .join(', '),
  );
</script>

{#key badge}
  {#if badge}
    <span class="badge {from}" role="img" aria-label={label} in:pop|global>{badge}</span>
  {/if}
{/key}

<style>
  .badge {
    position: absolute;
    bottom: calc(var(--spacing-xs) - var(--size-react));
    right: var(--spacing-s);
    height: var(--size-react);
    padding: 0 var(--spacing-xs);
    display: flex;
    align-items: center;
    border-radius: var(--radius-pill);
    background: var(--color-surface);
    border: 2px solid var(--color-bg);
    font-size: var(--text-s);
    line-height: var(--leading-none);
    white-space: nowrap;
  }

  .me {
    right: auto;
    left: var(--spacing-s);
  }
</style>
