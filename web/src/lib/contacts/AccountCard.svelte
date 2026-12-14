<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';
  import { contacts } from './contacts.svelte';
  import { nav } from './nav.svelte';

  // Under the contacts: the risk of staying signed out, or the account they're in.
  let { onsignin }: { onsignin: () => void } = $props();
</script>

<section class="card" in:rise|global>
  <div class="head">
    <span class="icon"><Icon name={contacts.signed ? 'check' : 'phone'} /></span>
    <div>
      <h2>{i18n.t(contacts.signed ? 'signedTitle' : 'notSignedTitle')}</h2>
      <p>{i18n.t(contacts.signed ? 'signedBody' : 'notSignedBody')}</p>
      {#if contacts.signed && nav.signedNow}<p role="status">{i18n.t('signedNow')}</p>{/if}
    </div>
  </div>
  {#if contacts.signed}
    <button class="outline" type="button" onclick={() => contacts.signOut()}>{i18n.t('signOut')}</button>
  {:else if contacts.google}
    <button class="outline accent" type="button" onclick={onsignin}>{i18n.t('signInGoogle')}</button>
  {/if}
</section>

<style>
  .card {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-m);
    margin-top: var(--spacing-l);
    padding: var(--spacing-m);
    border-radius: var(--radius-xl);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
  }

  .head {
    display: flex;
    align-items: flex-start;
    gap: var(--spacing-s);
  }

  .icon {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-chip);
    height: var(--size-chip);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }

  h2 {
    font-size: var(--text-l);
    line-height: var(--leading-tight);
  }

  p {
    margin-top: var(--spacing-2xs);
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .outline {
    height: var(--size-button-m);
    border-radius: var(--radius-pill);
    border: 1.5px solid var(--color-border);
    font-weight: var(--weight-bold);
  }

  .accent {
    border-color: var(--color-accent-line);
    color: var(--color-accent-text);
  }
</style>
