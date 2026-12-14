<script lang="ts">
  import Flag from './Flag.svelte';

  // The stranger: a "?" circle with their country flag as a badge. A contact
  // shows the first letter of the name they were given instead.
  let {
    country = '',
    dim = false,
    initial = '',
    large = false,
  }: { country?: string; dim?: boolean; initial?: string; large?: boolean } = $props();
</script>

<span class="avatar" class:dim class:large>
  <span class="face" class:known={!!initial} aria-hidden="true">{initial || '?'}</span>
  {#if country}
    <span class="badge"><Flag {country} /></span>
  {/if}
</span>

<style>
  .avatar {
    position: relative;
    flex-shrink: 0;
    width: var(--size-avatar-m);
    height: var(--size-avatar-m);
    transition: opacity var(--duration-base) var(--easing-standard);
  }

  .dim {
    opacity: 0.5;
  }

  .large {
    width: var(--size-avatar-l);
    height: var(--size-avatar-l);
  }

  .face {
    display: grid;
    place-items: center;
    width: 100%;
    height: 100%;
    border-radius: var(--radius-pill);
    background: var(--color-surface2);
    border: 1.5px solid var(--color-border);
    color: var(--color-muted);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }

  .face.known {
    background: var(--color-accent-soft);
    border-color: transparent;
    color: var(--color-accent-text);
  }

  .badge {
    position: absolute;
    right: calc(-1 * var(--spacing-2xs));
    bottom: calc(-1 * var(--spacing-2xs));
    width: var(--size-icon-m);
    height: var(--size-icon-m);
    border-radius: var(--radius-pill);
    border: 2px solid var(--color-surface);
    background: var(--color-surface);
  }
</style>
