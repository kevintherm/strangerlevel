<script lang="ts">
  import type { Snippet } from 'svelte';

  let { children, onclick, label }: { children: Snippet; onclick?: () => void; label?: string } = $props();
</script>

{#if onclick}
  <button class="chip" type="button" {onclick} aria-label={label}>{@render children()}</button>
{:else}
  <div class="chip">{@render children()}</div>
{/if}

<style>
  .chip {
    display: inline-flex;
    align-items: center;
    gap: var(--spacing-xs);
    height: var(--size-chip);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    font: var(--weight-medium) var(--text-s) / var(--leading-none) var(--font-body);
    color: var(--color-text);
  }
</style>
