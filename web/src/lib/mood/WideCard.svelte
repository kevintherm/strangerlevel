<script lang="ts">
  import Glass from '$lib/chat/Glass.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { mood, moodNames } from './mood.svelte';

  // While searching: no one in this mood came, so the search now takes anyone.
  const name = $derived(i18n.t(moodNames[mood.current]));
</script>

<Glass class="wide" enter="down" exit>
  <div class="row" role="status">
    <span class="icon"><Icon name="shuffle" /></span>
    <div>
      <p class="title">{i18n.t('wideTitle', { mood: name })}</p>
      <p class="body">{i18n.t('wideBody')}</p>
    </div>
  </div>
</Glass>

<style>
  :global(.wide) {
    top: var(--spacing-s);
  }

  .row {
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
    padding-right: var(--spacing-xs);
    text-align: start;
  }

  /* A pill, concentric with the card: its inset is the card's padding. */
  .icon {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }

  .title {
    font-weight: var(--weight-bold);
  }

  .body {
    font-size: var(--text-s);
    color: var(--color-muted);
  }
</style>
