<script lang="ts">
  import { tick } from 'svelte';
  import { tokens } from '$design';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import Card from './Card.svelte';
  import { chat } from './chat.svelte';
  import Countdown from './Countdown.svelte';
  import { rise } from '$lib/motion';
  import Reactable from '$lib/reactions/Reactable.svelte';
  import VoiceBubble from '$lib/voice/VoiceBubble.svelte';
  import { levelName, unlockAt } from './levels';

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
  const [awayBefore, awayAfter] = $derived(i18n.t('awayBody').split('{time}'));
  // Bubbles grow out of their tail corner.
  const tail = { me: 'right bottom', them: 'left bottom' };

  // Follow new messages, unless the person scrolled up to read.
  $effect.pre(() => {
    void chat.items.length;
    void chat.awayUntil;
    void chat.phase;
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
  {#each chat.items as item (item.key)}
    {#if item.kind === 'msg'}
      {#if item.state === 'failed'}
        <button class="bubble me failed" type="button" onclick={() => chat.retry(item.key)} in:rise|global={tail.me}>
          {item.text}
          <span class="note">{i18n.t('failed')}</span>
        </button>
      {:else if item.state === 'blocked'}
        <p class="bubble me failed" in:rise|global={tail.me}>
          {item.text}
          <span class="note">{i18n.t('filtered')}</span>
        </p>
      {:else}
        <!-- The same element from sending to sent, so a message rises in once. -->
        <Reactable seq={item.seq} from={item.from}>
          <p class="bubble {item.from} full" class:sending={item.state === 'sending'}>{item.text}</p>
        </Reactable>
      {/if}
    {:else if item.kind === 'voice'}
      <Reactable seq={item.seq} from={item.from}>
        <VoiceBubble {item} onretry={() => chat.retry(item.key)} />
      </Reactable>
    {:else}
      {@const unlock = unlockAt(item.level)}
      <Card
        icon={unlock?.icon ?? 'heart'}
        title={i18n.t('levelUpTitle', { name: i18n.t(levelName(item.level)) })}
        body={unlock ? i18n.t('levelUpBody', { unlock: i18n.t(unlock.text) }) : ''}
      />
    {/if}
  {/each}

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

  .bubble {
    max-width: 78%;
    padding: var(--spacing-xs) var(--spacing-m);
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-bubble) var(--radius-xs);
    background: var(--color-surface2);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    text-align: start;
    transition: opacity var(--duration-base) var(--easing-standard);
  }

  .me {
    align-self: flex-end;
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-xs) var(--radius-bubble);
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .them {
    align-self: flex-start;
  }

  /* Inside a Reactable, which already holds it to 78%. */
  .full {
    max-width: 100%;
  }

  .sending {
    opacity: 0.6;
  }

  .failed {
    background: var(--color-surface2);
    color: var(--color-text);
    border: 1px solid var(--color-danger);
  }

  .note {
    display: block;
    margin-top: var(--spacing-2xs);
    color: var(--color-danger);
    font: var(--text-xs) / var(--leading-normal) var(--font-body);
  }

  .outline {
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    border: 1.5px solid var(--color-border);
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-body);
  }
</style>
