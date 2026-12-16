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
  import { nav } from '$lib/contacts/nav.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import Logo from '$lib/components/Logo.svelte';
  import Journey from '$lib/home/Journey.svelte';
  import Staircase from '$lib/home/Staircase.svelte';
  import AnalyticsLayer from '$lib/analytics/AnalyticsLayer.svelte';
  import { consent } from '$lib/analytics/consent.svelte';

  let online = $state(0);
  let country = $state('');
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
      .then((body: { online: number; country?: string; google?: boolean }) => {
        online = body.online;
        country = body.country ?? '';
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

<div class="glow" aria-hidden="true"></div>
<div class="edge" aria-hidden="true"></div>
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
  <div class="brand">
    <Logo size={52} />
    <h1>stranger<br />level</h1>
  </div>
  <Staircase {country} />
  <p class="pitch">{i18n.t('pitch')}</p>
  <Button disabled={socket.status !== 'open'} onclick={start}>{i18n.t('cta')}<Icon name="forward" /></Button>
  {#if socket.status === 'reconnecting'}
    <p class="status" role="status" transition:rise>{i18n.t('reconnecting')}</p>
  {/if}
  <MoodRow />
  <p class="fine">
    {i18n.t('homeFine')}
    <span class="fine-links">
      <a class="link" href="/privacy" onclick={(e) => { e.preventDefault(); nav.go('privacy'); }}>{i18n.t('privacyPolicy')}</a>
      {#if consent.id}<button class="link" type="button" onclick={() => (consent.sheet = true)}>{i18n.t('privacy')}</button>{/if}
    </span>
  </p>
  <Journey />
  {#if consent.asking}<div style:height="{consent.room}px" aria-hidden="true"></div>{/if}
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
<AnalyticsLayer hidden={!!chat.bannedUntil || asking} />

<style>
  /* The aqua light in the corner, and the scroll edge the header floats on. */
  .glow {
    position: fixed;
    top: calc(var(--size-glow) / -3);
    left: calc(var(--size-glow) / -3);
    width: var(--size-glow);
    height: var(--size-glow);
    border-radius: var(--radius-pill);
    background: var(--color-glow);
    filter: blur(var(--glass-glow));
    pointer-events: none;
  }

  .edge {
    position: fixed;
    inset: 0 0 auto;
    height: calc(var(--size-chip) + var(--spacing-2xl));
    background: linear-gradient(var(--color-fade) 55%, var(--color-fade-clear));
    pointer-events: none;
    z-index: var(--layer-sticky);
  }

  header {
    position: fixed;
    inset: var(--layout-gutter) 0 auto;
    max-width: var(--layout-max-width);
    margin: 0 auto;
    padding: 0 var(--layout-gutter);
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

  .brand { display: flex; align-items: center; gap: var(--spacing-m); }
  h1 { font-size: var(--text-wordmark); font-weight: var(--weight-bold); line-height: var(--leading-none); letter-spacing: var(--tracking-wordmark); }
  .pitch { font-size: var(--text-l); font-weight: var(--weight-medium); line-height: var(--leading-normal); }
  .fine { color: var(--color-muted); font-size: var(--text-s); line-height: var(--leading-normal); }
  .status { font-size: var(--text-s); }

  /* A 44px target that keeps the fine print's line height: the padding
     grows the target and the negative margin hands the space back. */
  .fine-links { display: inline-flex; flex-wrap: wrap; gap: var(--spacing-m); margin-left: var(--spacing-xs); }
  .link {
    padding: var(--spacing-s) 0;
    margin: calc(var(--spacing-s) * -1) 0;
    color: var(--color-text);
    text-decoration: underline;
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
