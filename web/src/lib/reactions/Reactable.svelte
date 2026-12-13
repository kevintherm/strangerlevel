<script lang="ts">
  import type { Snippet } from 'svelte';
  import { tokens } from '$design';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim, pop, rise } from '$lib/motion';
  import ReactionBar from './ReactionBar.svelte';
  import { reactions } from './reactions.svelte';

  // seq is 0 until the server has the message: nothing to react to yet.
  let { seq, from, children }: { seq: number; from: 'me' | 'them'; children: Snippet } = $props();

  const pair = $derived(reactions.of(seq));
  const open = $derived(seq > 0 && reactions.open === seq);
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
  let hold: HTMLElement;
  // The picker floats above the message, or below it when the header is in the way.
  let below = $state(false);
  const side = $derived(from === 'me' ? 'right' : 'left');

  // Press and hold opens the picker; moving (a scroll) cancels it.
  function down(e: PointerEvent) {
    if (!seq) return;
    start = { x: e.clientX, y: e.clientY };
    clearTimeout(timer);
    timer = setTimeout(show, tokens.duration.hold);
  }
  function move(e: PointerEvent) {
    if (Math.hypot(e.clientX - start.x, e.clientY - start.y) > tokens.size.dragSlop) clearTimeout(timer);
  }
  const up = () => clearTimeout(timer);

  function show() {
    if (!seq) return;
    const list = hold.closest('[role="log"]');
    const top = list
      ? list.getBoundingClientRect().top + (parseFloat(getComputedStyle(list).getPropertyValue('--list-top')) || 0)
      : 0;
    below = hold.getBoundingClientRect().top - top < tokens.size.touch + 2 * tokens.spacing.xs;
    reactions.open = seq;
    navigator.vibrate?.(10);
  }

</script>

<svelte:window onkeydown={(e) => open && e.key === 'Escape' && (reactions.open = 0)} />

<div class="reactable {from}" in:rise|global={`${side} bottom`}>
  {#if open}
    <button class="away" type="button" tabindex="-1" aria-label={i18n.t('reactClose')} onclick={() => (reactions.open = 0)} transition:dim></button>
  {/if}
  <div
    class="hold"
    class:open
    class:reacted={badge}
    role="presentation"
    bind:this={hold}
    onpointerdown={down}
    onpointermove={move}
    onpointerup={up}
    onpointercancel={up}
    onpointerleave={up}
    oncontextmenu={(e) => {
      if (!seq) return;
      e.preventDefault();
      show();
    }}
  >
    {@render children()}
    {#key badge}
      {#if badge}
        <span class="badge" role="img" aria-label={badgeLabel} in:pop|global>{badge}</span>
      {/if}
    {/key}
    {#if open}
      <ReactionBar {seq} mine={pair.me} {below} origin={`${side} ${below ? 'top' : 'bottom'}`} />
    {/if}
  </div>
  {#if seq && !open}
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

  /* Room for the badge hanging under the bubble, plus air before the next message. */
  .hold.reacted {
    margin-bottom: var(--size-react);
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

  /* Dims the rest of the chat, so only the held message and the picker stand out. */
  .away {
    position: fixed;
    inset: 0;
    z-index: var(--layer-overlay);
    background: var(--color-scrim);
    cursor: default;
  }

  /* The picker floats over the chat, lined up with the message's own side. */
  .me :global(.bar) {
    left: auto;
    right: 0;
  }

  /* Clear of the reaction badge hanging under the bubble. */
  .reacted :global(.bar.below) {
    top: calc(100% + var(--size-react));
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
