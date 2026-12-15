<script lang="ts">
  import { onMount } from 'svelte';
  import { i18n, type Key } from '$lib/i18n/i18n.svelte';
  import { gameNames } from '$lib/games/names';
  import type { GameKind } from '$lib/realtime/protocol';
  import { api, type Stats } from './api';
  import { minutes, num, pct } from './format';
  import Chart from './Chart.svelte';
  import Dist from './Dist.svelte';
  import Failed from './Failed.svelte';

  // The daily counts the server keeps (server/domain/stats), as tiles,
  // a chart and tables. Never who, never what was said.
  const ranges = [7, 30, 90];
  let days = $state(30);
  let s = $state<Stats | null>(null);
  let failed = $state(false);

  const load = () =>
    api
      .stats(days)
      .then((r) => ((s = r), (failed = false)))
      .catch(() => (failed = true));

  onMount(() => {
    const every = setInterval(load, 60_000);
    return () => clearInterval(every);
  });
  $effect(() => {
    void days;
    load();
  });

  const n = (name: string) => s?.sums[name] ?? 0;
  const lengths: [string, Key][] = [
    ['length_under_1m', 'adminLenUnder1'],
    ['length_1_5m', 'adminLen1to5'],
    ['length_5_15m', 'adminLen5to15'],
    ['length_15_40m', 'adminLen15to40'],
    ['length_over_40m', 'adminLenOver40'],
  ];
  const others: [string, Key, ((v: number) => number)?][] = [
    ['rejoin_held', 'adminHeld'],
    ['rejoin_back', 'adminBack'],
    ['voice_notes', 'adminVoice'],
    ['contacts_saved', 'adminSaved'],
    ['calls', 'adminCalls'],
    ['call_seconds', 'adminCallMinutes', (v) => Math.round(v / 60)],
    ['blocks', 'adminBlocks'],
    ['reports', 'adminReportCount'],
  ];
  const games = $derived(
    (Object.keys(gameNames) as GameKind[])
      .map((k) => ({ name: gameNames[k], count: n(`games_${k}`) }))
      .sort((a, b) => b.count - a.count),
  );
  const ended = $derived(n('chats_ended'));
  const tiles = $derived([
    { label: i18n.t('adminOnline'), value: num(s?.online ?? 0), sub: i18n.t('adminOnlineSub') },
    { label: i18n.t('adminToday'), value: num(s?.today ?? 0), sub: i18n.t('adminYesterday', { n: num(s?.yesterday ?? 0) }) },
    { label: i18n.t('adminAverage'), value: ended ? minutes(Math.round(n('chat_seconds') / ended)) : '–', sub: i18n.t('adminEndedSub') },
    { label: i18n.t('adminSkips'), value: `${pct(n('quick_skips'), ended)}%`, sub: i18n.t('adminSkipsSub') },
  ]);
</script>

<div class="page">
  <div class="head">
    <div>
      <h1>{i18n.t('adminNavStats')}</h1>
      <p class="sub">{i18n.t('adminStatsUpdated')}</p>
    </div>
    <div class="pills" role="group" aria-label={i18n.t('adminRange')}>
      {#each ranges as r (r)}
        <button type="button" aria-pressed={days === r} onclick={() => (days = r)}>{i18n.t('adminDays', { n: r })}</button>
      {/each}
    </div>
  </div>

  {#if failed && !s}
    <Failed retry={load} />
  {:else if s}
    <div class="tiles">
      {#each [tiles.slice(0, 2), tiles.slice(2)] as pair, i (i)}
        <div class="pair">
          {#each pair as t (t.label)}
            <section class="card tile">
              <h2>{t.label}</h2>
              <p class="value">{t.value}</p>
              <p class="sub">{t.sub}</p>
            </section>
          {/each}
        </div>
      {/each}
    </div>

    <section class="card">
      <h2>{i18n.t('adminPerDay')}</h2>
      <p class="sub">{i18n.t('adminPerDaySub', { n: days })}</p>
      <Chart days={s.days} />
    </section>

    <div class="halves">
      <Dist
        title={i18n.t('adminLength')}
        sub={i18n.t('adminLengthSub')}
        rows={lengths.map(([k, key]) => ({ label: i18n.t(key), value: pct(n(k), ended) }))}
      />
      <Dist
        title={i18n.t('adminEndLevel')}
        sub={i18n.t('adminEndLevelSub')}
        rows={[1, 2, 3, 4].map((l) => ({ label: i18n.t('adminLv', { n: l }), value: pct(n(`ended_at_lv${l}`), ended) }))}
      />
    </div>

    <div class="halves">
      <section class="card">
        <h2>{i18n.t('adminGames')}</h2>
        <table>
          <thead><tr><th scope="col">{i18n.t('adminGame')}</th><th scope="col" class="num">{i18n.t('adminTimes')}</th></tr></thead>
          <tbody>
            {#each games as g (g.name)}
              <tr><th scope="row">{g.name}</th><td class="num">{num(g.count)}</td></tr>
            {/each}
          </tbody>
        </table>
      </section>
      <section class="card">
        <h2>{i18n.t('adminOther')}</h2>
        <table>
          <thead><tr><th scope="col">{i18n.t('adminWhat')}</th><th scope="col" class="num">{i18n.t('adminCount')}</th></tr></thead>
          <tbody>
            {#each others as [k, key, f] (k)}
              <tr><th scope="row">{i18n.t(key)}</th><td class="num">{num(f ? f(n(k)) : n(k))}</td></tr>
            {/each}
          </tbody>
        </table>
      </section>
    </div>
  {/if}
</div>

<style>
  /* Four in a row, or two by two: never three and one. */
  .tiles {
    display: flex;
    flex-wrap: wrap;
    gap: var(--spacing-m);
  }

  .pair {
    flex: 1 1 calc(2 * var(--layout-admin-tile));
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--spacing-m);
  }

  .tile h2 {
    font-size: var(--text-s);
    font-weight: var(--weight-regular);
    color: var(--color-muted);
  }

  .value {
    margin: var(--spacing-xs) 0 0;
    font: var(--weight-bold) var(--text-2xl) / var(--leading-tight) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  table {
    margin-top: var(--spacing-s);
  }

  th[scope='row'],
  td {
    padding-left: 0;
  }
</style>
