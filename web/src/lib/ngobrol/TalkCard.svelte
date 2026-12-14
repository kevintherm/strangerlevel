<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';
  import { gameIcons, gameNames } from '$lib/games/names';
  import type { TalkCard } from './ngobrol.svelte';
  import RateBody from './RateBody.svelte';
  import SameBody from './SameBody.svelte';
  import ThisOrBody from './ThisOrBody.svelte';
  import TruthsBody from './TruthsBody.svelte';

  // A Ngobrol game in the chat. Kept cards are finished rounds: no buttons.
  let { card }: { card: TalkCard } = $props();

  const t = $derived(card.talk);
  const pill = $derived.by(() => {
    if (card.over || card.kept) return i18n.t('gameDone');
    if (card.kind === 'thisor') return `${t.round} / ${t.rounds}`;
    if (card.kind === 'same' || card.kind === 'rate') return i18n.t('gameRound', { n: t.round, of: t.rounds ?? 0 });
    if (t.write) return i18n.t(t.lines ? 'talkTheyGuess' : 'talkYouWrite');
    return i18n.t(t.lines ? 'talkYouGuess' : 'talkTheyWrite');
  });
</script>

<section class="card" aria-label={gameNames[card.kind]} in:rise|global>
  <div class="head">
    <span class="icon"><Icon name={gameIcons[card.kind]} /></span>
    <h3>{gameNames[card.kind]}</h3>
    <span class="pill">{pill}</span>
  </div>
  {#if card.kind === 'same'}
    <SameBody {card} />
  {:else if card.kind === 'thisor'}
    <ThisOrBody {card} />
  {:else if card.kind === 'rate'}
    <RateBody {card} />
  {:else}
    <TruthsBody {card} />
  {/if}
</section>

<style>
  .card {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    margin: var(--spacing-xs) 0;
    padding: var(--spacing-m);
    border-radius: var(--radius-xl);
    background: var(--color-surface);
    border: 1px solid var(--color-accent-line);
  }

  .head {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
  }

  .icon {
    display: flex;
    color: var(--color-accent-text);
  }

  h3 {
    flex: 1;
    min-width: 0;
    font: var(--weight-bold) var(--text-m) / var(--leading-tight) var(--font-display);
  }

  .pill,
  .card :global(.badge) {
    flex-shrink: 0;
    padding: var(--spacing-2xs) var(--spacing-s);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    color: var(--color-muted);
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
  }

  /* Shared by the three bodies. Rows sit inside the card: xl minus its m padding. */
  .card :global(.big) {
    font: var(--weight-bold) var(--text-xl) / var(--leading-tight) var(--font-display);
  }

  .card :global(.note) {
    color: var(--color-muted);
    font-size: var(--text-xs);
  }

  .card :global(.row) {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--spacing-xs);
    padding: var(--spacing-s) var(--spacing-m);
    border-radius: var(--radius-quote);
    background: var(--color-fill);
  }

  .card :global(.pair) {
    display: flex;
    gap: var(--spacing-xs);
  }

  .card :global(.pair > *) {
    flex: 1;
  }

  .card :global(.act) {
    height: var(--size-button-m);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-quote);
    background: var(--color-fill);
    font-weight: var(--weight-bold);
  }

  .card :global(.act.fill) {
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-m) / var(--leading-none) var(--font-display);
  }

  .card :global(.wait) {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    color: var(--color-muted);
    font-size: var(--text-s);
  }
</style>
