<script lang="ts">
  import { chat } from '$lib/chat/chat.svelte';
  import Button from '$lib/components/Button.svelte';
  import GlassChip from '$lib/components/GlassChip.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { socket } from '$lib/realtime/socket.svelte';

  let online = $state(0);

  const load = () =>
    fetch('/online', { cache: 'no-store' })
      .then((r) => r.json())
      .then((body: { online: number }) => (online = body.online))
      .catch(() => {});

  $effect(() => {
    if (socket.status === 'open') load();
  });

  $effect(() => {
    const timer = setInterval(load, 15_000);
    return () => clearInterval(timer);
  });
</script>

<header>
  <GlassChip>
    <span class="dot" aria-hidden="true"></span>
    {i18n.t('online', { count: online.toLocaleString(i18n.lang) })}
  </GlassChip>
  <GlassChip onclick={i18n.toggle} label={i18n.t('switchLang')}>{i18n.lang.toUpperCase()}</GlassChip>
</header>

<main>
  <h1>stranger<br />level</h1>
  <p>{i18n.t('pitch')}</p>
  <Button disabled={socket.status !== 'open'} onclick={() => chat.find()}>{i18n.t('cta')}</Button>
  {#if socket.status === 'reconnecting'}
    <p class="status" role="status">{i18n.t('reconnecting')}</p>
  {/if}
</main>

<style>
  header {
    position: fixed;
    inset: var(--layout-gutter) var(--layout-gutter) auto;
    display: flex;
    justify-content: space-between;
    z-index: var(--layer-sticky);
  }

  .dot {
    width: var(--spacing-xs);
    height: var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-online);
  }

  main {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--layout-block);
    max-width: var(--layout-max-width);
    margin: 0 auto;
    padding: calc(var(--size-chip) + var(--spacing-2xl)) var(--layout-gutter) var(--spacing-xl);
  }

  main > :global(*) {
    flex-shrink: 0;
  }

  h1 {
    font-size: var(--text-wordmark);
    font-weight: var(--weight-bold);
    line-height: var(--leading-none);
    letter-spacing: var(--tracking-wordmark);
  }

  p {
    color: var(--color-muted);
    font-size: var(--text-l);
  }

  .status {
    font-size: var(--text-s);
  }
</style>
