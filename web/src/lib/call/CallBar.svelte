<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';
  import { call } from './call.svelte';
  import Clock from './Clock.svelte';

  // Under the chat's header while the call goes on behind it.
  let { top, height = $bindable(0) }: { top: number; height?: number } = $props();
</script>

<div class="bar" style:top="{top}px" bind:offsetHeight={height} transition:rise>
  <span class="icon" aria-hidden="true"><Icon name="video" /></span>
  <div class="text">
    <p>{i18n.t('callOn')}</p>
    <Clock since={call.since} />
  </div>
  <button type="button" onclick={() => (call.shown = true)}>{i18n.t('callReturn')}</button>
</div>

<style>
  /* Rounded to match the header above it: panel radius, 8px inset. */
  .bar {
    position: absolute;
    left: var(--spacing-s);
    right: var(--spacing-s);
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
    padding: var(--spacing-xs);
    border-radius: calc(var(--size-touch) / 2 + var(--spacing-xs));
    background: var(--color-accent);
    color: var(--color-on-accent);
    box-shadow: var(--glass-shadow);
    z-index: var(--layer-sticky);
  }

  .icon {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-on-accent-soft);
  }

  .text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  p {
    font-weight: var(--weight-bold);
    line-height: var(--leading-tight);
  }

  button {
    flex-shrink: 0;
    height: var(--size-touch);
    padding: 0 var(--spacing-l);
    border-radius: var(--radius-pill);
    background: var(--color-on-accent);
    color: var(--color-accent);
    font-weight: var(--weight-bold);
  }
</style>
