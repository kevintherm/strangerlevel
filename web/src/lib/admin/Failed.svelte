<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';

  let { retry }: { retry: () => void } = $props();
</script>

<div class="card failed" role="alert">
  <p>{i18n.t('adminError')}</p>
  <button type="button" onclick={retry}>{i18n.t('adminRetry')}</button>
</div>

<style>
  .failed {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--spacing-m);
  }

  p {
    flex: 1;
  }

  button {
    min-height: var(--size-touch);
    padding: 0 var(--spacing-l);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    font-weight: var(--weight-bold);
  }
</style>
