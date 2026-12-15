<script lang="ts">
  import { onMount } from 'svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { api, type LiveChat } from './api';
  import { lasted, moodName } from './format';
  import ChatPanel from './ChatPanel.svelte';
  import Failed from './Failed.svelte';

  // The chats running now, the admin's own first, and a panel to move the
  // picked one to another level. Never what was said.
  let chats = $state<LiveChat[]>([]);
  let levels = $state<number[]>([0, 12, 40, 100]);
  let picked = $state('');
  let query = $state('');
  let failed = $state(false);
  let loaded = $state(false);
  let now = $state(Date.now());

  const load = () =>
    api
      .chats()
      .then((r) => {
        chats = r.chats;
        levels = r.levels;
        loaded = true;
        failed = false;
        now = Date.now();
        if (!chats.some((c) => c.ref === picked)) picked = chats[0]?.ref ?? '';
      })
      .catch(() => (failed = true));

  onMount(() => {
    load();
    const every = setInterval(load, 5_000);
    return () => clearInterval(every);
  });

  const code = $derived(query.trim().replace(/^#/, '').toLowerCase());
  const shown = $derived(code ? chats.filter((c) => c.devices.some((d) => d.startsWith(code))) : chats);
  const chat = $derived(chats.find((c) => c.ref === picked));
  const count = (c: LiveChat) => (c.level >= levels.length ? `${c.turns}` : `${c.turns} / ${c.next}`);
</script>

<div class="page">
  <div class="head">
    <div>
      <h1>{i18n.t('adminNavChats')}</h1>
      <p class="sub">{i18n.t('adminChatsRunning', { n: chats.length })}</p>
    </div>
    <label class="search">
      <Icon name="search" />
      <input type="search" bind:value={query} aria-label={i18n.t('adminSearch')} placeholder={i18n.t('adminSearch')} />
    </label>
  </div>

  {#if failed && !loaded}
    <Failed retry={load} />
  {:else if loaded && chats.length === 0}
    <p class="card empty">{i18n.t('adminNoChats')}</p>
  {:else if loaded}
    <div class="split">
      <section class="card list" aria-label={i18n.t('adminChatsList')}>
        {#if shown.length === 0}
          <p class="empty">{i18n.t('adminNoMatch')}</p>
        {:else}
          <table>
            <thead>
              <tr>
                <th scope="col">{i18n.t('adminRunning')}</th>
                <th scope="col">{i18n.t('adminLevel')}</th>
                <th scope="col">{i18n.t('adminTurns')}</th>
                <th scope="col">{i18n.t('adminMood')}</th>
                <th scope="col">{i18n.t('adminDevice')}</th>
              </tr>
            </thead>
            <tbody>
              {#each shown as c (c.ref)}
                <tr class="pick" aria-selected={c.ref === picked}>
                  <td>
                    <button type="button" class="row" onclick={() => (picked = c.ref)}>{lasted(c.began, now)}</button>
                    {#if c.mine}<span class="you">{i18n.t('adminYou')}</span>{/if}
                  </td>
                  <td>{i18n.t('adminLv', { n: c.level })}</td>
                  <td class="tabular">{count(c)}</td>
                  <td>
                    {#each c.moods as m (m)}<span class="line">{moodName(m)}</span>{/each}
                  </td>
                  <td>
                    {#each c.devices as d (d)}<code class="line">#{d}</code>{/each}
                  </td>
                </tr>
              {/each}
            </tbody>
          </table>
        {/if}
      </section>
      {#if chat}
        <ChatPanel {chat} {levels} changed={load} />
      {/if}
    </div>
  {/if}
</div>

<style>
  .search {
    width: var(--layout-admin-tile);
    max-width: 100%;
    min-height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    color: var(--color-muted);
  }

  input {
    flex: 1;
    min-width: 0;
    outline: none;
    color: var(--color-text);
  }

  .you {
    margin-left: var(--spacing-xs);
    padding: var(--spacing-2xs) var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
  }

  .line {
    display: block;
  }

  .tabular {
    font-variant-numeric: tabular-nums;
  }
</style>
