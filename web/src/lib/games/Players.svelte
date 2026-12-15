<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { call } from '$lib/call/call.svelte';
  import { media } from '$lib/call/media.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { games } from './games.svelte';

  // You and them under the top bar: points in Doodle Duel, lives in Word Chain.
  const v = $derived(games.view);
  const chain = $derived(v.kind === 'chain');
  const score = $derived(v.kind === 'four' ? (v.each?.four ?? { me: 0, them: 0 }) : v.points);
  const talking = $derived(call.live && call.audioOnly);
  const heart = 'M12 20s-7-4.5-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.5-7 10-7 10z';
</script>

{#snippet lives(n: number, mine: boolean)}
  <span class="lives" class:mine role="img" aria-label={i18n.t('gameLives', { n })}>
    {#each [0, 1, 2] as i (i)}
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d={heart} class:full={i < n} /></svg>
    {/each}
  </span>
{/snippet}

<div class="players">
  <span class="me" class:live={talking && media.micOn}><Icon name="person" /></span>
  <span class="name">{i18n.t('gameYou')}</span>
  {#if chain}{@render lives(v.lives.me, true)}{:else}<b class="mine">{score.me}</b>{/if}
  <span class="gap"></span>
  {#if chain}{@render lives(v.lives.them, false)}{:else}<b>{score.them}</b>{/if}
  <span class="name">{i18n.t('gameThem')}</span>
  <span class="them" class:live={talking}>?</span>
</div>

<style>
  .players {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    height: var(--size-touch);
  }

  .me,
  .them {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-avatar);
    height: var(--size-avatar);
    border-radius: var(--radius-pill);
  }

  .me {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .them {
    background: var(--color-surface2);
    border: 1.5px solid var(--color-border);
    color: var(--color-muted);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }

  .me.live,
  .them.live {
    box-shadow: 0 0 0 2px var(--color-bg), 0 0 0 4px var(--color-online);
  }

  .name {
    font-weight: var(--weight-bold);
    font-size: var(--text-s);
  }

  .gap {
    flex: 1;
  }

  b {
    font: var(--weight-bold) var(--text-xl) / var(--leading-none) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  .mine {
    color: var(--color-accent-text);
  }

  .lives {
    display: flex;
    gap: var(--spacing-2xs);
    color: var(--color-text);
  }

  .lives.mine {
    color: var(--color-accent-text);
  }

  svg {
    width: var(--size-heart);
    height: var(--size-heart);
  }

  path {
    fill: none;
    stroke: currentColor;
    stroke-width: 2;
  }

  path.full {
    fill: currentColor;
  }
</style>
