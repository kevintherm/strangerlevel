<script lang="ts">
  import type { Snippet } from 'svelte';
  import { glide } from '$lib/motion';

  // A floating glass panel (header, composer, sheet). Glass is for floating
  // UI only (AGENTS.md §3); content surfaces stay solid.
  let {
    children,
    edge = 'panel',
    class: cls = '',
    height = $bindable(0),
    enter,
    exit = false,
  }: {
    children: Snippet;
    edge?: 'panel' | 'sheet';
    class?: string;
    height?: number;
    /** Slides in from below (up) or above (down) when it appears. */
    enter?: 'up' | 'down';
    /** Slides back out the same way. Leave it off for glass that goes with its screen. */
    exit?: boolean;
  } = $props();
</script>

<div class="glass {edge} {cls}" bind:clientHeight={height} in:glide={enter} out:glide={exit ? enter : undefined}>{@render children()}</div>

<style>
  .glass {
    position: absolute;
    padding: var(--layout-glass-pad);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge);
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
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
