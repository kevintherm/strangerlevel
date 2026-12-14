<script lang="ts">
  import { tick } from 'svelte';
  import { tokens } from '$design';
  import Card from '$lib/chat/Card.svelte';
  import Message from '$lib/chat/Message.svelte';
  import { levelName, unlockAt } from '$lib/chat/levels';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dayLabel, sameDay } from './names';
  import { talk } from './talk.svelte';

  // A contact's chat: kept on the server, so it opens with what was said
  // before, a day at a time, and loads older messages on request.
  let list: HTMLElement;
  let atEnd = true;

  const at = (i: number) => {
    const item = talk.items[i];
    return item && item.kind !== 'level' ? (item.at ?? 0) : 0;
  };

  // Follow new messages, unless the person scrolled up to read. Older pages
  // load above without moving what's on screen.
  let firstKey = '';
  $effect.pre(() => {
    void talk.items.length;
    if (!list) return;
    const key = talk.items[0]?.key ?? '';
    const grewAbove = firstKey && key !== firstKey;
    firstKey = key;
    const fromEnd = list.scrollHeight - list.scrollTop;
    if (grewAbove) tick().then(() => (list.scrollTop = list.scrollHeight - fromEnd));
    else if (atEnd || fromEnd - list.clientHeight < list.clientHeight / 3) tick().then(() => list.scrollTo({ top: list.scrollHeight }));
  });

  $effect(() => {
    const keep = new ResizeObserver(() => atEnd && list.scrollTo({ top: list.scrollHeight }));
    keep.observe(list);
    return () => keep.disconnect();
  });

  const track = () => (atEnd = list.scrollHeight - list.scrollTop - list.clientHeight < tokens.spacing.l);
</script>

<div class="list" bind:this={list} role="log" aria-live="polite" onscroll={track}>
  {#if talk.more}
    <button class="older" type="button" onclick={() => talk.older()} disabled={talk.loading}>{i18n.t('olderLoad')}</button>
  {:else}
    <p class="stored"><Icon name="server" size={tokens.size.iconS} />{i18n.t('storedNote')}</p>
  {/if}
  {#each talk.items as item, i (item.key)}
    {#if item.kind !== 'level'}
      {#if at(i) && !sameDay(at(i), at(i - 1) || 0)}<p class="system">{dayLabel(at(i))}</p>{/if}
      <Message {item} />
    {:else}
      {@const unlock = unlockAt(item.level)}
      <Card
        icon={unlock?.icon ?? 'heart'}
        title={i18n.t('levelUpTitle', { name: i18n.t(levelName(item.level)) })}
        body={unlock ? i18n.t('levelUpBody', { unlock: i18n.t(unlock.text) }) : ''}
      />
    {/if}
  {/each}
</div>

<style>
  .list {
    position: absolute;
    inset: 0;
    overflow-y: auto;
    overscroll-behavior: contain;
    scrollbar-width: none;
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xs);
    padding: 0 var(--spacing-m);
  }

  .list > :global(*) {
    flex-shrink: 0;
  }

  .list > :first-child {
    margin-top: auto;
  }

  .stored {
    display: flex;
    align-items: center;
    align-self: center;
    gap: var(--spacing-2xs);
    margin-bottom: var(--spacing-xs);
    padding: var(--spacing-2xs) var(--spacing-s);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    color: var(--color-muted);
    font-size: var(--text-xs);
  }

  .older {
    align-self: center;
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    border: 1.5px solid var(--color-border);
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-body);
  }

  .older:disabled {
    opacity: 0.5;
  }

  .system {
    margin: var(--spacing-xs) var(--spacing-s);
    text-align: center;
    color: var(--color-muted);
    font-size: var(--text-xs);
  }
</style>
