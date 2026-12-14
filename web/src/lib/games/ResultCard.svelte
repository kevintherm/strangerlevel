<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';
  import { games, type Played } from './games.svelte';
  import { gameIcons, gameNames, tally } from './names';

  // A finished game, left in the chat.
  let { played, last }: { played: Played; last: boolean } = $props();

  const title = $derived(played.result === 'win' ? 'gameWonCard' : played.result === 'lose' ? 'gameLostCard' : 'gameTie');
</script>

<section class="card" aria-label={gameNames[played.kind]} in:rise|global>
  <div class="head">
    <span class="icon"><Icon name={gameIcons[played.kind]} /></span>
    <h2>{gameNames[played.kind]}</h2>
    <span class="done">{i18n.t('gameDone')}</span>
  </div>
  <p class="big">{i18n.t(title)}</p>
  {#if played.kind === 'doodle' || played.kind === 'quiz'}
    <div class="points">
      <div class="me"><span>{i18n.t('gameYou')}</span><b>{played.points.me}</b></div>
      <div><span>{i18n.t('gameThem')}</span><b>{played.points.them}</b></div>
    </div>
  {/if}
  <p class="score"><span>{i18n.t('gameScore')}</span><b>{tally(played.wins)}</b></p>
  {#if last && games.view.phase === 'over'}
    <button type="button" onclick={() => { games.rematch(); games.shown = true; }}>{i18n.t('gameRematch')}</button>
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

  h2 {
    flex: 1;
    min-width: 0;
    font: var(--weight-bold) var(--text-m) / var(--leading-tight) var(--font-display);
  }

  .done {
    padding: var(--spacing-2xs) var(--spacing-s);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    color: var(--color-muted);
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
  }

  .big {
    font: var(--weight-bold) var(--text-xl) / var(--leading-tight) var(--font-display);
  }

  .points {
    display: flex;
    gap: var(--spacing-xs);
  }

  .points div {
    flex: 1;
    display: flex;
    flex-direction: column;
    padding: var(--spacing-xs) var(--spacing-m);
    border-radius: var(--radius-quote);
    background: var(--color-fill);
  }

  .points .me {
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }

  span {
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  b {
    font: var(--weight-bold) var(--text-xl) / var(--leading-tight) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  .score {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .score b {
    font-size: var(--text-l);
  }

  button {
    height: var(--size-button-m);
    border-radius: var(--radius-quote);
    background: var(--color-fill);
    font-weight: var(--weight-bold);
  }
</style>
