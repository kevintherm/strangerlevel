<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import Glass from './Glass.svelte';

  let { onstay, onleave }: { onstay: () => void; onleave: () => void } = $props();

  let stay: HTMLButtonElement;
  $effect(() => stay.focus());

  const keydown = (event: KeyboardEvent) => event.key === 'Escape' && onstay();
</script>

<svelte:window onkeydown={keydown} />

<div class="scrim" aria-hidden="true" onclick={onstay}></div>
<Glass edge="sheet">
  <div role="dialog" aria-modal="true" aria-labelledby="leave-title">
    <div class="text">
      <h2 id="leave-title">{i18n.t('leaveTitle')}</h2>
      <p>{i18n.t('leaveBody')}</p>
    </div>
    <button class="stay" type="button" bind:this={stay} onclick={onstay}>{i18n.t('stay')}</button>
    <button class="leave" type="button" onclick={onleave}>{i18n.t('leaveConfirm')}</button>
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

  p {
    margin-top: var(--spacing-xs);
    color: var(--color-muted);
  }

  button {
    height: var(--size-button-m);
    border-radius: var(--radius-pill);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }

  .stay {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .leave {
    background: var(--color-fill);
    color: var(--color-danger);
  }
</style>
