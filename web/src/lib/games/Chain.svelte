<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { games } from './games.svelte';

  // Word Chain's board: the last words, newest at the bottom with its last
  // letter underlined, and the letter the next word starts with.
  const v = $derived(games.view);
  const recent = $derived((v.words ?? []).slice(-5));
  const letter = $derived((v.letter ?? '').toUpperCase());
</script>

<div class="chain">
  <ol class="words" aria-label={i18n.t('gameChainWords')}>
    {#each recent as w, i (v.words!.length - recent.length + i)}
      <li class:me={w.me} style:opacity={0.45 + (i + 5 - recent.length) * 0.14}>
        {w.w.slice(0, -1).toUpperCase()}<u>{w.w.slice(-1).toUpperCase()}</u>
      </li>
    {/each}
  </ol>
  <div class="next" role="status">
    {#key letter}<span class="tile">{letter}</span>{/key}
    <b>{i18n.t('gameFromLetter', { letter })}</b>
    <span class="rule">{games.refused ? i18n.t(`gameRefused_${games.refused}`) : i18n.t('gameNoRepeats')}</span>
  </div>
</div>

<style>
  .chain {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xl);
  }

  .words {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    min-height: calc(5 * var(--size-touch));
    justify-content: flex-end;
    list-style: none;
  }

  li {
    align-self: flex-start;
    padding: var(--spacing-xs) var(--spacing-m);
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-bubble) var(--radius-xs);
    background: var(--color-surface2);
    font: var(--weight-bold) var(--text-l) / var(--leading-tight) var(--font-display);
    letter-spacing: var(--tracking-caps);
  }

  li.me {
    align-self: flex-end;
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-xs) var(--radius-bubble);
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  u {
    text-decoration-thickness: var(--size-underline);
    text-underline-offset: var(--spacing-2xs);
  }

  .next {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--spacing-xs);
    text-align: center;
  }

  .tile {
    display: grid;
    place-items: center;
    width: var(--size-letter);
    height: var(--size-letter);
    border-radius: var(--radius-l);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-3xl) / var(--leading-none) var(--font-display);
    animation: beat var(--duration-slow) var(--easing-spring);
  }

  b {
    font: var(--weight-bold) var(--text-l) / var(--leading-tight) var(--font-display);
  }

  .rule {
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  @keyframes beat {
    from {
      transform: scale(0.6);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .tile {
      animation: none;
    }
  }
</style>
