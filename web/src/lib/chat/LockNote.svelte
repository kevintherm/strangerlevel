<script lang="ts">
  import { tokens } from '$design';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';

  // Marks where end-to-end encryption starts: right after the plain messages.
  let { onopen }: { onopen: () => void } = $props();
</script>

<button class="note" type="button" aria-haspopup="dialog" onclick={onopen} in:rise>
  <span class="title"><Icon name="lock" size={tokens.size.iconS} />{i18n.t('lockTitle')}</span>
  <span class="body">{i18n.t('lockBody')}</span>
</button>

<style>
  .note {
    align-self: center;
    max-width: 100%;
    margin: var(--spacing-xs) 0;
    padding: var(--spacing-xs) var(--spacing-m);
    border-radius: var(--radius-bubble);
    border: 1px solid var(--color-accent-line);
    background: var(--color-accent-soft);
    text-align: center;
  }

  .title {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--spacing-2xs);
    color: var(--color-accent-text);
    font-weight: var(--weight-bold);
    font-size: var(--text-s);
  }

  .body {
    display: block;
    color: var(--color-muted);
    font-size: var(--text-xs);
  }
</style>
