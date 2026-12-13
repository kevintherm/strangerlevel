<script lang="ts">
  import type { Snippet } from 'svelte';
  import { dim } from '$lib/motion';
  import Glass from './Glass.svelte';

  // A bottom sheet over a scrim. Its first button gets the focus, and Escape
  // or a tap on the scrim closes it.
  let {
    id,
    title,
    onclose,
    children,
    text,
  }: { id: string; title: string; onclose: () => void; children: Snippet; text?: Snippet } = $props();

  let dialog: HTMLDivElement;
  $effect(() => dialog.querySelector('button')?.focus());

  const keydown = (event: KeyboardEvent) => event.key === 'Escape' && onclose();
</script>

<svelte:window onkeydown={keydown} />

<div class="scrim" aria-hidden="true" onclick={onclose} transition:dim></div>
<Glass edge="sheet" enter="up" exit>
  <div role="dialog" aria-modal="true" aria-labelledby={id} bind:this={dialog}>
    <div class="text">
      <h2 {id}>{title}</h2>
      {#if text}{@render text()}{/if}
    </div>
    {@render children()}
  </div>
</Glass>

<style>
  .scrim {
    position: absolute;
    inset: 0;
    background: var(--color-scrim);
    z-index: var(--layer-overlay);
  }

  div[role='dialog'] {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .text {
    padding: var(--spacing-m) var(--spacing-s) var(--spacing-s);
  }

  h2 {
    font-size: var(--text-xl);
    line-height: var(--leading-tight);
  }

  .text :global(p) {
    margin-top: var(--spacing-xs);
    color: var(--color-muted);
  }

  /* The sheet's pill buttons, concentric with the sheet. Other rows style themselves. */
  div[role='dialog'] > :global(:is(.primary, .quiet, .plain)) {
    flex-shrink: 0;
    height: var(--size-button-m);
    border-radius: var(--radius-pill);
    font-weight: var(--weight-bold);
  }

  div[role='dialog'] > :global(.primary) {
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }

  div[role='dialog'] > :global(.quiet) {
    background: var(--color-fill);
  }

  div[role='dialog'] > :global(.plain) {
    background: transparent;
  }
</style>
