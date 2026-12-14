<script lang="ts">
  import { onMount, tick } from 'svelte';
  import Glass from '$lib/chat/Glass.svelte';
  import { talking } from '$lib/chat/talk.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim } from '$lib/motion';
  import EmojiGrid from './EmojiGrid.svelte';
  import EmojiTabs from './EmojiTabs.svelte';
  import { load, recent, type Entry, type Tab } from './emoji.svelte';
  import { reactions, type Emoji } from './reactions.svelte';

  // "+" in the reaction picker: every emoji, in a sheet. One tap reacts with
  // it; the one already picked takes it back.
  let { seq }: { seq: number } = $props();

  let groups = $state<[Tab, Entry[]][]>();
  let failed = $state(false);
  let query = $state('');
  let active = $state<Tab>('smileys');
  let grid: EmojiGrid;
  let dialog: HTMLDivElement;

  const mine = $derived(reactions.of(seq).me);

  onMount(() => {
    dialog.focus();
    load().then(
      (all) => (groups = all),
      () => (failed = true),
    );
  });

  const close = () => (reactions.all = 0);

  function pick(emoji: Emoji) {
    recent.add(emoji);
    talking.now.react(seq, mine === emoji ? undefined : emoji);
  }

  async function jump(tab: Tab) {
    query = '';
    // Once the full grid is back in place of the results.
    await tick();
    grid.jump(tab);
  }
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && close()} />

<div class="scrim" aria-hidden="true" onclick={close} transition:dim></div>
<Glass edge="sheet" class="emoji" enter="up" exit>
  <div class="dialog" role="dialog" aria-modal="true" aria-label={i18n.t('emojiAll')} tabindex="-1" bind:this={dialog}>
    <label class="search">
      <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true"><path d="M11 18a7 7 0 1 0 0-14 7 7 0 0 0 0 14zM20 20l-4-4" /></svg>
      <input type="search" placeholder={i18n.t('emojiSearch')} aria-label={i18n.t('emojiSearch')} enterkeyhint="search" bind:value={query} />
    </label>
    <EmojiGrid bind:this={grid} bind:active {groups} {failed} {query} {mine} onpick={pick} />
    <EmojiTabs {active} onjump={jump} />
  </div>
</Glass>

<style>
  .scrim {
    position: absolute;
    inset: 0;
    background: var(--color-scrim);
    z-index: var(--layer-overlay);
  }

  :global(.glass.emoji) {
    height: var(--size-emoji-sheet);
    max-height: calc(100% - var(--spacing-3xl));
    display: flex;
  }

  .dialog {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xs);
    outline: none;
  }

  /* A 44px pill, inset so it sits concentric with the sheet's corner. */
  .search {
    flex-shrink: 0;
    margin: var(--spacing-2xs) var(--spacing-2xs) 0;
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    color: var(--color-muted);
  }

  .search svg {
    flex-shrink: 0;
  }

  input {
    flex: 1;
    min-width: 0;
    height: 100%;
    background: none;
    border: none;
    color: var(--color-text);
    font-size: var(--text-m);
  }

  input::placeholder {
    color: var(--color-muted);
  }

  input:focus {
    outline: none;
  }

  .search:focus-within {
    outline: 2px solid var(--color-accent-text);
  }
</style>
