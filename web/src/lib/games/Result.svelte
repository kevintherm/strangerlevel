<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { tokens } from '$design';
  import { games } from './games.svelte';
  import { gameNames, tally } from './names';

  // After the game: who won, the points, the score between you two, and a
  // rematch in one tap. height: how much the buttons take from the bottom,
  // so their chat messages pop above them, not over them.
  let { height = $bindable(0) }: { height?: number } = $props();

  const v = $derived(games.view);
  const won = $derived(v.result === 'win');
  const title = $derived(v.result === 'win' ? 'gameWon' : v.result === 'lose' ? 'gameLost' : 'gameTie');
</script>

<div class="result">
  <div class="head">
    {#if won}<span class="trophy"><Icon name="trophy" size={tokens.size.iconL * 2} /></span>{/if}
    <h1>{i18n.t(title)}</h1>
    <p>{gameNames[v.kind ?? 'doodle']}</p>
  </div>
  {#if v.kind === 'doodle' || v.kind === 'quiz'}
    <div class="points">
      <div><span>{i18n.t('gameYou')}</span><b class="mine">{v.points.me}</b></div>
      <div><span>{i18n.t('gameThem')}</span><b>{v.points.them}</b></div>
    </div>
  {/if}
  <div class="score">
    <span>{i18n.t('gameScore')}</span>
    <b>{tally(v.wins)}{#if won}<em>+1</em>{/if}</b>
    {#if (v.streak ?? 0) > 1}<strong>{i18n.t('gameStreak', { n: v.streak ?? 0 })}</strong>{/if}
  </div>
</div>
<div class="actions" bind:offsetHeight={height}>
  {#if v.rematch.them && !v.rematch.me}
    <p class="ask" role="status"><span class="dot"></span>{i18n.t('gameTheyRematch')}</p>
  {:else if v.rematch.me}
    <p class="ask" role="status">{i18n.t('gameWaitRematch')}</p>
  {/if}
  <button class="primary" type="button" disabled={!!v.rematch.me} onclick={() => games.rematch()}>{i18n.t('gameRematch')}</button>
  <button class="quiet" type="button" onclick={() => games.close()}>{i18n.t('gameBackToChat')}</button>
</div>

<style>
  .result {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--spacing-l);
    padding: var(--spacing-3xl) var(--layout-gutter) 0;
    text-align: center;
  }

  .head,
  .score {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--spacing-xs);
  }

  .trophy,
  .mine,
  strong {
    color: var(--color-accent-text);
  }

  h1 {
    font: var(--weight-bold) var(--text-2xl) / var(--leading-tight) var(--font-display);
  }

  p,
  span {
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .points {
    align-self: stretch;
    display: flex;
    padding: var(--spacing-m);
    border-radius: var(--radius-xl);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
  }

  .points div {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  .points div + div {
    border-left: 1px solid var(--color-border);
  }

  b {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    font: var(--weight-bold) var(--text-2xl) / var(--leading-tight) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  .score b {
    font-size: var(--text-3xl);
  }

  em {
    padding: var(--spacing-2xs) var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-display);
    font-style: normal;
  }

  .actions {
    position: absolute;
    left: var(--spacing-m);
    right: var(--spacing-m);
    bottom: var(--spacing-m);
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
  }

  .ask {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--spacing-xs);
  }

  .dot {
    width: var(--spacing-xs);
    height: var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-online);
  }

  button {
    height: var(--size-button-m);
    border-radius: var(--radius-pill);
    font-weight: var(--weight-bold);
  }

  .primary {
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }

  .primary:disabled {
    opacity: 0.5;
  }

  .quiet {
    background: var(--color-fill);
  }
</style>
