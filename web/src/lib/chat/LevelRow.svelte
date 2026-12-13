<script lang="ts">
  import { tokens } from '$design';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { unfold } from '$lib/motion';
  import { score } from './score.svelte';
  import { levelName, unlockAt } from './levels';

  // The level name is always here. The bar shows only for a few seconds
  // after a milestone: halfway to the next level, or a level up.
  const next = $derived(unlockAt(score.level + 1));
  const span = $derived(Math.max(1, score.next - score.start));
  const pct = $derived(score.next ? Math.min(100, ((score.turns - score.start) / span) * 100) : 100);
  const hint = $derived.by(() => {
    if (!next) return i18n.t('topLevel');
    const unlock = i18n.t(next.text);
    return i18n.t(score.milestone === 'half' ? 'halfway' : 'nextUp', { unlock });
  });
</script>

<div class="row">
  <div class="line">
    <span class="badge">Lv {score.level}</span>
    <span class="name">{i18n.t(levelName(score.level))}</span>
    {#if score.milestone && score.next}
      <span class="count">{score.turns} / {score.next}</span>
    {/if}
  </div>
  {#if score.milestone}
    <div class="more" transition:unfold>
      <div
        class="track"
        role="progressbar"
        aria-label={i18n.t('progressLabel')}
        aria-valuemin={score.start}
        aria-valuemax={score.next || score.turns}
        aria-valuenow={score.turns}
      >
        <div class="fill" style:width="{pct}%"></div>
      </div>
      <p class="hint" role="status">
        {#if next}<Icon name={next.icon} size={tokens.size.iconS} />{/if}
        {hint}
      </p>
    </div>
  {/if}
</div>

<style>
  .row {
    display: flex;
    flex-direction: column;
    padding: 0 var(--spacing-2xs) var(--spacing-2xs);
  }

  /* The bar and its hint. The gap is padding so it opens with them. */
  .more {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    padding-top: var(--spacing-xs);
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

  .count {
    color: var(--color-muted);
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-display);
  }

  .track {
    height: var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-border);
    overflow: hidden;
  }

  .fill {
    height: 100%;
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    transition: width var(--duration-slow) var(--easing-emphasized);
  }

  .hint {
    display: flex;
    align-items: center;
    gap: var(--spacing-2xs);
    color: var(--color-muted);
    font-size: var(--text-xs);
  }
</style>
