<script lang="ts">
  import { onMount } from 'svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { api, type Ban } from './api';
  import { daysLeft, longDay, reasonName } from './format';
  import Failed from './Failed.svelte';

  // Bans still running, automatic (enough reports) or by the admin, each
  // with Lepas ban.
  let bans = $state<Ban[]>([]);
  let loaded = $state(false);
  let failed = $state(false);
  let busy = $state(0);
  let banAfter = $state(3);

  const load = () =>
    api
      .bans()
      .then((r) => {
        bans = r.bans;
        banAfter = r.banAfter;
        loaded = true;
        failed = false;
      })
      .catch(() => (failed = true));

  onMount(() => {
    load();
  });

  async function lift(id: number) {
    busy = id;
    try {
      await api.lift(id);
    } finally {
      busy = 0;
      load();
    }
  }
</script>

<div class="page">
  <div class="head">
    <div>
      <h1>{i18n.t('adminNavBans')}</h1>
      <p class="sub">{i18n.t('adminBansRunning', { n: bans.length })}</p>
    </div>
  </div>

  {#if failed && !loaded}
    <Failed retry={load} />
  {:else if loaded && bans.length === 0}
    <p class="card empty">{i18n.t('adminNoBans')}</p>
  {:else if loaded}
    <section class="card list">
      <table>
        <thead>
          <tr>
            <th scope="col">{i18n.t('adminDevice')}</th>
            <th scope="col">{i18n.t('adminUntil')}</th>
            <th scope="col">{i18n.t('adminLeft')}</th>
            <th scope="col">{i18n.t('adminBy')}</th>
            <th scope="col">{i18n.t('adminWhy')}</th>
            <th scope="col"><span class="hidden">{i18n.t('adminAction')}</span></th>
          </tr>
        </thead>
        <tbody>
          {#each bans as b (b.id)}
            <tr>
              <td><code>#{b.device}</code></td>
              <td>{longDay(b.until)}</td>
              <td>{i18n.t('adminDaysLeft', { n: daysLeft(b.until) })}</td>
              <td>{i18n.t(b.source === 'admin' ? 'adminYou' : 'adminAuto')}</td>
              <td>{b.source === 'admin' ? i18n.t('adminByReport', { reason: reasonName(b.reason) }) : i18n.t('adminReportsN', { n: banAfter })}</td>
              <td class="num">
                <button type="button" class="lift" disabled={busy === b.id} onclick={() => lift(b.id)}>{i18n.t('adminLift')}</button>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </section>
  {/if}
  <p class="note">{i18n.t('adminBansNote')}</p>
</div>

<style>
  .lift {
    min-height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    font-weight: var(--weight-bold);
  }

  .lift:disabled {
    opacity: 0.5;
  }

  .hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
</style>
