<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { maxAnswer, maxLength } from '$lib/realtime/protocol';
  import { games } from '$lib/games/games.svelte';
  import AnswerBar from '$lib/ngobrol/AnswerBar.svelte';
  import { ngobrol } from '$lib/ngobrol/ngobrol.svelte';
  import { dim } from '$lib/motion';
  import ReplyBar from '$lib/reply/ReplyBar.svelte';
  import { reply } from '$lib/reply/reply.svelte';
  import HoldBar from '$lib/voice/HoldBar.svelte';
  import RecordBar from '$lib/voice/RecordBar.svelte';
  import { recorder } from '$lib/voice/recorder.svelte';
  import ComposerTip from './ComposerTip.svelte';
  import Glass from './Glass.svelte';
  import { hold } from './hold.svelte';
  import { talking } from './talk.svelte';
  import { tip } from './tip.svelte';
  import Tray from './Tray.svelte';

  // Like WhatsApp: "+", the field, and one button that sends what's typed or,
  // held, records a voice note. ongame enables the "+" tray; onsave adds the
  // Contacts tile (stranger chat only). online defaults to true for strangers.
  let {
    height = $bindable(0),
    ongame,
    onsave,
    online = true,
  }: { height?: number; ongame?: () => void; onsave?: () => void; online?: boolean } = $props();

  let text = $state('');
  let input = $state<HTMLInputElement>();
  let tray = $state(false);

  const voiceOpen = $derived(talking.now.score.level >= 2);
  const typed = $derived(!!text.trim());
  const recording = $derived(recorder.state === 'recording' || recorder.state === 'full');
  // Locked by sliding up, started from a keyboard, or a minute is up: the bin and send finish it.
  const barred = $derived(recording && (!hold.held || recorder.state === 'full'));

  // A Same Question round is open: the field sends the answer (stranger chat only).
  const answering = $derived(!!ongame && ngobrol.answering && !!games.view.talk?.question);

  function send(event: SubmitEvent) {
    event.preventDefault();
    const message = text.trim();
    if (!message) return;
    if (answering) void ngobrol.answer(message);
    else talking.now.say(message);
    text = '';
    input?.focus();
  }

  function press(event: PointerEvent) {
    tray = false;
    if (voiceOpen) hold.press(event, typed, () => tip.show('hold'));
  }

  function tap(event: MouseEvent) {
    if (hold.swallow()) return event.preventDefault();
    if (typed) return; // the form sends it
    if (!voiceOpen) tip.show('mic');
    // A keyboard can't hold: it records until the bin or send.
    else if (event.detail === 0) void recorder.start();
  }
</script>

{#if tray && ongame}
  <Tray bottom={height} onclose={() => (tray = false)} {ongame} {onsave} {online} />
{/if}

<ComposerTip {height} />

<Glass class="composer" bind:height enter="up" exit>
  {#if answering}
    <AnswerBar />
  {:else if reply.to}
    <ReplyBar />
  {/if}
  {#if barred}
    <RecordBar />
  {:else}
    <form onsubmit={send} in:dim>
      {#if hold.held}
        <HoldBar />
      {:else}
        {#if ongame}
          <button class="plus" class:open={tray} type="button" aria-expanded={tray} aria-label={i18n.t(tray ? 'plusClose' : 'plusLabel')} onclick={() => (tray = !tray)}>
            <Icon name="plus" />
          </button>
        {/if}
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
      {/if}
      <button
        class="main"
        class:held={hold.held}
        class:locked={!typed && !voiceOpen}
        type={typed ? 'submit' : 'button'}
        aria-label={typed ? i18n.t('send') : voiceOpen ? i18n.t('micRecord') : i18n.t('micLocked')}
        onpointerdown={press}
        onclick={tap}
        oncontextmenu={(e) => e.preventDefault()}
      >
        <Icon name={typed ? 'send' : 'mic'} />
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

  .plus {
    background: var(--color-fill);
    transition:
      rotate var(--duration-base) var(--easing-standard),
      background var(--duration-base) var(--easing-standard);
  }

  .plus.open {
    rotate: 45deg;
    background: var(--color-accent);
    color: var(--color-on-accent);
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

  /* Held, it grows under the finger without moving the row. */
  .main {
    background: var(--color-accent);
    color: var(--color-on-accent);
    touch-action: none;
    user-select: none;
    -webkit-user-select: none;
    -webkit-touch-callout: none;
    transition:
      width var(--duration-fast) var(--easing-standard),
      height var(--duration-fast) var(--easing-standard),
      margin var(--duration-fast) var(--easing-standard);
  }

  .main.held {
    width: var(--size-hold);
    height: var(--size-hold);
    margin: calc((var(--size-touch) - var(--size-hold)) / 2);
  }

  .main.locked {
    background: none;
    border: 1.5px solid var(--color-border);
    color: var(--color-muted);
  }

  .hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
</style>
