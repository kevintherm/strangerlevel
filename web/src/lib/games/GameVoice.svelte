<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { call } from '$lib/call/call.svelte';
  import { media } from '$lib/call/media.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  // Opt-in live voice control inside GameBar for Adu games.
  const idle = $derived(call.view.state === '');
  const asking = $derived(call.ringing && call.audioOnly && call.view.by === 'me');
  const live = $derived(call.live && call.audioOnly);
</script>

{#if live}
  <div class="pill" class:muted={!media.micOn}>
    <button
      class="mic"
      type="button"
      aria-pressed={!media.micOn}
      aria-label={i18n.t(media.micOn ? 'callMicOff' : 'callMicOn')}
      onclick={() => media.toggleMic()}
    >
      <span class="dot" class:off={!media.micOn} aria-hidden="true"></span>
      <Icon name={media.micOn ? 'mic' : 'micOff'} size={18} />
    </button>
    <button class="hang" type="button" aria-label={i18n.t('gameVoiceOff')} onclick={() => call.end()}>
      <Icon name="hangUp" size={16} />
    </button>
  </div>
{:else if asking}
  <button class="round asking" type="button" aria-label={i18n.t('gameVoiceCancel')} onclick={() => call.cancel()}>
    <Icon name="mic" size={18} />
  </button>
{:else if idle}
  <button class="round" type="button" aria-label={i18n.t('gameVoiceOn')} onclick={() => void call.askVoice()}>
    <Icon name="micOff" size={18} />
  </button>
{/if}

<style>
  .round {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    color: var(--color-muted);
  }

  .round.asking {
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
    border: 1px solid var(--color-accent-line);
    animation: pulse var(--duration-ringing) var(--easing-standard) infinite;
  }

  .pill {
    display: flex;
    align-items: center;
    gap: var(--spacing-2xs);
    flex-shrink: 0;
    height: var(--size-touch);
    padding: 0 var(--spacing-2xs) 0 var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    border: 1px solid var(--color-accent-line);
    color: var(--color-accent-text);
  }

  .pill.muted {
    background: var(--color-danger-soft);
    border-color: transparent;
    color: var(--color-danger);
  }

  .mic {
    display: flex;
    align-items: center;
    gap: var(--spacing-2xs);
    height: 100%;
    padding: 0 var(--spacing-2xs);
    color: inherit;
  }

  .dot {
    width: var(--spacing-xs);
    height: var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-online);
    animation: pulse var(--duration-ringing) var(--easing-standard) infinite;
  }

  .dot.off {
    background: var(--color-danger);
    animation: none;
  }

  .hang {
    display: grid;
    place-items: center;
    width: var(--size-reply-icon);
    height: var(--size-reply-icon);
    border-radius: var(--radius-pill);
    background: var(--color-hang-up);
    color: var(--color-on-hang-up);
  }

  @keyframes pulse {
    0%, 100% { opacity: 1; }
    50% { opacity: 0.5; }
  }

  @media (prefers-reduced-motion: reduce) {
    .round.asking, .dot { animation: none; }
  }
</style>
