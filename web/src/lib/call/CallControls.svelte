<script lang="ts">
  import { tokens } from '$design';
  import { talking } from '$lib/chat/talk.svelte';
  import Icon, { type IconName } from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { maxLength } from '$lib/realtime/protocol';
  import { rise } from '$lib/motion';
  import { call } from './call.svelte';
  import { media } from './media.svelte';

  // The call's controls, and the message field over them.
  let { height = $bindable(0) }: { height?: number } = $props();

  let text = $state('');

  type Control = { icon: IconName; label: string; on: () => void; off?: boolean };
  const controls = $derived<Control[]>([
    { icon: media.micOn ? 'mic' : 'micOff', label: i18n.t(media.micOn ? 'callMicOff' : 'callMicOn'), on: () => media.toggleMic(), off: !media.micOn },
    { icon: media.camOn ? 'video' : 'videoOff', label: i18n.t(media.camOn ? 'callCamOff' : 'callCamOn'), on: () => media.toggleCam(), off: !media.camOn },
    { icon: 'flip', label: i18n.t('callFlip'), on: () => void call.flip() },
    ...(call.live ? [{ icon: 'chat' as const, label: i18n.t('callWrite'), on: () => (call.writing = !call.writing), off: call.writing }] : []),
  ]);

  function send(event: SubmitEvent) {
    event.preventDefault();
    const message = text.trim();
    if (!message) return;
    talking.now.say(message);
    text = '';
  }
</script>

<div class="dock" bind:offsetHeight={height}>
  {#if call.writing && call.live}
    <form class="write" onsubmit={send} transition:rise>
      <label class="hidden" for="call-text">{i18n.t('callWrite')}</label>
      <!-- svelte-ignore a11y_autofocus: the field was just asked for -->
      <input
        id="call-text"
        type="text"
        autocomplete="off"
        maxlength={maxLength}
        placeholder={i18n.t('messagePlaceholder')}
        enterkeyhint="send"
        bind:value={text}
        autofocus
        onkeydown={(e) => e.key === 'Escape' && (call.writing = false)}
      />
      <button class="send" type="submit" aria-label={i18n.t('send')} disabled={!text.trim()}><Icon name="send" /></button>
    </form>
  {/if}
  <div class="controls" role="toolbar" aria-label={i18n.t('callControls')}>
    {#each controls as c (c.icon + c.label)}
      <button type="button" class:off={c.off} aria-label={c.label} aria-pressed={c.off ?? false} onclick={c.on}>
        <Icon name={c.icon} size={tokens.size.iconL} />
      </button>
    {/each}
    <button class="end" type="button" aria-label={i18n.t(call.live ? 'callEnd' : 'callCancelRing')} onclick={() => (call.live ? call.end() : call.cancel())}>
      <Icon name="hangUp" size={tokens.size.iconL} />
    </button>
  </div>
</div>

<style>
  .dock {
    position: absolute;
    left: var(--spacing-s);
    right: var(--spacing-s);
    bottom: var(--spacing-s);
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    z-index: var(--layer-sticky);
  }

  .write,
  .controls {
    display: flex;
    align-items: center;
    padding: var(--layout-glass-pad);
    background: var(--color-call-glass);
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge);
  }

  .write {
    gap: var(--spacing-xs);
    border-radius: var(--radius-panel);
  }

  input {
    flex: 1;
    min-width: 0;
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    background: var(--color-call-fill);
    color: var(--color-call-text);
  }

  input::placeholder {
    color: var(--color-call-muted);
  }

  .send {
    display: grid;
    place-items: center;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .send:disabled {
    opacity: 0.5;
  }

  .controls {
    justify-content: space-between;
    border-radius: var(--radius-controls);
  }

  .controls button {
    display: grid;
    place-items: center;
    width: var(--size-call-button);
    height: var(--size-call-button);
    border-radius: var(--radius-pill);
    background: var(--color-call-fill);
    color: var(--color-call-text);
  }

  .controls button.off {
    background: var(--color-call-text);
    color: var(--color-call-bg);
  }

  .controls .end {
    background: var(--color-hang-up);
    color: var(--color-on-hang-up);
  }

  .hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
</style>
