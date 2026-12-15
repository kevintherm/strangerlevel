<script lang="ts">
  import '$lib/admin/admin.css';
  import { onMount } from 'svelte';
  import { tokens } from '$design';
  import type { IconName } from '$lib/components/Icon.svelte';
  import { i18n, type Key } from '$lib/i18n/i18n.svelte';
  import { api, NotAdmin } from '$lib/admin/api';
  import { admin } from '$lib/admin/admin.svelte';
  import Stats from '$lib/admin/Stats.svelte';
  import Chats from '$lib/admin/Chats.svelte';
  import Reports from '$lib/admin/Reports.svelte';
  import Bans from '$lib/admin/Bans.svelte';
  import Nav from '$lib/admin/Nav.svelte';

  // The owner's dashboard at /admin (AGENTS.md §2, "Admin dashboard"). A
  // browser that isn't an admin is sent home, like any unknown address.
  type Page = 'angka' | 'chat' | 'report' | 'ban';
  const pages: { id: Page; key: Key; icon: IconName }[] = [
    { id: 'angka', key: 'adminNavStats', icon: 'bars' },
    { id: 'chat', key: 'adminNavChats', icon: 'chat' },
    { id: 'report', key: 'adminNavReports', icon: 'flag' },
    { id: 'ban', key: 'adminNavBans', icon: 'block' },
  ];
  const read = (): Page => pages.find((p) => `#${p.id}` === location.hash)?.id ?? 'angka';

  let page = $state<Page>(read());
  let ready = $state(false);
  let narrow = $state(false);

  onMount(() => {
    api
      .me()
      .then(() => {
        ready = true;
        admin.countReports();
      })
      .catch((e) => {
        if (e instanceof NotAdmin) location.replace('/');
        else ready = true;
      });
    const wide = matchMedia(`(max-width: ${tokens.layout.adminNarrow}px)`);
    const fit = () => (narrow = wide.matches);
    fit();
    wide.addEventListener('change', fit);
    const go = () => {
      page = read();
      scrollTo(0, 0);
    };
    addEventListener('hashchange', go);
    return () => {
      wide.removeEventListener('change', fit);
      removeEventListener('hashchange', go);
    };
  });
</script>

<svelte:head><title>{i18n.t('adminTitle')}</title></svelte:head>

{#if ready}
  <div class="admin" class:narrow>
    <Nav {page} {pages} />
    <main>
      {#if page === 'angka'}
        <Stats />
      {:else if page === 'chat'}
        <Chats />
      {:else if page === 'report'}
        <Reports />
      {:else}
        <Bans />
      {/if}
    </main>
  </div>
{/if}

<style>
  .admin {
    display: grid;
    grid-template-columns: var(--layout-admin-nav) minmax(0, 1fr);
    min-height: 100dvh;
  }

  main {
    min-width: 0;
    padding: var(--spacing-xl);
  }

  /* A phone: the menu becomes a row on top that scrolls sideways (Nav). */
  .narrow {
    grid-template-columns: minmax(0, 1fr);
  }

  .narrow main {
    padding: var(--spacing-l) var(--spacing-m);
  }
</style>
