<script lang="ts">
  import type { Snippet } from 'svelte';
  import Icon, { type IconName } from '$lib/components/Icon.svelte';
  import { rise } from '$lib/motion';

  // A solid card in the message list: level up, partner away, chat ended.
  let {
    title,
    body,
    icon,
    children,
  }: { title: string; body: Snippet | string; icon?: IconName; children?: Snippet } = $props();
</script>

<div class="card" class:celebrate={!!icon} in:rise|global>
  {#if icon}
    <span class="icon"><Icon name={icon} /></span>
  {/if}
  <div class="text">
    <h2>{title}</h2>
    <p>
      {#if typeof body === 'string'}{body}{:else}{@render body()}{/if}
    </p>
    {#if children}<div class="actions">{@render children()}</div>{/if}
  </div>
</div>

<style>
  .card {
    flex-shrink: 0;
    display: flex;
    align-items: center;
    gap: var(--spacing-m);
    margin: var(--spacing-xs) 0;
    padding: var(--spacing-m);
    border-radius: var(--radius-l);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
  }

  .celebrate {
    border-color: var(--color-accent-line);
  }

  .icon {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-chip);
    height: var(--size-chip);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .text {
    min-width: 0;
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

  .actions {
    margin-top: var(--spacing-s);
  }
</style>
