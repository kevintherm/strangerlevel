<script lang="ts">
  import ChatHeader from '$lib/chat/ChatHeader.svelte';
  import Composer from '$lib/chat/Composer.svelte';
  import Glass from '$lib/chat/Glass.svelte';
  import LeaveSheet from '$lib/chat/LeaveSheet.svelte';
  import MessageList from '$lib/chat/MessageList.svelte';
  import { chat } from '$lib/chat/chat.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  let top = $state(0);
  let bottom = $state(0);
  let leaving = $state(false);

  const ended = $derived(chat.phase === 'ended');

  function close() {
    if (ended) chat.home();
    else leaving = true;
  }

  function leave() {
    leaving = false;
    chat.leave();
  }
</script>

<div class="frame" style:--list-top="{top}px" style:--list-bottom="{bottom}px">
  <MessageList />
  <div class="fade top" aria-hidden="true"></div>
  <div class="fade bottom" aria-hidden="true"></div>

  <ChatHeader onclose={close} bind:height={top} />

  {#if ended}
    <Glass edge="sheet" bind:height={bottom}>
      <button class="find" type="button" onclick={() => chat.find()}>{i18n.t('findNew')}</button>
    </Glass>
  {:else}
    <Composer bind:height={bottom} />
  {/if}

  {#if leaving && !ended}
    <LeaveSheet onstay={() => (leaving = false)} onleave={leave} />
  {/if}
</div>

<style>
  .frame {
    position: relative;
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
