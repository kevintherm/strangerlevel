<script lang="ts">
  // Brand emblem: Option D — Geometric SL Monogram (decided 2026-12-16).
  let { size = 44 }: { size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 96 96" fill="none" aria-hidden="true">
  <rect x="2" y="2" width="92" height="92" rx="24" fill="var(--color-accent)" />
  <path
    d="M62 24H37C29.82 24 24 29.82 24 37C24 44.18 29.82 50 37 50H59C66.18 50 72 55.82 72 63V72H32"
    stroke="var(--color-on-accent)"
    stroke-width="10"
    stroke-linecap="round"
    stroke-linejoin="round"
  />
  <circle cx="70" cy="24" r="6" fill="var(--color-on-accent)" />
</svg>
