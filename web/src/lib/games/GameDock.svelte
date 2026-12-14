<script lang="ts">
  import { tokens } from '$design';
  import Glass from '$lib/chat/Glass.svelte';
  import { chat } from '$lib/chat/chat.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { socket } from '$lib/realtime/socket.svelte';
  import { drawing } from './drawing.svelte';
  import { games } from './games.svelte';

  // The game's bottom bar. The drawer gets the inks, undo and clear; the
  // field takes a Word Chain word on your turn, or else a chat message,
  // since the chat goes on during the game. The guesser's messages are
  // guesses too: one that misses goes in the chat.
  let { ink = $bindable(0), height = $bindable(0) }: { ink?: number; height?: number } = $props();

  let text = $state('');
  let input = $state<HTMLInputElement>();

  const v = $derived(games.view);
  const playing = $derived(v.phase === 'play');
  const mode = $derived(
    playing && v.kind === 'doodle' && !v.draw ? 'guess' : playing && v.kind === 'chain' && v.turn ? 'word' : 'say',
  );
  const letter = $derived((v.letter ?? '').toUpperCase());
  const inks = ['gameInkBlack', 'gameInkRed', 'gameInkBlue', 'gameInkYellow'] as const;
  const colors = [tokens.color.ink0, tokens.color.ink1, tokens.color.ink2, tokens.color.ink3];

  function send(event: SubmitEvent) {
    event.preventDefault();
    const value = text.trim();
    if (!value) return;
    if (mode === 'guess') games.guess(value);
    else if (mode === 'word') games.word(value);
    else chat.say(value);
    text = '';
    input?.focus();
  }

  function undo() {
    const s = drawing.last();
    if (!s) return;
    drawing.add({ s, undo: true });
    socket.send({ t: 'ink', ink: { s, undo: true } });
  }

  function clear() {
    drawing.add({ s: 0, clear: true });
    socket.send({ t: 'ink', ink: { s: 0, clear: true } });
  }
</script>

<Glass class="game-dock" bind:height enter="up">
  {#if playing && v.draw}
    <div class="tools" role="toolbar" aria-label={i18n.t('gameTools')}>
      {#each inks as name, i (name)}
        <button class="ink" type="button" style:--ink={colors[i]} aria-label={i18n.t(name)} aria-pressed={ink === i} onclick={() => (ink = i)}></button>
      {/each}
      <span class="gap"></span>
      <button class="round" type="button" aria-label={i18n.t('gameUndo')} onclick={undo}><Icon name="undo" /></button>
      <button class="round" type="button" aria-label={i18n.t('gameClear')} onclick={clear}><Icon name="trash" /></button>
    </div>
  {/if}
  <form onsubmit={send}>
    {#if mode === 'word'}<span class="letter" aria-hidden="true">{letter}</span>{/if}
    <label class="hidden" for="game-input">{i18n.t(mode === 'guess' ? 'gameGuessLabel' : mode === 'word' ? 'gameWordLabel' : 'messageLabel')}</label>
    <input
      id="game-input"
      bind:this={input}
      bind:value={text}
      placeholder={mode === 'guess' ? i18n.t('gameGuessHere') : mode === 'word' ? i18n.t('gameWordFrom', { letter }) : i18n.t('messagePlaceholder')}
      maxlength={mode === 'word' ? 40 : undefined}
      autocomplete="off"
      autocapitalize="off"
      enterkeyhint="send"
    />
    <button class="send" type="submit" aria-label={i18n.t(mode === 'guess' ? 'gameSendGuess' : mode === 'word' ? 'gameSendWord' : 'send')} disabled={!text.trim()}>
      <Icon name="send" />
    </button>
  </form>
</Glass>

<style>
  :global(.game-dock) {
    bottom: var(--spacing-s);
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .tools,
  form {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
  }

  .gap {
    flex: 1;
  }

  button,
  .letter {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
  }

  .ink {
    background: var(--ink);
    border: var(--size-swatch) solid transparent;
    box-shadow: inset 0 0 0 var(--size-swatch) var(--color-surface);
  }

  .ink[aria-pressed='true'] {
    border-color: var(--color-accent);
  }

  .round {
    background: var(--color-fill);
  }

  .letter {
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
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
  }

  .send:disabled {
    opacity: 0.5;
  }

  .hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
</style>
