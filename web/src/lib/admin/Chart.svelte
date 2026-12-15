<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import type { DayCount } from './api';
  import { num, shortDay } from './format';

  // Chats started per day: one aqua bar a day, three quiet grid lines, five
  // dates under it. Hovering or focusing a bar shows its day and count.
  let { days }: { days: DayCount[] } = $props();

  /** The smallest 1, 2 or 5 times a power of ten at or above n. */
  function nice(n: number): number {
    if (n <= 0) return 10;
    const p = 10 ** Math.floor(Math.log10(n));
    return ([1, 2, 5, 10].find((m) => m * p >= n) ?? 10) * p;
  }

  const top = $derived(nice(Math.max(...days.map((d) => d.chats))));
  const peak = $derived(Math.max(0, ...days.map((d) => d.chats)));
  const ticks = $derived(
    [0, 0.25, 0.5, 0.75, 1].map((f) => Math.round(f * (days.length - 1))).filter((v, i, a) => a.indexOf(v) === i),
  );
  let shown = $state<number | null>(null);
</script>

<div class="chart" role="img" aria-label={i18n.t('adminChartLabel', { n: days.length, max: num(peak) })}>
  {#each [0, 0.5, 1] as f (f)}
    <div class="grid" style:bottom="{f * 100}%" aria-hidden="true"><span>{num(top * f)}</span></div>
  {/each}
  <div class="bars">
    {#each days as d, i (d.day)}
      <div
        class="slot"
        role="presentation"
        onpointerenter={() => (shown = i)}
        onpointerleave={() => (shown = null)}
      >
        <div class="bar" class:on={shown === i} style:height="{(d.chats / top) * 100}%"></div>
        {#if shown === i}
          <div class="tip" style:bottom="calc({(d.chats / top) * 100}% + var(--spacing-xs))">
            <span class="day">{shortDay(d.day)}</span>
            <span class="n">{i18n.t('adminChatCount', { n: num(d.chats) })}</span>
          </div>
        {/if}
      </div>
    {/each}
  </div>
</div>
<div class="dates" aria-hidden="true">
  {#each ticks as t (t)}
    <span style:left="{((t + 0.5) / days.length) * 100}%">{shortDay(days[t]!.day)}</span>
  {/each}
</div>

<style>
  .chart {
    position: relative;
    height: var(--layout-chart);
    margin: var(--spacing-l) 0 0 var(--layout-chart-axis);
  }

  .grid {
    position: absolute;
    left: 0;
    right: 0;
    border-top: 1px solid var(--color-border);
  }

  .grid span {
    position: absolute;
    right: 100%;
    transform: translateY(-50%);
    padding-right: var(--spacing-xs);
    font-size: var(--text-xs);
    color: var(--color-muted);
    font-variant-numeric: tabular-nums;
  }

  .bars {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: flex-end;
    gap: var(--size-bar-gap);
  }

  .slot {
    position: relative;
    flex: 1;
    min-width: 0;
    height: 100%;
    display: flex;
    align-items: flex-end;
  }

  .bar {
    width: 100%;
    border-radius: var(--radius-xs) var(--radius-xs) 0 0;
    background: var(--color-accent);
    opacity: 0.6;
  }

  .bar.on {
    opacity: 1;
  }

  .tip {
    position: absolute;
    left: 50%;
    transform: translateX(-50%);
    z-index: var(--layer-raised);
    padding: var(--spacing-xs) var(--spacing-s);
    border-radius: var(--radius-s);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: var(--glass-shadow);
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    display: flex;
    flex-direction: column;
    white-space: nowrap;
    pointer-events: none;
  }

  .day {
    font-size: var(--text-xs);
    color: var(--color-muted);
  }

  .n {
    font-weight: var(--weight-bold);
  }

  .dates {
    position: relative;
    height: var(--spacing-l);
    margin: var(--spacing-xs) 0 0 var(--layout-chart-axis);
    font-size: var(--text-xs);
    color: var(--color-muted);
  }

  .dates span {
    position: absolute;
    transform: translateX(-50%);
    white-space: nowrap;
  }
</style>
