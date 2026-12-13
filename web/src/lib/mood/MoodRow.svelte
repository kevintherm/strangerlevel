<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { mood, moods } from './mood.svelte';

  const names = { any: 'moodAny', chill: 'moodChill', deep: 'moodDeep', vent: 'moodVent', flirt: 'moodFlirt' } as const;
</script>

<div class="mood">
  <span id="mood-title" class="title">{i18n.t('moodTitle')}</span>
  <div class="row" role="group" aria-labelledby="mood-title">
    {#each moods as m (m)}
      <button type="button" aria-pressed={mood.current === m} onclick={() => mood.pick(m)}>{i18n.t(names[m])}</button>
    {/each}
  </div>
</div>

<style>
  .mood {
    align-self: stretch;
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    margin-top: calc(var(--layout-section) - var(--layout-block));
  }

  .title {
    font-size: var(--text-s);
    font-weight: var(--weight-bold);
  }

  /* Scrolls sideways to the screen's edges, starting in line with the content. */
  .row {
    display: flex;
    gap: var(--spacing-xs);
    overflow-x: auto;
    margin: 0 calc(-1 * var(--layout-gutter));
    padding: 0 var(--layout-gutter);
    scrollbar-width: none;
  }

  button {
    flex-shrink: 0;
    min-height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    border: 1.5px solid var(--color-border);
    background: var(--color-fill);
    font-size: var(--text-s);
    font-weight: var(--weight-bold);
    transition:
      background var(--duration-fast) var(--easing-standard),
      border-color var(--duration-fast) var(--easing-standard),
      color var(--duration-fast) var(--easing-standard);
  }

  button[aria-pressed='true'] {
    background: var(--color-accent);
    border-color: var(--color-accent);
    color: var(--color-on-accent);
  }
</style>
