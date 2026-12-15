<script lang="ts">
  import Avatar from '$lib/components/Avatar.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { photo } from '$lib/photo/photo.svelte';
  import type { ContactInfo } from '$lib/realtime/protocol';
  import { contactName, listTime } from './names';

  // One contact in the list: name, the last message, when, and how many are new.
  let { contact, onopen }: { contact: ContactInfo; onopen: () => void } = $props();

  const name = $derived(contactName(contact));
  const preview = $derived.by(() => {
    const last = contact.last;
    if (!last) return '';
    const text = last.ms ? i18n.t('voicePreview') : (last.text ?? '');
    return last.from === 'me' ? i18n.t('youSaid', { text }) : text;
  });
</script>

<button class="row" class:new={contact.unread > 0} type="button" onclick={onopen}>
  <Avatar country={contact.country} initial={name[0]?.toUpperCase()} src={photo.contactUrl(contact.id, contact.level, !!contact.photo)} large />
  <span class="text">
    <span class="name">{#if contact.online}<span class="dot" aria-label={i18n.t('contactOnline')}></span>{/if}{name}</span>
    {#if preview}<span class="preview">{preview}</span>{/if}
  </span>
  <span class="side">
    {#if contact.at}<span class="time">{listTime(contact.at)}</span>{/if}
    {#if contact.unread}
      <span class="count" aria-label={i18n.t('newMessages', { n: contact.unread })}>{contact.unread}</span>
    {/if}
  </span>
</button>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
    width: 100%;
    min-height: calc(var(--size-avatar-l) + var(--spacing-l));
    padding: var(--spacing-s);
    border-radius: var(--radius-l);
    text-align: left;
    transition: background var(--duration-fast) var(--easing-standard);
  }

  .row:active {
    background: var(--color-fill);
  }

  .text {
    flex: 1;
    min-width: 0;
  }

  .name,
  .preview {
    display: block;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .name {
    display: flex;
    align-items: center;
    gap: var(--spacing-2xs);
    font-weight: var(--weight-medium);
  }

  .dot {
    flex-shrink: 0;
    width: var(--spacing-xs);
    height: var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-online);
  }

  .preview {
    margin-top: var(--spacing-2xs);
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .new :is(.name, .preview) {
    font-weight: var(--weight-bold);
    color: var(--color-text);
  }

  .side {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: var(--spacing-2xs);
    flex-shrink: 0;
  }

  .time {
    color: var(--color-muted);
    font-size: var(--text-xs);
  }

  .new .time {
    color: var(--color-accent-text);
    font-weight: var(--weight-bold);
  }

  .count {
    min-width: var(--size-badge);
    height: var(--size-badge);
    padding: 0 var(--spacing-2xs);
    display: grid;
    place-items: center;
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-xs) / var(--leading-none) var(--font-display);
  }
</style>
