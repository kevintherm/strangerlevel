<script lang="ts">
  import { partnerName } from '$lib/contacts/partner.svelte';
  import { chat } from '$lib/chat/chat.svelte';
  import Flag from '$lib/components/Flag.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { tokens } from '$design';
  import { secondsLeft } from './clock.svelte';
  import { games } from './games.svelte';
  import { gameNames, tally } from './names';

  // Who plays whom, the score so far, then 3, 2, 1.
  const time = secondsLeft();
  const v = $derived(games.view);
  const count = $derived(Math.max(1, time.left));
</script>

<div class="versus">
  <div class="head">
    <h1>{gameNames[v.kind ?? 'doodle']}</h1>
    <p>{i18n.t(v.kind === 'chain' ? 'gameChainHow' : v.kind === 'quiz' ? 'gameQuizHow' : v.kind === 'four' ? 'gameFourHow' : v.kind === 'wordle' ? 'gameWordleHow' : 'gameDoodleHow')}</p>
  </div>
  <div class="faces">
    <div class="side">
      <span class="face me"><Icon name="person" size={tokens.size.iconL * 2} /></span>
      <b>{i18n.t('gameYou')}</b>
    </div>
    <span class="vs">vs</span>
    <div class="side">
      <span class="face them">?{#if chat.country}<span class="flag"><Flag country={chat.country} /></span>{/if}</span>
      <b>{partnerName()}</b>
    </div>
  </div>
  <div class="score">
    <span class="label">{i18n.t('gameScore')}</span>
    <b>{tally(v.wins)}</b>
  </div>
  <div class="count">
    <span class="label">{i18n.t('gameStartsIn')}</span>
    {#key count}<span class="ring" role="timer">{count}</span>{/key}
  </div>
</div>

<style>
  .versus {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--spacing-xl);
    padding: var(--spacing-2xl) var(--layout-gutter);
    text-align: center;
  }

  h1 {
    font: var(--weight-bold) var(--text-2xl) / var(--leading-tight) var(--font-display);
  }

  p,
  .label {
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .faces {
    display: flex;
    align-items: center;
    gap: var(--layout-gutter);
  }

  .side {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--spacing-s);
  }

  .face {
    position: relative;
    display: grid;
    place-items: center;
    width: var(--size-versus);
    height: var(--size-versus);
    border-radius: var(--radius-pill);
  }

  .me {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .them {
    background: var(--color-surface2);
    border: 2px solid var(--color-border);
    color: var(--color-muted);
    font: var(--weight-bold) var(--text-3xl) / var(--leading-none) var(--font-display);
  }

  .flag {
    position: absolute;
    right: calc(-1 * var(--spacing-2xs));
    bottom: calc(-1 * var(--spacing-2xs));
    width: var(--size-chip);
    height: var(--size-chip);
    border-radius: var(--radius-pill);
    border: var(--size-swatch) solid var(--color-bg);
    background: var(--color-bg);
  }

  .vs {
    color: var(--color-muted);
    font: var(--weight-bold) var(--text-xl) / var(--leading-none) var(--font-display);
  }

  .score,
  .count {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--spacing-2xs);
  }

  .score b {
    font: var(--weight-bold) var(--text-3xl) / var(--leading-tight) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  .ring {
    display: grid;
    place-items: center;
    width: var(--size-count-in);
    height: var(--size-count-in);
    border-radius: var(--radius-pill);
    border: var(--size-ring) solid var(--color-accent);
    color: var(--color-accent-text);
    font: var(--weight-bold) var(--text-3xl) / var(--leading-none) var(--font-display);
    animation: beat var(--duration-slow) var(--easing-spring);
  }

  @keyframes beat {
    from {
      transform: scale(0.7);
      opacity: 0;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .ring {
      animation: none;
    }
  }
</style>
