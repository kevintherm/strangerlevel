<script lang="ts">
  import { levelName } from '$lib/chat/levels';
  import { i18n } from '$lib/i18n/i18n.svelte';

  // The four levels and what each opens, under the home screen's call to start.
  const unlocks = ['journey1', 'journey2', 'journey3', 'journey4'] as const;
</script>

<section aria-labelledby="journey-title">
  <h2 id="journey-title">{i18n.t('journeyTitle')}</h2>
  <ol>
    {#each unlocks as unlock, i (unlock)}
      <li>
        <span class="n" class:on={i === 0} aria-hidden="true">{i + 1}</span>
        <div>
          <b>{i18n.t(levelName(i + 1))}</b>
          <span class="unlock">{i18n.t(unlock)}</span>
        </div>
      </li>
    {/each}
  </ol>
  <p>{i18n.t('xpNote')}</p>
</section>

<style>
  section {
    align-self: stretch;
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    margin-top: calc(var(--layout-section) - var(--layout-block));
    padding: var(--spacing-m);
    border-radius: var(--radius-xl);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
  }

  h2 {
    font: var(--weight-bold) var(--text-l) / var(--leading-tight) var(--font-display);
  }

  ol {
    margin: 0;
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
    padding: var(--spacing-xs) 0;
  }

  .n {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-step);
    height: var(--size-step);
    border-radius: var(--radius-pill);
    border: 2px solid var(--color-rope);
    color: var(--color-muted);
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-display);
  }

  .n.on {
    background: var(--color-accent);
    border-color: var(--color-accent);
    color: var(--color-on-accent);
  }

  div {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  b {
    font-weight: var(--weight-bold);
  }

  .unlock,
  p {
    color: var(--color-muted);
    font-size: var(--text-s);
  }
</style>
