<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import type { Item } from '$lib/chat/items';
  import { clock, player } from './player.svelte';

  let { item, onretry }: { item: Extract<Item, { kind: 'voice' }>; onretry: () => void } = $props();

  const current = $derived(player.key === item.key);
  const playing = $derived(current && player.playing);
  const played = $derived(current ? Math.min(1, player.at / item.ms) : 0);
  const time = $derived(clock(current ? player.at : item.ms));
  const busy = $derived(item.state === 'sending' || item.state === 'loading');
  const label = $derived(
    item.state === 'sending'
      ? i18n.t('voiceSending')
      : item.state === 'loading'
        ? i18n.t('voiceLoading')
      : !item.url
        ? i18n.t('voiceGone')
        : playing
          ? i18n.t('voicePause')
          : i18n.t('voicePlay', { time: clock(item.ms) }),
  );

  function tap() {
    if (item.state === 'failed') onretry();
    else if (item.url && item.state === 'sent') player.toggle(item.key, item.url);
  }
</script>

<div class="voice {item.from}" class:failed={item.state === 'failed'}>
  <div class="row">
    <button type="button" aria-label={label} disabled={busy || !item.url} onclick={tap}>
      {#if busy}
        <svg class="ring" viewBox="0 0 44 44" aria-hidden="true">
          <circle cx="22" cy="22" r="18" />
          <circle class="arc" cx="22" cy="22" r="18" />
        </svg>
        <Icon name={item.state === 'loading' ? 'play' : 'send'} size={16} />
      {:else}
        <Icon name={playing ? 'pause' : 'play'} size={18} />
      {/if}
    </button>
    <div class="wave" aria-hidden="true">
      {#each item.peaks as peak, i (i)}
        <span class:on={i < Math.round(played * item.peaks.length)} style:height="{Math.max(0.15, peak) * 100}%"></span>
      {/each}
    </div>
    <span class="time">{time}</span>
  </div>
  {#if item.state === 'failed'}
    <span class="note">{i18n.t('failed')}</span>
  {/if}
</div>

<style>
  .voice {
    padding: var(--layout-voice-inset) var(--spacing-m) var(--layout-voice-inset) var(--layout-voice-inset);
    border-radius: var(--radius-xl);
    background: var(--color-surface2);
    --played: var(--color-accent-text);
    --unplayed: var(--color-wave-dim);
  }

  .row {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
  }

  .me {
    align-self: flex-end;
    background: var(--color-accent);
    color: var(--color-on-accent);
    --played: var(--color-on-accent);
    --unplayed: var(--color-on-accent-dim);
  }

  .them {
    align-self: flex-start;
  }

  button {
    position: relative;
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .me button {
    background: var(--color-on-accent);
    color: var(--color-accent);
  }

  .ring {
    position: absolute;
    inset: 0;
    fill: none;
    stroke: var(--color-accent-track);
    stroke-width: 3;
    animation: spin var(--duration-nudge) linear infinite;
  }

  .ring .arc {
    stroke: currentColor;
    stroke-linecap: round;
    stroke-dasharray: 70 120;
  }

  .wave {
    height: var(--size-wave);
    display: flex;
    align-items: center;
    gap: var(--size-wave-gap);
  }

  .wave span {
    flex-shrink: 0;
    width: var(--size-wave-bar);
    border-radius: var(--radius-pill);
    background: var(--unplayed);
  }

  .wave span.on {
    background: var(--played);
  }

  .time {
    min-width: var(--spacing-xl);
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  .failed {
    background: var(--color-surface2);
    color: var(--color-text);
    border: 1px solid var(--color-danger);
  }

  .note {
    display: block;
    margin: var(--spacing-2xs) 0 var(--spacing-2xs) var(--spacing-xs);
    color: var(--color-danger);
    font: var(--text-xs) / var(--leading-normal) var(--font-body);
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .ring {
      animation: none;
    }
  }
</style>
