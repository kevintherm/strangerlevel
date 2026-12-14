<script lang="ts">
  import { talking } from '$lib/chat/talk.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { pop } from '$lib/motion';
  import { emojis, reactions, type Emoji } from './reactions.svelte';

  // The six quick reactions and "+" for every other emoji, floating over the chat. origin is the corner it pops out of.
  let { seq, mine, below, origin }: { seq: number; mine?: Emoji; below: boolean; origin: string } = $props();

  let bar: HTMLElement;

  // Opened from the keyboard: move focus into the picker.
  $effect(() => {
    if (!bar.contains(document.activeElement)) bar.querySelector('button')?.focus();
  });
</script>

<div class="bar" class:below role="toolbar" aria-label={i18n.t('reactions')} bind:this={bar} transition:pop={origin}>
  {#each emojis as [emoji, label] (emoji)}
    <button
      type="button"
      class:on={mine === emoji}
      aria-label={i18n.t(label)}
      aria-pressed={mine === emoji}
      onclick={() => talking.now.react(seq, mine === emoji ? undefined : emoji)}>{emoji}</button
    >
  {/each}
  <button type="button" class="more" aria-label={i18n.t('emojiAll')} onclick={() => reactions.more(seq)}>
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
  </button>
</div>

<style>
  /* Floats over the chat. Reactable lines it up with the message's side. */
  .bar {
    position: absolute;
    bottom: calc(100% + var(--spacing-xs));
    left: 0;
    z-index: var(--layer-overlay);
    padding: var(--spacing-2xs);
    display: flex;
    gap: var(--spacing-2xs);
    border-radius: var(--radius-pill);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow:
      inset 0 1px 0 var(--glass-edge),
      var(--glass-shadow);
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
  }

  .bar.below {
    bottom: auto;
    top: calc(100% + var(--spacing-xs));
  }

  .bar button {
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    font-size: var(--text-xl);
    line-height: var(--leading-none);
  }

  .bar button.on {
    background: var(--color-accent-soft);
  }

  .bar .more {
    display: grid;
    place-items: center;
    background: var(--color-fill);
    color: var(--color-text);
  }

</style>
