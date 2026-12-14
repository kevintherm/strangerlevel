<script lang="ts">
  import { chat } from '$lib/chat/chat.svelte';
  import Button from '$lib/components/Button.svelte';
  import GlassChip from '$lib/components/GlassChip.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { socket } from '$lib/realtime/socket.svelte';
  import AgeSheet from '$lib/safety/AgeSheet.svelte';
  import BannedSheet from '$lib/safety/BannedSheet.svelte';
  import MoodRow from '$lib/mood/MoodRow.svelte';
  import { age } from '$lib/safety/age.svelte';
  import { dim, rise } from '$lib/motion';
  import ContactsButton from '$lib/contacts/ContactsButton.svelte';
  import { contacts } from '$lib/contacts/contacts.svelte';

  let online = $state(0);
  let asking = $state(false);

  // The first tap asks the 18+ check; after that, a tap starts looking.
  function start() {
    if (age.agreed) chat.find();
    else asking = true;
  }

  function agree() {
    age.agree();
    asking = false;
    chat.find();
  }

  const load = () =>
    fetch('/online', { cache: 'no-store' })
      .then((r) => r.json())
      .then((body: { online: number; google?: boolean }) => {
        online = body.online;
        contacts.google = !!body.google;
      })
      .catch(() => {});

  $effect(() => {
    if (socket.status === 'open') load();
  });

  $effect(() => {
    const timer = setInterval(load, 15_000);
    return () => clearInterval(timer);
  });
</script>

<header in:dim>
  <GlassChip>
    <span class="dot" aria-hidden="true"></span>
    {i18n.t('online', { count: online.toLocaleString(i18n.lang) })}
  </GlassChip>
  <div class="end">
    <ContactsButton />
    <GlassChip onclick={i18n.toggle} label={i18n.t('switchLang')}>{i18n.lang.toUpperCase()}</GlassChip>
  </div>
</header>

<main in:dim>
  <h1>stranger<br />level</h1>
  <p>{i18n.t('pitch')}</p>
  <Button disabled={socket.status !== 'open'} onclick={start}>{i18n.t('cta')}</Button>
  {#if socket.status === 'reconnecting'}
    <p class="status" role="status" transition:rise>{i18n.t('reconnecting')}</p>
  {/if}
  <MoodRow />
</main>

<!-- One branch per sheet: a sheet animates only when its own block opens or closes. -->
{#if chat.bannedUntil}
  <div class="layer">
    <BannedSheet until={chat.bannedUntil} onclose={() => (chat.bannedUntil = 0)} />
  </div>
{:else if asking}
  <div class="layer">
    <AgeSheet onagree={agree} onclose={() => (asking = false)} />
  </div>
{/if}

<style>
  header {
    position: fixed;
    inset: var(--layout-gutter) var(--layout-gutter) auto;
    display: flex;
    justify-content: space-between;
    z-index: var(--layer-sticky);
  }

  .end {
    display: flex;
    gap: var(--spacing-xs);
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

  /* Sheets sit in the app's column, over the whole screen. */
  .layer {
    position: fixed;
    inset: 0;
    max-width: var(--layout-max-width);
    margin: 0 auto;
    z-index: var(--layer-overlay);
  }
</style>
