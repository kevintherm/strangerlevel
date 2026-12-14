<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { maxAnswer, maxLength } from '$lib/realtime/protocol';
  import { games } from '$lib/games/games.svelte';
  import AnswerBar from '$lib/ngobrol/AnswerBar.svelte';
  import { call } from '$lib/call/call.svelte';
  import { ngobrol } from '$lib/ngobrol/ngobrol.svelte';
  import { tokens } from '$design';
  import { dim, rise } from '$lib/motion';
  import ReplyBar from '$lib/reply/ReplyBar.svelte';
  import { reply } from '$lib/reply/reply.svelte';
  import RecordBar from '$lib/voice/RecordBar.svelte';
  import { recorder } from '$lib/voice/recorder.svelte';
  import Glass from './Glass.svelte';
  import { talking } from './talk.svelte';

  // ongame: the stranger chat's game button (Lv 3 games); contact chats have none.
  let { height = $bindable(0), ongame }: { height?: number; ongame?: () => void } = $props();

  let text = $state('');
  let input = $state<HTMLInputElement>();

  const voiceOpen = $derived(talking.now.score.level >= 2);
  const gameOpen = $derived(talking.now.score.level >= 3);
  const recording = $derived(recorder.state === 'recording' || recorder.state === 'full');
  let tip = $state<'' | 'mic' | 'game'>('');
  let tipTimer: ReturnType<typeof setTimeout> | undefined;

  // A locked button only says when it opens, for a few seconds.
  function locked(which: 'mic' | 'game') {
    tip = tip === which ? '' : which;
    clearTimeout(tipTimer);
    if (tip) tipTimer = setTimeout(() => (tip = ''), tokens.duration.hint);
  }
  const mic = () => (voiceOpen ? void recorder.start() : locked('mic'));
  const game = () => (gameOpen ? ongame?.() : locked('game'));

  const tipKeys = $derived(
    tip === 'mic' ? (['micLocked', 'micTipBody'] as const)
    : tip === 'game' ? (['gameLocked', 'gameLockedBody'] as const)
    : call.lockTip && ongame ? (['callLocked', 'callLockedBody'] as const)
    : talking.now.score.solo ? (['soloTitle', 'soloBody'] as const)
    : recorder.waiting ? (['micAskTitle', 'micAskBody'] as const)
    : null,
  );
  // A Same Question round is open: the field sends the answer (stranger chat only).
  const answering = $derived(!!ongame && ngobrol.answering && !!games.view.talk?.question);

  $effect(() => {
    if ((tip === 'mic' && voiceOpen) || (tip === 'game' && gameOpen)) tip = '';
  });

  function send(event: SubmitEvent) {
    event.preventDefault();
    const message = text.trim();
    if (!message) return;
    if (answering) void ngobrol.answer(message);
    else talking.now.say(message);
    text = '';
    input?.focus();
  }
</script>

{#if tipKeys}
  {#key tipKeys[0]}
    <div class="tip" role="status" transition:rise style:bottom="calc({height}px + var(--spacing-s) + var(--spacing-xs))">
      <p class="tip-title">{i18n.t(tipKeys[0])}</p>
      <p>{i18n.t(tipKeys[1])}</p>
    </div>
  {/key}
{/if}

<Glass class="composer" bind:height enter="up" exit>
  {#if answering}
    <AnswerBar />
  {:else if reply.to}
    <ReplyBar />
  {/if}
  {#if recording}
  <RecordBar />
  {:else}
  <form onsubmit={send} in:dim>
    {#if ongame}
      <button class="mic" class:open={gameOpen} type="button" onclick={game} aria-label={gameOpen ? i18n.t('gameOpen') : i18n.t('gameLocked')}>
        <Icon name="game" />
      </button>
    {/if}
    <button
      class="mic"
      class:open={voiceOpen}
      type="button"
      onclick={mic}
      aria-label={voiceOpen ? i18n.t('micRecord') : i18n.t('micLocked')}
    >
      <Icon name="mic" />
    </button>
    <label class="hidden" for="chat-input">{i18n.t(answering ? 'talkAnswerLabel' : 'messageLabel')}</label>
    <input
      id="chat-input"
      bind:this={input}
      bind:value={text}
      placeholder={i18n.t(answering ? 'talkAnswerHere' : 'messagePlaceholder')}
      maxlength={answering ? maxAnswer : maxLength}
      autocomplete="off"
      enterkeyhint="send"
    />
    <button class="send" type="submit" aria-label={i18n.t('send')} disabled={!text.trim()}>
      <Icon name="send" />
    </button>
  </form>
  {/if}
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

  .tip {
    position: absolute;
    left: var(--spacing-s);
    max-width: calc(100% - 2 * var(--spacing-s));
    padding: var(--spacing-s) var(--spacing-m);
    border-radius: var(--radius-bubble);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge);
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    z-index: var(--layer-sticky);
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .tip-title {
    color: var(--color-text);
    font-weight: var(--weight-bold);
  }

  .hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
</style>
