<script lang="ts">
  import ChatHeader from '$lib/chat/ChatHeader.svelte';
  import Composer from '$lib/chat/Composer.svelte';
  import Glass from '$lib/chat/Glass.svelte';
  import LeaveSheet from '$lib/chat/LeaveSheet.svelte';
  import LockSheet from '$lib/chat/LockSheet.svelte';
  import OfferSheet from '$lib/contacts/OfferSheet.svelte';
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
  import type { ReportReason } from '$lib/realtime/protocol';
  import EmojiSheet from '$lib/reactions/EmojiSheet.svelte';
  import { reactions } from '$lib/reactions/reactions.svelte';
  import MoreSheet from '$lib/safety/MoreSheet.svelte';
  import ReportSheet from '$lib/safety/ReportSheet.svelte';
  import MicSheet from '$lib/voice/MicSheet.svelte';
  import { recorder } from '$lib/voice/recorder.svelte';

  let top = $state(0);
  let bottom = $state(0);
  let sheet = $state<'' | 'leave' | 'more' | 'report' | 'lock' | 'offer' | 'games'>('');

  const ended = $derived(chat.phase === 'ended');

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

  function block() {
    shut();
    chat.block();
  }

  function report(reason: ReportReason) {
    shut();
    chat.report(reason);
  }
</script>

<div class="frame" style:--list-top="{top}px" style:--list-bottom="{bottom}px" in:dim {@attach fitVisible}>
  <MessageList onlock={() => (sheet = 'lock')} />
  <div class="fade top" aria-hidden="true"></div>
  <div class="fade bottom" aria-hidden="true"></div>

  <ChatHeader onclose={close} onmore={() => (sheet = 'more')} onsave={() => (sheet = 'offer')} bind:height={top} />

  {#if ended}
    <Glass edge="sheet" bind:height={bottom} enter="up" exit>
      <button class="find" type="button" onclick={() => chat.find()}>{i18n.t('findNew')}</button>
    </Glass>
  {:else}
    <Composer bind:height={bottom} ongame={() => (games.live ? (games.shown = true) : (sheet = 'games'))} />
  {/if}

  {#if recorder.problem}
    <MicSheet busy={recorder.problem === 'busy'} onclose={() => (recorder.problem = '')} />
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
  {:else if ngobrol.writing && !ended}
    <TruthsSheet onclose={() => (ngobrol.writing = false)} />
  {/if}

  {#if games.shown && !ended}
    <GameScreen />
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
