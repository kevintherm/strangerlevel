<script lang="ts">
  import Avatar from '$lib/components/Avatar.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { chat } from './chat.svelte';
  import Glass from './Glass.svelte';
  import LevelRow from './LevelRow.svelte';
  import { score } from './score.svelte';
  import { tip } from './tip.svelte';
  import { partnerName } from '$lib/contacts/partner.svelte';
  import { photo } from '$lib/photo/photo.svelte';

  let {
    onclose,
    onmore,
    onphoto,
    height = $bindable(0),
  }: { onclose: () => void; onmore: () => void; onphoto: () => void; height?: number } = $props();

  function tapAvatar() {
    if (score.level < 2 && !photo.has) tip.show('photo');
    else onphoto();
  }

  const status = $derived(
    chat.phase === 'ended'
      ? { text: i18n.t('statusGone'), live: false }
      : chat.awayUntil
        ? { text: i18n.t('statusAway'), live: false }
        : { text: i18n.t('statusOnline'), live: true },
  );
</script>

<Glass class="top" bind:height enter="down">
  <div class="who">
    <button
      class="round"
      type="button"
      onclick={onclose}
      aria-label={chat.phase === 'ended' ? i18n.t('homeLabel') : i18n.t('leaveLabel')}
    >
      <Icon name="close" />
    </button>
    <button class="pic" type="button" onclick={tapAvatar} aria-label={i18n.t('photoTitle')}>
      <Avatar country={chat.country} dim={!status.live} src={photo.peerUrl(score.level)} />
    </button>
    <div class="text">
      <p class="name">{partnerName()}</p>
      <p class="status"><span class="dot" class:live={status.live}></span>{status.text}</p>
    </div>
    {#if chat.ended !== 'reported'}
      <button class="round" type="button" onclick={onmore} aria-label={i18n.t('moreLabel')}>
        <Icon name="more" />
      </button>
    {/if}
  </div>
  <LevelRow />
</Glass>

<style>
  :global(.top) {
    top: var(--spacing-s);
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .who {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
  }

  .round {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
  }

  .pic {
    display: flex;
    flex-shrink: 0;
    border-radius: var(--radius-pill);
  }

  .text {
    flex: 1;
    min-width: 0;
  }

  .name {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    font-weight: var(--weight-bold);
    line-height: var(--leading-tight);
  }

  .status {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    color: var(--color-muted);
    font-size: var(--text-xs);
  }

  .dot {
    width: var(--spacing-xs);
    height: var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-muted);
  }

  .dot.live {
    background: var(--color-online);
  }
</style>
