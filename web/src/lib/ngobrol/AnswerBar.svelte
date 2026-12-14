<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { games } from '$lib/games/games.svelte';
  import { named } from '$lib/games/names';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim } from '$lib/motion';
  import { ngobrol } from './ngobrol.svelte';

  // Above the message field while answering a Same Question: the question, and a way out.
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && (ngobrol.answering = false)} />

<div class="bar" role="status" in:dim>
  <Icon name="same" />
  <div class="copy">
    <p class="who">{i18n.t('talkAnswerTitle')}</p>
    <p class="text">{named(games.view.talk?.question)}</p>
  </div>
  <button type="button" aria-label={i18n.t('talkCancelAnswer')} onclick={() => (ngobrol.answering = false)}>
    <Icon name="close" />
  </button>
</div>

<style>
  /* Concentric with the composer, like the reply bar. */
  .bar {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    margin-bottom: var(--spacing-xs);
    padding-left: var(--spacing-m);
    border-radius: calc(var(--radius-panel) - var(--layout-glass-pad));
    background: var(--color-fill);
    color: var(--color-accent-text);
  }

  .copy {
    flex: 1;
    min-width: 0;
    padding: var(--spacing-2xs) 0;
  }

  .who {
    font: var(--weight-bold) var(--text-xs) / var(--leading-normal) var(--font-body);
  }

  .text {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    font-size: var(--text-s);
    color: var(--color-muted);
  }

  button {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    color: var(--color-muted);
  }
</style>
