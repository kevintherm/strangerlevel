<script lang="ts">
  import Glass from '$lib/chat/Glass.svelte';
  import AccountCard from '$lib/contacts/AccountCard.svelte';
  import ContactRow from '$lib/contacts/ContactRow.svelte';
  import { contacts } from '$lib/contacts/contacts.svelte';
  import { nav } from '$lib/contacts/nav.svelte';
  import SignInSheet from '$lib/contacts/SignInSheet.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim, rise } from '$lib/motion';
  import PhotoSheet from '$lib/photo/PhotoSheet.svelte';

  let top = $state(0);
  let signing = $state(false);
  let editingPhoto = $state(false);

  $effect(() => {
    contacts.checkGoogle();
  });
</script>

<div class="frame" style:--list-top="{top}px" in:dim>
  <div class="list">
    {#each contacts.list as contact (contact.id)}
      <div in:rise|global={'left center'}>
        <ContactRow {contact} onopen={() => nav.go('contact', contact.id)} />
      </div>
    {:else}
      <div class="empty" in:rise|global>
        <h2>{i18n.t('contactsEmpty')}</h2>
        <p>{i18n.t('contactsEmptyBody')}</p>
      </div>
    {/each}
    <AccountCard onsignin={() => (signing = true)} />
  </div>
  <div class="fade" aria-hidden="true"></div>
  <Glass class="contacts-bar" bind:height={top} enter="down">
    <button class="round" type="button" onclick={() => nav.back()} aria-label={i18n.t('backHome')}>
      <Icon name="back" />
    </button>
    <h1>{i18n.t('contacts')}</h1>
    <button class="round" type="button" onclick={() => (editingPhoto = true)} aria-label={i18n.t('photoTitle')}>
      <Icon name="camera" />
    </button>
  </Glass>
  {#if signing}
    <SignInSheet onclose={() => (signing = false)} />
  {:else if editingPhoto}
    <PhotoSheet onclose={() => (editingPhoto = false)} />
  {/if}
</div>

<style>
  .frame {
    position: fixed;
    inset: 0;
    max-width: var(--layout-max-width);
    margin: 0 auto;
    overflow: hidden;
    --list-top: 0px;
  }

  .list {
    position: absolute;
    inset: 0;
    overflow-y: auto;
    scrollbar-width: none;
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xs);
    padding: calc(var(--list-top) + var(--spacing-l)) var(--spacing-s) var(--spacing-l);
  }

  .list > :global(*) {
    flex-shrink: 0;
  }

  .empty {
    padding: var(--spacing-l) var(--spacing-s) 0;
  }

  .empty h2 {
    font-size: var(--text-xl);
    line-height: var(--leading-tight);
  }

  .empty p {
    margin-top: var(--spacing-xs);
    color: var(--color-muted);
  }

  .fade {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: calc(var(--list-top) + var(--spacing-l));
    background: linear-gradient(to bottom, var(--color-fade) 65%, var(--color-fade-clear));
    pointer-events: none;
    z-index: var(--layer-raised);
  }

  .frame :global(.contacts-bar) {
    top: var(--spacing-s);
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

  h1 {
    flex: 1;
    font: var(--weight-bold) var(--text-xl) / var(--leading-none) var(--font-display);
  }
</style>
