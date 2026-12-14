<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';
  import { call } from './call.svelte';

  // In the chat while a call rings: theirs to pick up, or yours waiting.
  const theirs = $derived(call.view.by === 'them');
</script>

<section class="card" class:mine={!theirs} in:rise|global aria-label={i18n.t(theirs ? 'callRingTitle' : 'callWaiting')}>
  <div class="head">
    <span class="icon" aria-hidden="true">
      {#if theirs}<span class="pulse"></span>{/if}
      <span class="dot"><Icon name="video" /></span>
    </span>
    <div>
      <h2>{i18n.t(theirs ? 'callRingTitle' : 'callWaiting')}</h2>
      <p>{i18n.t(theirs ? 'callRingBody' : 'callWaitingBody')}</p>
    </div>
  </div>
  {#if theirs}
    <div class="pair">
      <button class="quiet" type="button" onclick={() => call.no()}>{i18n.t('callNotNow')}</button>
      <button class="fill" type="button" onclick={() => void call.yes()}>{i18n.t('callPickUp')}</button>
    </div>
  {:else}
    <button class="quiet" type="button" onclick={() => call.cancel()}>{i18n.t('callCancel')}</button>
  {/if}
</section>

<style>
  .card {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    margin: var(--spacing-xs) 0;
    padding: var(--spacing-m);
    border-radius: var(--radius-l);
    background: var(--color-surface);
    border: 1px solid var(--color-accent-line);
  }

  .card.mine {
    border-color: var(--color-border);
  }

  .head {
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
  }

  .icon {
    position: relative;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
  }

  .dot,
  .pulse {
    position: absolute;
    inset: 0;
    border-radius: var(--radius-pill);
  }

  .dot {
    display: grid;
    place-items: center;
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .pulse {
    border: 2px solid var(--color-accent);
    animation: pulse var(--duration-ringing) var(--easing-standard) infinite;
  }

  @keyframes pulse {
    from { transform: scale(1); opacity: 0.7; }
    to { transform: scale(1.7); opacity: 0; }
  }

  @media (prefers-reduced-motion: reduce) {
    .pulse { display: none; }
  }

  h2 {
    font-size: var(--text-l);
    line-height: var(--leading-tight);
  }

  p {
    margin-top: var(--spacing-2xs);
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .pair {
    display: flex;
    gap: var(--spacing-xs);
  }

  .pair > * {
    flex: 1;
  }

  button {
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    font-weight: var(--weight-bold);
  }

  .fill {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .quiet {
    background: var(--color-fill);
  }
</style>
