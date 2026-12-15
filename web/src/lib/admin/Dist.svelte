<script lang="ts">
  // A share of the chats that ended, as rows of bars: one label, one bar,
  // one number each.
  let { title, sub, rows }: { title: string; sub: string; rows: { label: string; value: number }[] } = $props();
</script>

<section class="card">
  <h2>{title}</h2>
  <p class="sub">{sub}</p>
  <div class="rows">
    {#each rows as r (r.label)}
      <div class="row">
        <span class="label">{r.label}</span>
        <span class="track" aria-hidden="true"><span class="bar" style:width="{r.value}%"></span></span>
        <span class="pct">{r.value}%</span>
      </div>
    {/each}
  </div>
</section>

<style>
  .rows {
    margin-top: var(--spacing-m);
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
  }

  .row {
    display: grid;
    grid-template-columns: minmax(0, var(--layout-admin-label)) minmax(0, 1fr) var(--layout-chart-axis);
    align-items: center;
    gap: var(--spacing-s);
    font-size: var(--text-s);
  }

  .track {
    height: var(--spacing-xs);
    border-radius: var(--radius-xs);
    background: var(--color-fill);
    overflow: hidden;
  }

  .bar {
    display: block;
    height: 100%;
    border-radius: 0 var(--radius-xs) var(--radius-xs) 0;
    background: var(--color-accent);
  }

  .pct {
    text-align: right;
    font-weight: var(--weight-bold);
    font-variant-numeric: tabular-nums;
  }
</style>
