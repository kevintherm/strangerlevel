<script lang="ts">
  import GlassChip from '$lib/components/GlassChip.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { pop } from '$lib/motion';
  import { contacts } from './contacts.svelte';
  import { nav } from './nav.svelte';

  // On home once there's a contact (or an account to have them in), with
  // the number of new messages.
  const label = $derived(contacts.unread ? i18n.t('contactsNew', { n: contacts.unread }) : i18n.t('contacts'));
</script>

{#if contacts.list.length || contacts.signed}
  <span class="wrap" in:pop={'center'}>
    <GlassChip onclick={() => nav.go('contacts')} {label}>
      <Icon name="contacts" size={18} />{i18n.t('contacts')}
    </GlassChip>
    {#key contacts.unread}
      {#if contacts.unread}
        <span class="badge" aria-hidden="true" in:pop={'center'}>{contacts.unread > 99 ? '99+' : contacts.unread}</span>
      {/if}
    {/key}
  </span>
{/if}

<style>
  .wrap {
    position: relative;
    display: inline-flex;
  }

  .badge {
    position: absolute;
    top: calc(-1 * var(--spacing-2xs));
    right: calc(-1 * var(--spacing-2xs));
    min-width: var(--size-badge);
    height: var(--size-badge);
    padding: 0 var(--spacing-2xs);
    display: grid;
    place-items: center;
    border-radius: var(--radius-pill);
    border: 2px solid var(--color-bg);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-xs) / var(--leading-none) var(--font-display);
    pointer-events: none;
  }
</style>
