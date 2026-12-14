<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import Canvas from './Canvas.svelte';
  import { games } from './games.svelte';

  // Doodle Duel's board: the word (to the drawer) or the hint, the paper,
  // and this round's wrong guesses. Between rounds, the answer.
  let { ink }: { ink: number } = $props();

  const v = $derived(games.view);
  const pause = $derived(v.phase === 'pause');
  const word = $derived((v.word?.[i18n.lang] ?? '').toUpperCase());
  const hint = $derived([...(v.hint?.[i18n.lang] ?? '')].join(' ').toUpperCase());
  const label = $derived(pause ? (v.solved ? 'gameSolved' : 'gameUnsolved') : v.draw ? 'gameDrawThis' : 'gameGuessThis');
</script>

<div class="doodle">
  <div class="word">
    <span>{i18n.t(label)}</span>
    {#if v.word}<b>{word}</b>{:else}<b class="hint" aria-label={i18n.t('gameHintLetters', { n: hint.replaceAll(' ', '').length })}>{hint}</b>{/if}
  </div>
  <Canvas draw={!!v.draw && v.phase === 'play'} {ink} label={i18n.t(v.draw ? 'gameYourDrawing' : 'gameTheirDrawing')} />
  {#if v.guesses?.length}
    <div class="guesses">
      <span>{i18n.t(v.draw ? 'gameTheirGuesses' : 'gameYourGuesses')}</span>
      {#each v.guesses as g, i (i)}
        <span class="chip">{g.text}{#if g.close}<em>{i18n.t('gameClose')}</em>{/if}</span>
      {/each}
    </div>
  {/if}
</div>

<style>
  .doodle {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
  }

  .word {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: var(--spacing-xs);
    padding: 0 var(--spacing-xs);
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  b {
    color: var(--color-accent-text);
    font: var(--weight-bold) var(--text-xl) / var(--leading-tight) var(--font-display);
    letter-spacing: var(--tracking-caps);
    text-align: right;
  }

  .guesses {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--spacing-xs);
    padding: 0 var(--spacing-xs);
    color: var(--color-muted);
    font-size: var(--text-xs);
  }

  .chip {
    display: flex;
    align-items: center;
    gap: var(--spacing-2xs);
    padding: var(--spacing-2xs) var(--spacing-s);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    color: var(--color-text);
    font-size: var(--text-s);
  }

  em {
    padding: 0 var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
    font-style: normal;
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
  }
</style>
