<script lang="ts">
  import { untrack } from 'svelte';
  import { tokens } from '$design';
  import CallBar from '$lib/call/CallBar.svelte';
  import CallScreen from '$lib/call/CallScreen.svelte';
  import CallSheet from '$lib/call/CallSheet.svelte';
  import CallSound from '$lib/call/CallSound.svelte';
  import { call } from '$lib/call/call.svelte';
  import Card from '$lib/chat/Card.svelte';
  import Composer from '$lib/chat/Composer.svelte';
  import { talking } from '$lib/chat/talk.svelte';
  import { fitVisible } from '$lib/chat/visible';
  import ContactHeader from '$lib/contacts/ContactHeader.svelte';
  import ContactMessages from '$lib/contacts/ContactMessages.svelte';
  import ContactMoreSheet from '$lib/contacts/ContactMoreSheet.svelte';
  import { contacts } from '$lib/contacts/contacts.svelte';
  import { nav } from '$lib/contacts/nav.svelte';
  import { contactName } from '$lib/contacts/names';
  import RenameSheet from '$lib/contacts/RenameSheet.svelte';
  import { talk } from '$lib/contacts/talk.svelte';
  import GameScreen from '$lib/games/GameScreen.svelte';
  import GameSheet from '$lib/games/GameSheet.svelte';
  import { games } from '$lib/games/games.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim } from '$lib/motion';
  import TruthsSheet from '$lib/ngobrol/TruthsSheet.svelte';
  import { ngobrol } from '$lib/ngobrol/ngobrol.svelte';
  import PhotoSheet from '$lib/photo/PhotoSheet.svelte';
  import type { ReportReason } from '$lib/realtime/protocol';
  import EmojiSheet from '$lib/reactions/EmojiSheet.svelte';
  import { reactions } from '$lib/reactions/reactions.svelte';
  import ReportSheet from '$lib/safety/ReportSheet.svelte';
  import MicSheet from '$lib/voice/MicSheet.svelte';
  import { recorder } from '$lib/voice/recorder.svelte';

  let top = $state(0);
  let bar = $state(0);
  let bottom = $state(0);
  let sheet = $state<'' | 'more' | 'rename' | 'report' | 'game' | 'photo'>('');

  const contact = $derived(contacts.find(nav.contact));
  const calling = $derived(call.live && !call.shown && !call.audioOnly);

  $effect(() => {
    const id = nav.contact;
    untrack(() => {
      ngobrol.reset();
      games.useContact(id);
      call.useContact(id);
      talk.open(id);
      talking.show(talk);
    });
    return () =>
      untrack(() => {
        recorder.cancel();
        call.useContact(0);
        games.useContact(0);
        ngobrol.reset();
        talk.close();
        talking.reset();
      });
  });

  const shut = () => (sheet = '');

  function pick(what: 'rename' | 'forget' | 'block' | 'report') {
    if (what === 'rename' || what === 'report') return (sheet = what);
    shut();
    if (what === 'forget') contacts.forget(nav.contact);
    else contacts.block(nav.contact);
    nav.back();
  }

  function rename(name: string) {
    shut();
    contacts.rename(nav.contact, name);
    if (contact) contact.name = name;
  }

  function report(reason: ReportReason) {
    shut();
    contacts.report(nav.contact, reason);
    nav.back();
  }
</script>

<div class="frame" style:--list-top="{top + (calling ? bar + tokens.spacing.xs : 0)}px" style:--list-bottom="{bottom}px" in:dim {@attach fitVisible}>
  <ContactMessages />
  <div class="fade top" aria-hidden="true"></div>
  <div class="fade bottom" aria-hidden="true"></div>
  <ContactHeader {contact} onback={() => nav.back()} onmore={() => (sheet = 'more')} onphoto={() => (sheet = 'photo')} bind:height={top} />
  {#if calling}<CallBar top={top + tokens.spacing.s + tokens.spacing.xs} bind:height={bar} />{/if}
  {#if talk.gone}
    <div class="gone"><Card title={i18n.t('contactGone')} body={i18n.t('contactGoneBody')} /></div>
  {:else}
    <Composer bind:height={bottom} ongame={() => (sheet = 'game')} online={!!contact?.online} />
  {/if}

  {#if games.shown && games.view.phase !== 'none' && games.view.phase !== 'asked'}<GameScreen />{/if}
  <CallSound />
  {#if call.shown && (call.ringing || call.live)}<CallScreen onmore={() => (sheet = 'more')} />{/if}

  {#if recorder.problem}
    <MicSheet busy={recorder.problem === 'busy'} onclose={() => (recorder.problem = '')} />
  {:else if reactions.all}
    <EmojiSheet seq={reactions.all} />
  {:else if sheet === 'game'}
    <GameSheet onclose={shut} />
  {:else if sheet === 'photo'}
    <PhotoSheet onclose={shut} />
  {:else if ngobrol.writing}
    <TruthsSheet onclose={() => (ngobrol.writing = false)} />
  {:else if call.sheet}
    <CallSheet camera={call.sheet === 'camera'} />
  {:else if sheet === 'more'}
    <ContactMoreSheet title={contact ? contactName(contact) : ''} onclose={shut} onpick={pick} />
  {:else if sheet === 'rename'}
    <RenameSheet name={contact?.name ?? ''} onsave={rename} onclose={shut} />
  {:else if sheet === 'report'}
    <ReportSheet onclose={shut} onreport={report} />
  {/if}
</div>

<style>
  .frame {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    height: 100dvh;
    max-width: var(--layout-max-width);
    margin: 0 auto;
    overflow: hidden;
    --list-top: 0px;
    --list-bottom: 0px;
  }

  .frame :global(.list) {
    padding-top: calc(var(--list-top) + var(--spacing-l));
    padding-bottom: calc(var(--list-bottom) + var(--spacing-l));
  }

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

  .gone {
    position: absolute;
    left: var(--spacing-s);
    right: var(--spacing-s);
    bottom: var(--spacing-s);
    z-index: var(--layer-sticky);
  }
</style>
