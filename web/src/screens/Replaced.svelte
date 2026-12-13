<script lang="ts">
  import { dim } from '$lib/motion';
  import Button from '$lib/components/Button.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { socket } from '$lib/realtime/socket.svelte';
</script>

<main in:dim>
  <h1>{i18n.t('replacedTitle')}</h1>
  <p>{i18n.t('replacedBody')}</p>
  <Button onclick={() => socket.connect()}>{i18n.t('useHere')}</Button>
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    justify-content: center;
    gap: var(--layout-block);
    min-height: 100dvh;
    max-width: var(--layout-max-width);
    margin: 0 auto;
    padding: var(--spacing-xl) var(--layout-gutter);
  }

  h1 {
    font-size: var(--text-2xl);
    line-height: var(--leading-tight);
  }

  p {
    color: var(--color-muted);
    font-size: var(--text-l);
  }
</style>
