<script lang="ts">
  import { chat } from '$lib/chat/chat.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';
  import { call } from './call.svelte';
  import { length } from './Clock.svelte';

  // A finished call, kept in the chat where it ended. The last one can call again.
  let { ms, last }: { ms: number; last: boolean } = $props();

  const again = $derived(last && chat.phase === 'chat' && !call.ringing && !call.live);
</script>

<section class="card" in:rise|global aria-label={i18n.t('callLabel')}>
  <div class="head">
    <Icon name="video" />
    <h2>{i18n.t('callLabel')}</h2>
    <span class="done">{i18n.t('callDone')}</span>
  </div>
  <div>
    <p class="length">{length(ms)}</p>
    <p class="what">{i18n.t('callLength')}</p>
  </div>
  {#if again}
    <button type="button" onclick={() => (call.sheet = 'ask')}>{i18n.t('callAgain')}</button>
  {/if}
</section>

<style>
  .card {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    margin: var(--spacing-xs) 0;
    padding: var(--spacing-m);
    border-radius: var(--radius-l);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
  }

  .head {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    color: var(--color-accent-text);
  }

  h2 {
    flex: 1;
    min-width: 0;
    color: var(--color-text);
    font-size: var(--text-m);
  }

  .done {
    padding: var(--spacing-2xs) var(--spacing-s);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    color: var(--color-muted);
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
  }

  .length {
    font: var(--weight-bold) var(--text-2xl) / var(--leading-tight) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  .what {
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  button {
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    font-weight: var(--weight-bold);
  }
</style>
