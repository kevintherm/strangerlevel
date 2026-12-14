<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { named } from '$lib/games/names';
  import { tokens } from '$design';
  import Reactable from '$lib/reactions/Reactable.svelte';
  import { answers } from './answers.svelte';
  import { ngobrol, type TalkCard } from './ngobrol.svelte';

  // Same Question: both answer, then both answers open at once.
  let { card }: { card: TalkCard } = $props();

  const t = $derived(card.talk);
  const open = $derived(!card.kept && !card.over);
  const last = $derived(t.round === t.rounds);
  const mineText = $derived(ngobrol.text(t.mine));
  const theirText = $derived(ngobrol.text(t.theirs));

  $effect(() => {
    answers.set(t.mineRef, 'me', mineText);
    answers.set(t.theirRef, 'them', theirText);
  });

  function answer() {
    ngobrol.answering = true;
    document.getElementById('chat-input')?.focus();
  }
</script>

<p class="big">{named(t.question)}</p>
{#if t.theirs}
  <div class="answers">
    <Reactable seq={t.mineRef ?? 0} from="me" fill>
      <div class="said mine"><span>{i18n.t('gameYou')}</span><p>{mineText}</p></div>
    </Reactable>
    <Reactable seq={t.theirRef ?? 0} from="them" fill>
      <div class="said"><span>{i18n.t('gameThem')}</span><p>{theirText}</p></div>
    </Reactable>
  </div>
  {#if open && t.next.me}
    <p class="wait" role="status">{i18n.t('talkWaitNext')}</p>
  {:else if open}
    {#if t.next.them}<p class="note" role="status">{i18n.t('talkTheyNext')}</p>{/if}
    <div class="pair">
      <button class="act" type="button" onclick={() => ngobrol.stop()}>{i18n.t('gameQuit')}</button>
      <button class="act fill" type="button" onclick={() => ngobrol.next()}>{i18n.t(last ? 'talkFinish' : 'talkNext')}</button>
    </div>
  {/if}
{:else if open}
  <div class="answers">
    <div class="row">
      <b>{i18n.t('gameYou')}</b>
      {#if t.mine}
        <span class="done"><Icon name="lock" size={tokens.size.iconS} />{i18n.t('talkAnswered')}</span>
      {:else if ngobrol.answering}
        <span>{i18n.t('talkTyping')}</span>
      {:else}
        <button class="act fill small" type="button" onclick={answer}>{i18n.t('talkAnswer')}</button>
      {/if}
    </div>
    <div class="row">
      <b>{i18n.t('gameThem')}</b>
      {#if t.answered.them}
        <span class="done"><Icon name="lock" size={tokens.size.iconS} />{i18n.t('talkAnswered')}</span>
      {:else}
        <span>{i18n.t('talkNotYet')}</span>
      {/if}
    </div>
  </div>
  <p class="note">{i18n.t('talkTogether')}</p>
  <button class="act" type="button" onclick={() => ngobrol.stop()}>{i18n.t('gameQuit')}</button>
{:else}
  <p class="note">{i18n.t('talkStopped')}</p>
{/if}

<style>
  .answers {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .row span,
  .said span {
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  /* An opened answer: who, then what they wrote. Inside the card: xl minus its padding. */
  .said {
    padding: var(--spacing-s) var(--spacing-m);
    border-radius: var(--radius-quote);
    background: var(--color-fill);
  }

  .said.mine {
    background: var(--color-accent-soft);
  }

  .said span {
    font-weight: var(--weight-bold);
  }

  .said p {
    overflow-wrap: anywhere;
  }

  .row .done {
    display: flex;
    align-items: center;
    gap: var(--spacing-2xs);
    color: var(--color-accent-text);
    font-weight: var(--weight-bold);
  }

  .small {
    height: var(--size-touch);
  }
</style>
