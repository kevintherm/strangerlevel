<script lang="ts">
  import { tick } from 'svelte';
  import { tokens } from '$design';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import Card from './Card.svelte';
  import { chat } from './chat.svelte';
  import Countdown from './Countdown.svelte';
  import Message from './Message.svelte';
  import { mood, moodNames } from '$lib/mood/mood.svelte';
  import { levelName, unlockAt } from './levels';
  import LockNote from './LockNote.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { plainMessages } from '$lib/realtime/protocol';
  import OfferCard from '$lib/contacts/OfferCard.svelte';
  import { contacts } from '$lib/contacts/contacts.svelte';
  import InviteCard from '$lib/games/InviteCard.svelte';
  import ResultCard from '$lib/games/ResultCard.svelte';
  import { games } from '$lib/games/games.svelte';
  import TalkCard from '$lib/ngobrol/TalkCard.svelte';
  import { ngobrol } from '$lib/ngobrol/ngobrol.svelte';
  import { call } from '$lib/call/call.svelte';
  import PastCard from '$lib/call/PastCard.svelte';
  import RingCard from '$lib/call/RingCard.svelte';

  let { onlock }: { onlock: () => void } = $props();

  let list: HTMLElement;
  let atEnd = true;

  const endings = {
    left: ['endedLeft', 'endedBody'],
    gone: ['endedGone', 'endedBody'],
    self: ['endedSelf', 'endedBody'],
    blocked: ['endedBlocked', 'endedBodyBlocked'],
    reported: ['endedReported', 'endedBodyReported'],
  } as const;
  const [endedTitle, endedBody] = $derived(endings[chat.ended || 'left']);
  const startedAt = $derived(
    new Date(chat.startedAt).toLocaleTimeString(i18n.lang, { hour: '2-digit', minute: '2-digit' }),
  );
  // Saving each other: the card sits where it was asked. Once the chat ended,
  // only "saved" is left to show (its name field).
  // While it waits (asked, request) it floats over the composer instead.
  const offer = $derived(contacts.offer === 'saved');
  // The card follows the last item from before the ask, so messages sent
  // after it (or still sending) go under it, and it never has to move.
  const before = $derived.by(() => {
    const newer = chat.items.findIndex((i) => i.kind !== 'level' && (i.seq === 0 || i.seq > contacts.after));
    return chat.items[(newer === -1 ? chat.items.length : newer) - 1]?.key ?? '';
  });
  const lastCall = $derived((call.view.past?.length ?? 0) - 1);
  const [awayBefore, awayAfter] = $derived(i18n.t('awayBody').split('{time}'));

  // Follow new messages, unless the person scrolled up to read.
  $effect.pre(() => {
    void chat.items.length;
    void chat.awayUntil;
    void chat.phase;
    void games.view; // a game card appearing or growing
    void call.view;
    if (!list) return;
    const nearEnd = list.scrollHeight - list.scrollTop - list.clientHeight < list.clientHeight / 3;
    if (nearEnd) tick().then(() => list.scrollTo({ top: list.scrollHeight }));
  });

  // The keyboard opening makes the list shorter: keep the latest messages in view.
  $effect(() => {
    const keep = new ResizeObserver(() => atEnd && list.scrollTo({ top: list.scrollHeight }));
    keep.observe(list);
    return () => keep.disconnect();
  });
  const track = () => (atEnd = list.scrollHeight - list.scrollTop - list.clientHeight < tokens.spacing.l);
</script>

<div class="list" bind:this={list} role="log" aria-live="polite" onscroll={track}>
  <p class="system">{startedAt}</p>
  <p class="system under"><Icon name="unlock" size={tokens.size.iconS} />{i18n.t('plainNote', { n: plainMessages })}</p>
  {#if chat.wide}
    <p class="system wide">{i18n.t('metWide', { mood: i18n.t(moodNames[mood.current]) })}</p>
  {/if}
  {#if offer && !before}<OfferCard />{/if}
  {#each games.played.filter((p) => !p.after) as played (played.key)}<ResultCard {played} last={played === games.played.at(-1)} />{/each}
  {#each ngobrol.at('') as card (card.key)}<TalkCard {card} />{/each}
  {#each call.past('') as p (p.i)}<PastCard ms={p.ms} last={p.i === lastCall} />{/each}
  {#each chat.items as item (item.key)}
    {#if item.kind !== 'level'}
      <Message {item} />
      {#if item.seq === plainMessages}<LockNote onopen={onlock} />{/if}
    {:else}
      {@const unlock = unlockAt(item.level)}
      <Card
        icon={unlock?.icon ?? 'heart'}
        title={i18n.t('levelUpTitle', { name: i18n.t(levelName(item.level)) })}
      >
        {#snippet body()}
          {#if unlock}{i18n.t('levelUpBody', { unlock: i18n.t(unlock.text) })}{/if}
          {#if item.level === 2}<span class="line">{i18n.t('levelUpContacts')}</span>{/if}
        {/snippet}
      </Card>
    {/if}
    {#if offer && item.key === before}<OfferCard />{/if}
    {#each games.played.filter((p) => p.after === item.key) as played (played.key)}
      <ResultCard {played} last={played === games.played.at(-1)} />
    {/each}
    {#each ngobrol.at(item.key) as card (card.key)}<TalkCard {card} />{/each}
    {#each call.past(item.key) as p (p.i)}<PastCard ms={p.ms} last={p.i === lastCall} />{/each}
  {/each}

  {#if chat.phase === 'chat' && (games.view.phase === 'asked' || (games.live && !games.shown))}
    <InviteCard />
  {/if}
  {#if chat.phase === 'chat' && call.ringing && !call.audioOnly && (call.view.by === 'them' || !call.shown)}<RingCard />{/if}


  {#if chat.phase === 'chat' && chat.awayUntil}
    <Card title={i18n.t('awayTitle')}>
      {#snippet body()}{awayBefore}<Countdown until={chat.awayUntil} />{awayAfter}{/snippet}
      <button class="outline" type="button" onclick={() => chat.findNew()}>{i18n.t('findNewInstead')}</button>
    </Card>
  {/if}

  {#if chat.phase === 'ended'}
    <Card title={i18n.t(endedTitle)} body={i18n.t(endedBody)} />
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

  /* Rule 2: nothing in a scrolling flex column may shrink. */
  .list > :global(*) {
    flex-shrink: 0;
  }

  /* Pushes a short conversation to the bottom, by the composer. */
  .list > :first-child {
    margin-top: auto;
  }

  .system {
    margin: var(--spacing-2xs) var(--spacing-s) var(--spacing-xs);
    text-align: center;
    color: var(--color-muted);
    font-size: var(--text-xs);
  }

  /* Right under the time the chat started. */
  .system.under {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--spacing-2xs);
  }

  .system:is(.wide, .under) {
    margin-top: calc(-1 * var(--spacing-xs));
  }

  .line {
    display: block;
  }

  .outline {
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    border: 1.5px solid var(--color-border);
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-body);
  }
</style>
