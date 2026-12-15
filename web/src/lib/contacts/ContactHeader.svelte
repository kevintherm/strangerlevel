<script lang="ts">
  import Glass from '$lib/chat/Glass.svelte';
  import LevelRow from '$lib/chat/LevelRow.svelte';
  import Avatar from '$lib/components/Avatar.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { photo } from '$lib/photo/photo.svelte';
  import type { ContactInfo } from '$lib/realtime/protocol';
  import { contactName } from './names';

  let {
    contact,
    onback,
    onmore,
    onphoto,
    height = $bindable(0),
  }: { contact?: ContactInfo; onback: () => void; onmore: () => void; onphoto: () => void; height?: number } = $props();

  const name = $derived(contact ? contactName(contact) : '');
  const src = $derived(contact ? photo.contactUrl(contact.id, contact.level, !!contact.photo) : '');
</script>

<Glass class="contact-top" bind:height enter="down">
  <div class="who">
    <button class="round" type="button" onclick={onback} aria-label={i18n.t('backContacts')}>
      <Icon name="back" />
    </button>
    <button class="pic" type="button" onclick={onphoto} aria-label={i18n.t('photoTitle')}>
      <Avatar country={contact?.country} initial={name[0]?.toUpperCase()} {src} />
    </button>
    <div class="title">
      <p class="name">{name}</p>
      {#if contact}
        <p class="status" class:on={contact.online}>
          {#if contact.online}<span class="dot" aria-hidden="true"></span>{/if}
          {i18n.t(contact.online ? 'contactOnline' : 'contactOffline')}
        </p>
      {/if}
    </div>
    {#if contact}
      <button class="round" type="button" onclick={onmore} aria-label={i18n.t('contactMoreLabel')}>
        <Icon name="more" />
      </button>
    {/if}
  </div>
  <LevelRow />
</Glass>

<style>
  :global(.glass.contact-top) {
    top: var(--spacing-s);
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .who {
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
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

  .title {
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
    gap: var(--spacing-2xs);
    color: var(--color-muted);
    font-size: var(--text-xs);
  }

  .status.on {
    color: var(--color-online);
    font-weight: var(--weight-medium);
  }

  .dot {
    width: var(--spacing-xs);
    height: var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-online);
  }
</style>
