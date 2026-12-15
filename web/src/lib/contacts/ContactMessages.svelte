<script lang="ts">
  import { tick } from 'svelte';
  import { tokens } from '$design';
  import { call } from '$lib/call/call.svelte';
  import PastCard from '$lib/call/PastCard.svelte';
  import RingCard from '$lib/call/RingCard.svelte';
  import Card from '$lib/chat/Card.svelte';
  import Message from '$lib/chat/Message.svelte';
  import { levelName, unlockAt } from '$lib/chat/levels';
  import Icon from '$lib/components/Icon.svelte';
  import InviteCard from '$lib/games/InviteCard.svelte';
  import ResultCard from '$lib/games/ResultCard.svelte';
  import { games } from '$lib/games/games.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import TalkCard from '$lib/ngobrol/TalkCard.svelte';
  import { ngobrol } from '$lib/ngobrol/ngobrol.svelte';
  import { dayLabel, sameDay } from './names';
  import { talk } from './talk.svelte';

  // A contact's chat: kept on the server, loads older pages on demand, and
  // hosts live games & video calls while both people are online.
  let list: HTMLElement;
  let atEnd = true;
  const lastCall = $derived((call.view.past?.length ?? 0) - 1);

  const at = (i: number) => {
    const item = talk.items[i];
    return item && item.kind !== 'level' ? (item.at ?? 0) : 0;
  };

  let firstKey = '';
  $effect.pre(() => {
    void talk.items.length;
    void games.view;
    void call.view;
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
  {#each games.played.filter((p) => !p.after) as played (played.key)}<ResultCard {played} last={played === games.played.at(-1)} />{/each}
  {#each ngobrol.at('') as card (card.key)}<TalkCard {card} />{/each}
  {#each call.past('') as p (p.i)}<PastCard ms={p.ms} last={p.i === lastCall} />{/each}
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
    {#each games.played.filter((p) => p.after === item.key) as played (played.key)}
      <ResultCard {played} last={played === games.played.at(-1)} />
    {/each}
    {#each ngobrol.at(item.key) as card (card.key)}<TalkCard {card} />{/each}
    {#each call.past(item.key) as p (p.i)}<PastCard ms={p.ms} last={p.i === lastCall} />{/each}
  {/each}

  {#if !talk.gone && (games.view.phase === 'asked' || (games.live && !games.shown))}
    <InviteCard />
  {/if}
  {#if !talk.gone && call.ringing && !call.audioOnly && (call.view.by === 'them' || !call.shown)}
    <RingCard />
  {/if}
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
