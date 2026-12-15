<script lang="ts">
  import type { Snippet } from 'svelte';
  import { tokens } from '$design';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim, rise } from '$lib/motion';
  import ReplyArrow from '$lib/reply/ReplyArrow.svelte';
  import { reply } from '$lib/reply/reply.svelte';
  import { swipe } from '$lib/reply/swipe';
  import ReactBadge from './ReactBadge.svelte';
  import ReactionBar from './ReactionBar.svelte';
  import { reactions } from './reactions.svelte';

  // seq is 0 until the server has the message/answer: nothing to react to yet.
  // Negative seqs address revealed Ngobrol answers; fill makes them span a card.
  let { seq, from, fill = false, children }: { seq: number; from: 'me' | 'them'; fill?: boolean; children: Snippet } = $props();

  const pair = $derived(reactions.of(seq));
  const open = $derived(seq !== 0 && reactions.open === seq);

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

<div class="reactable {from}" class:fill class:flash={seq !== 0 && reply.flash === seq} data-seq={seq || undefined} in:rise|global={`${side} bottom`}>
  {#if open}
    <button class="away" type="button" tabindex="-1" aria-label={i18n.t('reactClose')} onclick={() => (reactions.open = 0)} transition:dim></button>
  {/if}
  <div
    class="hold"
    class:open
    class:reacted={pair.me || pair.them}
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
    {@attach swipe(() => reply.start(seq), () => seq !== 0 && !reactions.open, () => (from === 'me' ? -1 : 1))}
  >
    {@render children()}
    <ReactBadge {pair} {from} />
    <ReplyArrow mine={from === 'me'} />
    {#if open}
      <ReactionBar {seq} mine={pair.me} {below} origin={`${side} ${below ? 'top' : 'bottom'}`} />
    {/if}
  </div>
  {#if seq && !open}
    <button class="react" type="button" onclick={show}>{i18n.t('react')}</button>
    <button class="react" type="button" onclick={() => reply.start(seq)}>{i18n.t('reply')}</button>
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

  .reactable.fill {
    align-items: stretch;
  }

  .reactable.fill .hold {
    max-width: 100%;
    width: 100%;
  }

  /* Up and down scroll the list; sideways is the swipe to reply. */
  .hold {
    position: relative;
    max-width: 78%;
    touch-action: pan-y;
    -webkit-touch-callout: none;
    user-select: none;
  }

  .hold.open {
    z-index: var(--layer-overlay);
  }

  .hold > :global(*:first-child) {
    outline: 2px solid transparent;
    outline-offset: 2px;
    transition: outline-color var(--duration-slow) var(--easing-standard);
  }

  /* Held for the picker, or shown after tapping a quote of it. */
  .hold.open > :global(*:first-child),
  .flash .hold > :global(*:first-child) {
    outline-color: var(--color-accent-text);
  }

  /* Room for the badge hanging under the bubble, plus air before the next message. */
  .hold.reacted {
    margin-bottom: var(--size-react);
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
