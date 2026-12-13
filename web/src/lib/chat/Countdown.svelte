<script lang="ts">
  // Minutes and seconds left until a Unix-milliseconds time.
  let { until }: { until: number } = $props();

  let now = $state(Date.now());

  $effect(() => {
    const timer = setInterval(() => (now = Date.now()), 1000);
    return () => clearInterval(timer);
  });

  const left = $derived(Math.max(0, Math.round((until - now) / 1000)));
</script>

<b>{Math.floor(left / 60)}:{String(left % 60).padStart(2, '0')}</b>

<style>
  b {
    color: var(--color-text);
    font-variant-numeric: tabular-nums;
  }
</style>
