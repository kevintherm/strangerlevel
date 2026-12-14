<script lang="ts">
  import { tokens } from '$design';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { unfold } from '$lib/motion';
  import { talking } from './talk.svelte';

  const score = $derived(talking.now.score);
  import { levelName, unlockAt } from './levels';

  // The level and its bar stay the whole chat. Every counted turn pops a "+1"
  // and flashes the bar. The hint shows after a milestone, and close to a level.
  const next = $derived(unlockAt(score.level + 1));
  const span = $derived(Math.max(1, score.next - score.start));
  const pct = $derived(score.next > score.start ? Math.min(100, Math.max(0, ((score.turns - score.start) / span) * 100)) : 100);
  const left = $derived(score.next - score.turns);
  const mark = $derived(!next && score.milestone === 'mark');
  const hint = $derived.by(() => {
    if (mark) return i18n.t('turnsMark', { n: score.turns });
    if (score.milestone && !next) return i18n.t('topLevel');
    if (!next) return '';
    const unlock = i18n.t(next.text);
    if (score.milestone) return i18n.t(score.milestone === 'half' ? 'halfway' : 'nextUp', { unlock });
    if (score.next && left > 0 && left <= 2) return i18n.t('soonUp', { n: left, unlock });
    return '';
  });
  const barLabel = $derived(!next && score.next ? i18n.t('toTurns', { n: score.next }) : i18n.t('progressLabel'));
</script>

<div class="row">
  <div class="line">
    <span class="badge">Lv {score.level}</span>
    <span class="name">{i18n.t(levelName(score.level))}</span>
    <span class="counter">
      {#key score.gain}
        {#if score.gain}<span class="plus" aria-hidden="true">+1</span>{/if}
      {/key}
      <span class="count">{next && score.next ? `${score.turns} / ${score.next}` : score.turns}</span>
    </span>
  </div>
  <div
    class="track"
    role="progressbar"
    aria-label={barLabel}
    aria-valuemin={score.start}
    aria-valuemax={score.next || score.turns}
    aria-valuenow={score.turns}
  >
    <div class="fill" style:width="{pct}%">
      {#key score.gain}
        {#if score.gain}<span class="flash"></span>{/if}
      {/key}
    </div>
  </div>
  {#if hint}
    <div class="more" transition:unfold>
      <p class="hint" class:mark role="status">
        <Icon name={next ? next.icon : 'star'} size={tokens.size.iconS} />
        {hint}
      </p>
    </div>
  {/if}
</div>

<style>
  .row {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    padding: 0 var(--spacing-2xs) var(--spacing-2xs);
  }

  .line {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    font-weight: var(--weight-medium);
    font-size: var(--text-s);
  }

  .badge {
    padding: var(--spacing-2xs) var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
    font: var(--weight-bold) var(--text-xs) / var(--leading-none) var(--font-display);
  }

  .name {
    flex: 1;
  }

  .counter {
    position: relative;
    display: flex;
    align-items: center;
  }

  .count {
    color: var(--color-muted);
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  /* Pops in with a little overshoot, stays a moment, then floats away. */
  .plus {
    position: absolute;
    right: calc(100% + var(--spacing-2xs));
    padding: var(--spacing-2xs) var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-xs) / var(--leading-none) var(--font-display);
    opacity: 0;
    animation: pop var(--duration-gain) var(--easing-standard) forwards;
  }

  @keyframes pop {
    0% { opacity: 0; transform: translateY(40%) scale(0.6); }
    15% { opacity: 1; transform: none; }
    70% { opacity: 1; transform: none; }
    100% { opacity: 0; transform: translateY(-40%); }
  }

  .track {
    height: var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-border);
    overflow: hidden;
  }

  .fill {
    position: relative;
    height: 100%;
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    transition: width var(--duration-slow) var(--easing-emphasized);
  }

  /* A bright sweep along the bar as it grows. */
  .flash {
    position: absolute;
    inset: 0;
    border-radius: inherit;
    background: var(--color-flash);
    opacity: 0;
    animation: flash var(--duration-gain) var(--easing-standard);
  }

  @keyframes flash {
    0%, 100% { opacity: 0; }
    20% { opacity: 1; }
  }

  .more {
    display: flex;
  }

  .hint {
    display: flex;
    align-items: center;
    gap: var(--spacing-2xs);
    color: var(--color-muted);
    font-size: var(--text-xs);
  }

  .hint.mark {
    color: var(--color-accent-text);
    font-weight: var(--weight-medium);
  }

  @media (prefers-reduced-motion: reduce) {
    .plus { animation: none; opacity: 0; }
    .flash { animation: none; }
  }
</style>
