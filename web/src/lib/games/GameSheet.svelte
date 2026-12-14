<script lang="ts">
  import Sheet from '$lib/chat/Sheet.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import type { GameKind } from '$lib/realtime/protocol';
  import { tokens } from '$design';
  import { games } from './games.svelte';
  import { gameAbout, gameIcons, gameNames, kinds, talkKinds, tally } from './names';

  // "Main bareng": the games, each with your score in it. Picking one asks them.
  let { onclose }: { onclose: () => void } = $props();

  // A Ngobrol game still going holds off the others: finish or stop it first.
  const busy = $derived(games.view.phase === 'talk');

  function pick(kind: GameKind) {
    games.invite(kind);
    onclose();
  }
</script>

<Sheet id="games-title" title={i18n.t('gamesTitle')} {onclose}>
  {#snippet text()}
    <p>{i18n.t('gamesAsk')}</p>
    <p class="score"><span>{i18n.t('gameScore')}</span><b>{tally(games.view.wins)}</b></p>
  {/snippet}
  {#if busy}<p class="busy" role="status">{i18n.t('gamesBusy')}</p>{/if}
  <h3>{i18n.t('gamesDuel')}</h3>
  {#each kinds as kind (kind)}
    <button class="game" type="button" disabled={busy} onclick={() => pick(kind)}>
      <span class="icon"><Icon name={gameIcons[kind]} size={tokens.size.iconL} /></span>
      <span class="text">
        <b>{gameNames[kind]}</b>
        <span>{i18n.t(gameAbout[kind])}</span>
      </span>
      <span class="tally" aria-label={i18n.t('gameScoreOf', { score: tally(games.view.each?.[kind]) })}>{tally(games.view.each?.[kind])}</span>
    </button>
  {/each}
  <h3>{i18n.t('gamesTalk')}</h3>
  {#each talkKinds as kind (kind)}
    <button class="game talk" type="button" disabled={busy} onclick={() => pick(kind)}>
      <span class="icon"><Icon name={gameIcons[kind]} /></span>
      <span class="text">
        <b>{gameNames[kind]}</b>
        <span>{i18n.t(gameAbout[kind])}</span>
      </span>
    </button>
  {/each}
</Sheet>

<style>
  .score {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
  }

  .score b {
    color: var(--color-text);
    font: var(--weight-bold) var(--text-xl) / var(--leading-tight) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  h3 {
    margin: 0 var(--spacing-s);
    color: var(--color-muted);
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
  }

  .game {
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
    padding: var(--spacing-s) var(--spacing-m);
    border-radius: var(--radius-in-sheet);
    border: 1px solid var(--color-accent-line);
    background: var(--color-accent-soft);
    text-align: left;
  }

  .game.talk {
    padding-block: var(--spacing-s);
    border-color: transparent;
    background: var(--color-fill);
  }

  .game.talk b {
    font: var(--weight-bold) var(--text-m) / var(--leading-tight) var(--font-body);
  }

  .game:disabled {
    opacity: 0.5;
    cursor: default;
  }

  .busy {
    margin: 0 var(--spacing-s);
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .icon {
    display: flex;
    color: var(--color-accent-text);
  }

  .text {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  .text b {
    font: var(--weight-bold) var(--text-l) / var(--leading-tight) var(--font-display);
  }

  .text span {
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .tally {
    flex-shrink: 0;
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
    font-variant-numeric: tabular-nums;
  }
</style>
