<script lang="ts">
  import Glass from '$lib/chat/Glass.svelte';
  import LevelRow from '$lib/chat/LevelRow.svelte';
  import Avatar from '$lib/components/Avatar.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import type { ContactInfo } from '$lib/realtime/protocol';
  import { contactName } from './names';

  let {
    contact,
    onback,
    onmore,
    height = $bindable(0),
  }: { contact?: ContactInfo; onback: () => void; onmore: () => void; height?: number } = $props();

  const name = $derived(contact ? contactName(contact) : '');
</script>

<Glass class="contact-top" bind:height enter="down">
  <div class="who">
    <button class="round" type="button" onclick={onback} aria-label={i18n.t('backContacts')}>
      <Icon name="back" />
    </button>
    <Avatar country={contact?.country} initial={name[0]?.toUpperCase()} />
    <p class="name">{name}</p>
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

  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    font-weight: var(--weight-bold);
  }
</style>
