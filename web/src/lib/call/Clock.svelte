<script lang="ts">
  // How long the live call has gone on, as 04:12, every second.
  let { since }: { since: number } = $props();

  let now = $state(Date.now());

  $effect(() => {
    const tick = setInterval(() => (now = Date.now()), 1000);
    return () => clearInterval(tick);
  });
</script>

<span class="clock" role="timer">{length(now - since)}</span>

<script lang="ts" module>
  /** A length in ms as 4:05 or 1:04:05, minutes always two digits past an hour. */
  export function length(ms: number) {
    const s = Math.max(0, Math.floor(ms / 1000));
    const h = Math.floor(s / 3600);
    const mm = String(Math.floor((s % 3600) / 60)).padStart(2, '0');
    const ss = String(s % 60).padStart(2, '0');
    return h ? `${h}:${mm}:${ss}` : `${mm}:${ss}`;
  }
</script>

<style>
  .clock {
    font: var(--weight-bold) var(--text-s) / var(--leading-tight) var(--font-display);
    font-variant-numeric: tabular-nums;
  }
</style>
