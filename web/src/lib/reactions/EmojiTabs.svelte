<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { tabNames, type Tab } from './emoji.svelte';

  // The bar under the sheet: one stroke icon per group. A tap jumps to it.
  let { active, onjump }: { active: Tab; onjump: (tab: Tab) => void } = $props();

  const icons: Record<Tab, string> = {
    smileys: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM8.5 14.5a4.5 4.5 0 0 0 7 0M9 9.5h.01M15 9.5h.01',
    nature: 'M5 19c0-8 6-14 14-14 0 8-6 14-14 14zM5 19l7-7',
    food: 'M5 8h12v5a6 6 0 0 1-12 0zM17 9h1.5a2.5 2.5 0 0 1 0 5H17M8 3v2M12 3v2',
    activities:
      'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM3 12h18M12 3c2.5 2.5 3.5 5.5 3.5 9s-1 6.5-3.5 9M12 3c-2.5 2.5-3.5 5.5-3.5 9s1 6.5 3.5 9',
    travel: 'M4 16v-5l2.5-5h11L20 11v5zM4 11h16M7.5 13.5h.01M16.5 13.5h.01M6 16v2.5M18 16v2.5',
    objects: 'M9 18h6M10 21h4M12 3a6 6 0 0 0-3.5 10.9c.6.5 1 1.2 1 2.1h5c0-.9.4-1.6 1-2.1A6 6 0 0 0 12 3z',
    symbols: 'M5 21V4M5 4h11l-2 4 2 4H5',
  };
  const tabs = Object.keys(tabNames) as Tab[];
</script>

<div class="tabs" role="group" aria-label={i18n.t('emojiTabs')}>
  {#each tabs as tab (tab)}
    <button
      type="button"
      class:on={active === tab}
      aria-label={i18n.t(tabNames[tab])}
      aria-current={active === tab}
      onclick={() => onjump(tab)}
    >
      <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d={icons[tab]} /></svg>
    </button>
  {/each}
</div>

<style>
  /* Pills inset so they sit concentric with the sheet's corners. */
  .tabs {
    flex-shrink: 0;
    margin: 0 var(--spacing-2xs) var(--spacing-2xs);
    display: flex;
    justify-content: space-between;
  }

  button {
    width: var(--size-touch);
    height: var(--size-touch);
    display: grid;
    place-items: center;
    border-radius: var(--radius-pill);
    color: var(--color-muted);
  }

  button.on {
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }
</style>
