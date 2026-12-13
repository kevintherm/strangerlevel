<script lang="ts">
  import type { Snippet } from 'svelte';

  let { children, onclick, disabled = false }: { children: Snippet; onclick?: () => void; disabled?: boolean } =
    $props();
</script>

<button type="button" {onclick} {disabled}>{@render children()}</button>

<style>
  button {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: var(--spacing-xs);
    flex-shrink: 0;
    height: var(--size-button);
    padding: 0 var(--spacing-xl);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
    transition: transform var(--duration-fast) var(--easing-standard);
  }

  button:active {
    transform: scale(0.97);
  }

  button:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
