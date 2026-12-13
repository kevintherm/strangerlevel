<script lang="ts">
  import type { Snippet } from 'svelte';

  // A floating glass panel (header, composer, sheet). Glass is for floating
  // UI only (AGENTS.md §3); content surfaces stay solid.
  let {
    children,
    edge = 'panel',
    class: cls = '',
    height = $bindable(0),
  }: { children: Snippet; edge?: 'panel' | 'sheet'; class?: string; height?: number } = $props();
</script>

<div class="glass {edge} {cls}" bind:clientHeight={height}>{@render children()}</div>

<style>
  .glass {
    position: absolute;
    padding: var(--layout-glass-pad);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge);
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    z-index: var(--layer-sticky);
  }

  /* Concentric with the frame: radius = frame radius - inset. */
  .panel {
    left: var(--spacing-s);
    right: var(--spacing-s);
    border-radius: var(--radius-panel);
  }

  .sheet {
    left: var(--spacing-xs);
    right: var(--spacing-xs);
    bottom: var(--spacing-xs);
    border-radius: var(--radius-sheet);
    z-index: var(--layer-overlay);
  }
</style>
