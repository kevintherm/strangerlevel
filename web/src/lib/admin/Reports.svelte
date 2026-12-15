<script lang="ts">
  import { onMount } from 'svelte';
  import { i18n, type Key } from '$lib/i18n/i18n.svelte';
  import { api, type Report } from './api';
  import { admin } from './admin.svelte';
  import { reasonName, when } from './format';
  import ReportPanel from './ReportPanel.svelte';
  import Failed from './Failed.svelte';

  // Reports, the unchecked ones first: who was reported (a short code), how
  // many reported them lately, and the chat's first messages.
  let all = $state(false);
  let reports = $state<Report[]>([]);
  let picked = $state(0);
  let banAfter = $state(3);
  let loaded = $state(false);
  let failed = $state(false);

  const load = () =>
    api
      .reports(all)
      .then((r) => {
        reports = r.reports;
        banAfter = r.banAfter;
        loaded = true;
        failed = false;
        if (!reports.some((x) => x.id === picked)) picked = reports[0]?.id ?? 0;
        if (!all) admin.open = reports.length;
      })
      .catch(() => (failed = true));

  onMount(() => {
    const every = setInterval(load, 30_000);
    return () => clearInterval(every);
  });
  $effect(() => {
    void all;
    load();
  });

  const report = $derived(reports.find((r) => r.id === picked));
  const statusKey: Record<Report['status'], Key> = { '': 'adminOpen', banned: 'adminBannedStatus', ignored: 'adminIgnored' };

  function acted() {
    load();
    admin.countReports();
  }
</script>

<div class="page">
  <div class="head">
    <div>
      <h1>{i18n.t('adminNavReports')}</h1>
      <p class="sub">{i18n.t('adminReportsKept')}</p>
    </div>
    <div class="pills" role="group" aria-label={i18n.t('adminFilter')}>
      <button type="button" aria-pressed={!all} onclick={() => (all = false)}>{i18n.t('adminOpen')}</button>
      <button type="button" aria-pressed={all} onclick={() => (all = true)}>{i18n.t('adminAll')}</button>
    </div>
  </div>

  {#if failed && !loaded}
    <Failed retry={load} />
  {:else if loaded && reports.length === 0}
    <p class="card empty">{i18n.t(all ? 'adminNoReportsAll' : 'adminNoReports')}</p>
  {:else if loaded}
    <div class="split">
      <section class="card list" aria-label={i18n.t('adminReportsList')}>
        <table>
          <thead>
            <tr>
              <th scope="col">{i18n.t('adminWhen')}</th>
              <th scope="col">{i18n.t('adminReason')}</th>
              <th scope="col">{i18n.t('adminDevice')}</th>
              <th scope="col">{i18n.t('adminReportersShort')}</th>
              <th scope="col">{i18n.t('adminStatus')}</th>
            </tr>
          </thead>
          <tbody>
            {#each reports as r (r.id)}
              <tr class="pick" aria-selected={r.id === picked}>
                <td><button type="button" class="row" onclick={() => (picked = r.id)}>{when(r.at)}</button></td>
                <td>{reasonName(r.reason)}</td>
                <td><code>#{r.device}</code></td>
                <td>{i18n.t('adminOf', { n: r.reporters, of: banAfter })}</td>
                <td><span class="status" class:open={r.status === ''}>{i18n.t(statusKey[r.status])}</span></td>
              </tr>
            {/each}
          </tbody>
        </table>
      </section>
      {#if report}
        <ReportPanel {report} {banAfter} {acted} />
      {/if}
    </div>
  {/if}
</div>

<style>
  .status {
    padding: var(--spacing-2xs) var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
  }

  .status.open {
    background: var(--color-danger-soft);
    color: var(--color-danger);
  }
</style>
