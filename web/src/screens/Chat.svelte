<script lang="ts">
  import { tokens } from '$design';
  import CallBar from '$lib/call/CallBar.svelte';
  import CallScreen from '$lib/call/CallScreen.svelte';
  import CallSheet from '$lib/call/CallSheet.svelte';
  import CallSound from '$lib/call/CallSound.svelte';
  import { call } from '$lib/call/call.svelte';
  import ChatHeader from '$lib/chat/ChatHeader.svelte';
  import Composer from '$lib/chat/Composer.svelte';
  import Glass from '$lib/chat/Glass.svelte';
  import LeaveSheet from '$lib/chat/LeaveSheet.svelte';
  import LockSheet from '$lib/chat/LockSheet.svelte';
  import OfferCard from '$lib/contacts/OfferCard.svelte';
  import OfferSheet from '$lib/contacts/OfferSheet.svelte';
  import { contacts } from '$lib/contacts/contacts.svelte';
  import MessageList from '$lib/chat/MessageList.svelte';
  import GameScreen from '$lib/games/GameScreen.svelte';
  import GameSheet from '$lib/games/GameSheet.svelte';
  import TruthsSheet from '$lib/ngobrol/TruthsSheet.svelte';
  import { ngobrol } from '$lib/ngobrol/ngobrol.svelte';
  import { games } from '$lib/games/games.svelte';
  import { chat } from '$lib/chat/chat.svelte';
  import { fitVisible } from '$lib/chat/visible';
  import { dim } from '$lib/motion';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import PhotoSheet from '$lib/photo/PhotoSheet.svelte';
  import type { ReportReason } from '$lib/realtime/protocol';
  import EmojiSheet from '$lib/reactions/EmojiSheet.svelte';
  import { reactions } from '$lib/reactions/reactions.svelte';
  import MoreSheet from '$lib/safety/MoreSheet.svelte';
  import ReportSheet from '$lib/safety/ReportSheet.svelte';
  import MicSheet from '$lib/voice/MicSheet.svelte';
  import { recorder } from '$lib/voice/recorder.svelte';

  let top = $state(0);
  let bottom = $state(0);
  let bar = $state(0);
  let offerHeight = $state(0);
  let sheet = $state<'' | 'leave' | 'more' | 'report' | 'lock' | 'offer' | 'games' | 'photo'>('');

  const ended = $derived(chat.phase === 'ended');
  // The call goes on behind the chat: its bar sits under the header.
  const behind = $derived(call.live && !call.shown && !call.audioOnly && !ended);
  const sound = $derived(call.live && (!call.shown || call.audioOnly) && !ended);
  const listTop = $derived(behind ? top + tokens.spacing.xs + bar : top);
  // Saving each other, while it waits for an answer: floats over the composer.
  const asking = $derived(!ended && (contacts.offer === 'asked' || contacts.offer === 'request'));
  const listBottom = $derived(asking ? bottom + tokens.spacing.xs + offerHeight : bottom);

  // A chat that ends mid-recording throws the recording away.
  $effect(() => {
    if (ended) recorder.cancel();
  });
  const shut = () => (sheet = '');

  function close() {
    if (ended) chat.home();
    else sheet = 'leave';
  }

  function leave() {
    shut();
    chat.leave();
  }

  // ⋯ in the call: put the call away, then the same sheet as the chat's.
  function more() {
    call.shown = false;
    sheet = 'more';
  }

  function block() {
    shut();
    chat.block();
  }

  function report(reason: ReportReason) {
    shut();
    chat.report(reason);
  }
</script>

<div class="frame" style:--list-top="{listTop}px" style:--list-bottom="{listBottom}px" style:--composer="{bottom}px" in:dim {@attach fitVisible}>
  <MessageList onlock={() => (sheet = 'lock')} />
  <div class="fade top" aria-hidden="true"></div>
  <div class="fade bottom" aria-hidden="true"></div>

  <ChatHeader onclose={close} onmore={() => (sheet = 'more')} onphoto={() => (sheet = 'photo')} bind:height={top} />
  {#if behind}
    <CallBar top={top + tokens.spacing.s + tokens.spacing.xs} bind:height={bar} />
  {/if}
  {#if sound}<CallSound />{/if}

  {#if ended}
    <Glass edge="sheet" bind:height={bottom} enter="up" exit>
      <button class="find" type="button" onclick={() => chat.find()}>{i18n.t('findNew')}</button>
    </Glass>
  {:else}
    <Composer bind:height={bottom} ongame={() => (games.live ? (games.shown = true) : (sheet = 'games'))} onsave={() => (sheet = 'offer')} />
  {/if}

  {#if asking}
    <Glass class="offer-float" bind:height={offerHeight} enter="up" exit><OfferCard floating /></Glass>
  {/if}

  {#if recorder.problem}
    <MicSheet busy={recorder.problem === 'busy'} onclose={() => (recorder.problem = '')} />
  {:else if call.sheet === 'camera'}
    <CallSheet camera />
  {:else if call.sheet === 'ask' && !ended}
    <CallSheet />
  {:else if reactions.all}
    <EmojiSheet seq={reactions.all} />
  {:else if sheet === 'leave' && !ended}
    <LeaveSheet onstay={shut} onleave={leave} />
  {:else if sheet === 'more'}
    <MoreSheet onclose={shut} onblock={block} onreport={() => (sheet = 'report')} canBlock={chat.ended !== 'blocked'} />
  {:else if sheet === 'report'}
    <ReportSheet onclose={shut} onreport={report} />
  {:else if sheet === 'lock'}
    <LockSheet onclose={shut} />
  {:else if sheet === 'offer' && !ended}
    <OfferSheet onclose={shut} />
  {:else if sheet === 'games' && !ended}
    <GameSheet onclose={shut} />
  {:else if sheet === 'photo'}
    <PhotoSheet onclose={shut} />
  {:else if ngobrol.writing && !ended}
    <TruthsSheet onclose={() => (ngobrol.writing = false)} />
  {/if}

  {#if games.shown && !ended}
    <GameScreen />
  {/if}

  {#if call.shown && !call.audioOnly && (call.live || (call.ringing && call.view.by === 'me')) && !ended}
    <CallScreen onmore={more} />
  {/if}
</div>

<style>
  /* Fixed, so the page can't scroll it away when the keyboard opens. */
  .frame {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    height: 100dvh;
    max-width: var(--layout-max-width);
    margin: 0 auto;
    overflow: hidden;
    /* The list clears the floating bars, plus a little air. */
    --list-top: 0px;
    --list-bottom: 0px;
  }

  .frame :global(.list) {
    padding-top: calc(var(--list-top) + var(--spacing-l));
    padding-bottom: calc(var(--list-bottom) + var(--spacing-l));
  }

  /* Scroll edge: content dims before it slides under a floating bar. */
  .fade {
    position: absolute;
    left: 0;
    right: 0;
    pointer-events: none;
    z-index: var(--layer-raised);
  }

  .fade.top {
    top: 0;
    height: calc(var(--list-top) + var(--spacing-l));
    background: linear-gradient(to bottom, var(--color-fade) 70%, var(--color-fade-clear));
  }

  .frame :global(.offer-float) {
    bottom: calc(var(--spacing-s) + var(--composer) + var(--spacing-xs));
  }

  .fade.bottom {
    bottom: 0;
    height: calc(var(--list-bottom) + var(--spacing-l));
    background: linear-gradient(to top, var(--color-fade) 55%, var(--color-fade-clear));
  }

  .find {
    width: 100%;
    height: var(--size-button-m);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }
</style>
