<script lang="ts">
  import { chat } from '$lib/chat/chat.svelte';
  import { partnerName } from '$lib/contacts/partner.svelte';
  import Flag from '$lib/components/Flag.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { call } from './call.svelte';
  import Clock from './Clock.svelte';

  // The call's top bar: back to the chat, who and how long, the level, more.
  let { onmore }: { onmore: () => void } = $props();
</script>

<header class="callbar">
  <button class="round" type="button" onclick={() => (call.shown = false)} aria-label={i18n.t('callBack')}>
    <Icon name="down" />
  </button>
  <div class="who">
    {#if call.live}
      <p class="name">{partnerName()}{#if chat.country}<span class="flag"><Flag country={chat.country} /></span>{/if}</p>
      <p class="sub"><Clock since={call.since} /></p>
    {:else}
      <p class="name">{i18n.t('callLabel')}</p>
      <p class="sub">{i18n.t('callWaiting')}<span class="dots" aria-hidden="true"><i></i><i></i><i></i></span></p>
    {/if}
  </div>
  <span class="lv">Lv 4</span>
  <button class="round" type="button" onclick={onmore} aria-label={i18n.t('moreLabel')}>
    <Icon name="more" />
  </button>
</header>

<style>
  .callbar {
    position: absolute;
    top: var(--spacing-s);
    left: var(--spacing-s);
    right: var(--spacing-s);
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
    padding: var(--layout-glass-pad);
    border-radius: var(--radius-panel);
    background: var(--color-call-glass);
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge);
    z-index: var(--layer-sticky);
  }

  .round {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-call-fill);
  }

  .who {
    flex: 1;
    min-width: 0;
  }

  .name {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    font-weight: var(--weight-bold);
    line-height: var(--leading-tight);
  }

  .flag {
    display: inline-flex;
    width: var(--size-icon-s);
  }

  .sub {
    display: flex;
    align-items: center;
    gap: var(--spacing-2xs);
    color: var(--color-call-muted);
    font-size: var(--text-xs);
  }

  .dots {
    display: inline-flex;
    gap: var(--spacing-2xs);
  }

  .dots i {
    width: var(--spacing-2xs);
    height: var(--spacing-2xs);
    border-radius: var(--radius-pill);
    background: currentColor;
    animation: dot var(--duration-march) var(--easing-standard) infinite;
  }

  .dots i:nth-child(2) { animation-delay: calc(var(--duration-march) / 6); }
  .dots i:nth-child(3) { animation-delay: calc(var(--duration-march) / 3); }

  @keyframes dot {
    0%, 100% { opacity: 0.3; }
    50% { opacity: 1; }
  }

  @media (prefers-reduced-motion: reduce) {
    .dots i { animation: none; }
  }

  .lv {
    flex-shrink: 0;
    padding: var(--spacing-2xs) var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent);
    font: var(--weight-bold) var(--text-xs) / var(--leading-none) var(--font-display);
  }
</style>
