<script lang="ts">
  import { tokens } from '$design';
  import Icon from '$lib/components/Icon.svelte';
  import { hold } from '$lib/chat/hold.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim } from '$lib/motion';
  import { clock } from './player.svelte';
  import { recorder } from './recorder.svelte';

  // While the voice note button is held: the time, how to cancel, and the
  // lock above the button to slide up to.
  const time = $derived(clock(recorder.elapsed));
</script>

<div class="bar" role="timer" aria-label={i18n.t('recording', { time })} in:dim>
  <span class="dot" class:live={recorder.state === 'recording'} aria-hidden="true"></span>
  <span class="time">{time}</span>
  <span class="cancel" style:opacity={1 - hold.left} style:translate="{-hold.left * tokens.size.slideCancel / 2}px 0">
    <Icon name="back" />
    {i18n.t('holdCancel')}
  </span>
</div>
<div class="lock" aria-hidden="true" style:translate="0 {-hold.up * tokens.size.slideLock / 2}px" in:dim>
  <Icon name="lock" />
  <Icon name="up" />
</div>

<style>
  .bar {
    flex: 1;
    min-width: 0;
    height: var(--size-touch);
    padding-left: var(--spacing-s);
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
  }

  .dot {
    flex-shrink: 0;
    width: var(--size-rec-dot);
    height: var(--size-rec-dot);
    border-radius: var(--radius-pill);
    background: var(--color-danger);
  }

  .dot.live {
    animation: pulse var(--duration-march) var(--easing-standard) infinite alternate;
  }

  .time {
    flex-shrink: 0;
    font: var(--weight-bold) var(--text-m) / var(--leading-none) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  .cancel {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--spacing-2xs);
    color: var(--color-muted);
    font-size: var(--text-s);
    white-space: nowrap;
  }

  /* Over the held button: radius pill, centred on it. */
  .lock {
    position: absolute;
    right: var(--layout-glass-pad);
    bottom: calc(100% + var(--spacing-s));
    width: var(--size-touch);
    padding: var(--spacing-s) 0;
    border-radius: var(--radius-pill);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge);
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--spacing-xs);
    color: var(--color-muted);
  }

  @keyframes pulse {
    to {
      opacity: 0.35;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .dot.live {
      animation: none;
    }
  }
</style>
