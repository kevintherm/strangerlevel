<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { still } from '$lib/motion';
  import { matches, recent, tabNames, type Entry, type Tab } from './emoji.svelte';
  import type { Emoji } from './reactions.svelte';

  // The sheet's scrolling grid: recent picks first, then every group, or the
  // search results while there's a query. groups is undefined while loading.
  let {
    groups,
    failed,
    query,
    mine,
    onpick,
    active = $bindable('smileys'),
  }: {
    groups?: [Tab, Entry[]][];
    failed: boolean;
    query: string;
    mine?: Emoji;
    onpick: (emoji: Emoji) => void;
    active?: Tab;
  } = $props();

  let scroller: HTMLDivElement;

  const searching = $derived(query.trim() !== '');
  const entries = $derived(new Map(groups?.flatMap(([, list]) => list.map((e) => [e[0], e] as const))));
  const found = $derived(searching && groups ? groups.flatMap(([, list]) => list).filter((e) => matches(e, query)) : []);

  const label = (emoji: Emoji) => {
    const entry = entries.get(emoji);
    return entry ? (i18n.lang === 'id' ? entry[2] : entry[1]) : emoji;
  };

  /** Scrolls to a group's start. */
  export function jump(tab: Tab) {
    const section = scroller.querySelector<HTMLElement>(`[data-tab="${tab}"]`);
    if (section) scroller.scrollTo({ top: section.offsetTop, behavior: still() ? 'auto' : 'smooth' });
    active = tab;
  }

  // The group at the top of the view lights up its tab.
  function spy() {
    let current: Tab = 'smileys';
    for (const section of scroller.querySelectorAll<HTMLElement>('[data-tab]')) {
      if (section.offsetTop - scroller.scrollTop <= 1) current = section.dataset.tab as Tab;
    }
    active = current;
  }
</script>

{#snippet cell(emoji: Emoji)}
  <button type="button" class:on={mine === emoji} aria-label={label(emoji)} aria-pressed={mine === emoji} onclick={() => onpick(emoji)}
    >{emoji}</button
  >
{/snippet}

<div class="scroll" bind:this={scroller} onscroll={spy}>
  {#if searching && groups}
    {#if found.length}
      <div class="grid">
        {#each found as e (e[0])}{@render cell(e[0])}{/each}
      </div>
    {:else}
      <p class="note">{i18n.t('emojiNone')}</p>
    {/if}
  {:else}
    {#if recent.list.length}
      <section>
        <h3>{i18n.t('emojiRecent')}</h3>
        <div class="grid">
          {#each recent.list as emoji (emoji)}{@render cell(emoji)}{/each}
        </div>
      </section>
    {/if}
    {#if groups}
      {#each groups as [tab, list] (tab)}
        <section data-tab={tab}>
          <h3>{i18n.t(tabNames[tab])}</h3>
          <div class="grid">
            {#each list as e (e[0])}{@render cell(e[0])}{/each}
          </div>
        </section>
      {/each}
    {:else}
      <p class="note" role="status">{i18n.t(failed ? 'emojiFailed' : 'emojiLoading')}</p>
    {/if}
  {/if}
</div>

<style>
  .scroll {
    position: relative;
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    scrollbar-width: none;
    overscroll-behavior: contain;
    display: flex;
    flex-direction: column;
  }

  .scroll > * {
    flex-shrink: 0;
  }

  h3 {
    padding: var(--spacing-s) var(--spacing-s) var(--spacing-2xs);
    font-size: var(--text-s);
    font-weight: var(--weight-bold);
    color: var(--color-muted);
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, var(--size-touch));
    justify-content: center;
  }

  .grid button {
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    font-size: var(--text-xl);
    line-height: var(--leading-none);
  }

  .grid button.on {
    background: var(--color-accent-soft);
  }

  .note {
    padding: var(--spacing-l) var(--spacing-m);
    text-align: center;
    color: var(--color-muted);
  }
</style>
