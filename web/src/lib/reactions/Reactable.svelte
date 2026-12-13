<script lang="ts">
  import type { Snippet } from 'svelte';
  import { tokens } from '$design';
  import { chat } from '$lib/chat/chat.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { emojis, reactions } from './reactions.svelte';

  let { seq, from, children }: { seq: number; from: 'me' | 'them'; children: Snippet } = $props();

  const pair = $derived(reactions.of(seq));
  const open = $derived(reactions.open === seq);
  const badge = $derived(
    pair.me && pair.me === pair.them ? `${pair.me} 2` : [pair.them, pair.me].filter(Boolean).join(' '),
  );
  const badgeLabel = $derived(
    [pair.them && i18n.t('reactThem', { emoji: pair.them }), pair.me && i18n.t('reactMe', { emoji: pair.me })]
      .filter(Boolean)
      .join(', '),
  );

  let timer: ReturnType<typeof setTimeout> | undefined;
  let start = { x: 0, y: 0 };
  let bar = $state<HTMLElement>();

  // Press and hold opens the picker; moving (a scroll) cancels it.
  function down(e: PointerEvent) {
    start = { x: e.clientX, y: e.clientY };
    clearTimeout(timer);
    timer = setTimeout(show, tokens.duration.hold);
  }
  function move(e: PointerEvent) {
    if (Math.hypot(e.clientX - start.x, e.clientY - start.y) > tokens.size.dragSlop) clearTimeout(timer);
  }
  const up = () => clearTimeout(timer);

  function show() {
    reactions.open = seq;
    navigator.vibrate?.(10);
  }

  // A keyboard opens it from the hidden button: move focus into the picker.
  $effect(() => {
    if (open && bar && !bar.contains(document.activeElement)) bar.querySelector('button')?.focus();
  });
</script>

<svelte:window onkeydown={(e) => open && e.key === 'Escape' && (reactions.open = 0)} />

<div class="reactable {from}">
  {#if open}
    <button class="away" type="button" tabindex="-1" aria-label={i18n.t('reactClose')} onclick={() => (reactions.open = 0)}></button>
    <div class="bar" role="toolbar" aria-label={i18n.t('reactions')} bind:this={bar}>
      {#each emojis as [emoji, label] (emoji)}
        <button
          type="button"
          class:on={pair.me === emoji}
          aria-label={i18n.t(label)}
          aria-pressed={pair.me === emoji}
          onclick={() => chat.react(seq, pair.me === emoji ? undefined : emoji)}>{emoji}</button
        >
      {/each}
    </div>
  {/if}
  <div
    class="hold"
    class:open
    class:reacted={badge}
    role="presentation"
    onpointerdown={down}
    onpointermove={move}
    onpointerup={up}
    onpointercancel={up}
    onpointerleave={up}
    oncontextmenu={(e) => {
      e.preventDefault();
      show();
    }}
  >
    {@render children()}
    {#if badge}
      <span class="badge" role="img" aria-label={badgeLabel}>{badge}</span>
    {/if}
  </div>
  {#if !open}
    <button class="react" type="button" onclick={show}>{i18n.t('react')}</button>
  {/if}
</div>

<style>
  .reactable {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
  }

  .reactable.me {
    align-items: flex-end;
  }

  .hold {
    position: relative;
    max-width: 78%;
    -webkit-touch-callout: none;
    user-select: none;
  }

  .hold.open {
    z-index: var(--layer-overlay);
  }

  .hold.open > :global(*:first-child) {
    outline: 2px solid var(--color-accent-text);
    outline-offset: 2px;
  }

  .hold.reacted {
    margin-bottom: calc(var(--size-react) - var(--spacing-xs));
  }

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

  .me .badge {
    right: auto;
    left: var(--spacing-s);
  }

  .away {
    position: fixed;
    inset: 0;
    z-index: var(--layer-overlay);
    cursor: default;
  }

  .bar {
    position: relative;
    z-index: var(--layer-overlay);
    margin: var(--spacing-2xs) 0;
    padding: var(--spacing-2xs);
    display: flex;
    gap: var(--spacing-2xs);
    border-radius: var(--radius-pill);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge);
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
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

  /* Only there for keyboards and screen readers: a hold needs a pointer. */
  .react {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }

  .react:focus-visible {
    position: static;
    width: auto;
    height: var(--size-touch);
    clip-path: none;
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    color: var(--color-accent-text);
    font-size: var(--text-s);
  }
</style>
