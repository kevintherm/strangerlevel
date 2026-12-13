<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { maxLength } from '$lib/realtime/protocol';
  import { chat } from './chat.svelte';
  import Glass from './Glass.svelte';

  let { height = $bindable(0) }: { height?: number } = $props();

  let text = $state('');
  let input: HTMLInputElement;

  // Voice notes unlock at Lv 2; recording isn't built yet.
  const voiceOpen = $derived(chat.level >= 2);

  function send(event: SubmitEvent) {
    event.preventDefault();
    const message = text.trim();
    if (!message) return;
    chat.say(message);
    text = '';
    input.focus();
  }
</script>

<Glass class="composer" bind:height>
  <form onsubmit={send}>
    <button
      class="mic"
      class:open={voiceOpen}
      type="button"
      disabled
      aria-label={voiceOpen ? i18n.t('micSoon') : i18n.t('micLocked')}
    >
      <Icon name="mic" />
    </button>
    <label class="hidden" for="chat-input">{i18n.t('messageLabel')}</label>
    <input
      id="chat-input"
      bind:this={input}
      bind:value={text}
      placeholder={i18n.t('messagePlaceholder')}
      maxlength={maxLength}
      autocomplete="off"
      enterkeyhint="send"
    />
    <button class="send" type="submit" aria-label={i18n.t('send')} disabled={!text.trim()}>
      <Icon name="send" />
    </button>
  </form>
</Glass>

<style>
  :global(.composer) {
    bottom: var(--spacing-s);
  }

  form {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
  }

  button {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
  }

  .mic {
    border: 1.5px solid var(--color-border);
    color: var(--color-muted);
    cursor: default;
  }

  .mic.open {
    border-color: var(--color-accent-text);
    color: var(--color-accent-text);
  }

  input {
    flex: 1;
    min-width: 0;
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    font-size: var(--text-m);
  }

  input::placeholder {
    color: var(--color-muted);
  }

  .send {
    background: var(--color-accent);
    color: var(--color-on-accent);
    transition: opacity var(--duration-fast) var(--easing-standard);
  }

  .send:disabled {
    opacity: 0.5;
    cursor: default;
  }

  .hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
</style>
