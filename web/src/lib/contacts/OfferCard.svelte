<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';
  import { contacts } from './contacts.svelte';

  // Where saving each other stands, in the stranger chat: waiting for them,
  // their ask, or saved (with a private name for them). While it waits it
  // floats over the composer (floating), so it can't scroll out of reach.
  let { floating = false }: { floating?: boolean } = $props();
  let name = $state('');
  let named = $state(false);

  const icon = $derived(({ asked: 'personWait', request: 'personAdd', saved: 'personSaved' } as const)[contacts.offer as 'asked']);

  function keep(event: SubmitEvent) {
    event.preventDefault();
    contacts.rename(contacts.saved, name.trim());
    named = true;
  }
</script>

{#key contacts.offer}
  <section class="card {contacts.offer}" class:floating id={floating ? undefined : 'offer-card'} in:rise|global>
    <div class="head">
      <span class="icon"><Icon name={icon} /></span>
      <div>
        <h2>{i18n.t(`${contacts.offer as 'asked'}Title`)}</h2>
        <p>{i18n.t(`${contacts.offer as 'asked'}Body`)}</p>
      </div>
    </div>
    {#if contacts.offer === 'asked'}
      <button class="outline" type="button" onclick={() => contacts.unsave()}>{i18n.t('askedCancel')}</button>
    {:else if contacts.offer === 'request'}
      <div class="pair">
        <button class="fill" type="button" onclick={() => contacts.save()}>{i18n.t('requestYes')}</button>
        <button class="outline" type="button" onclick={() => contacts.unsave()}>{i18n.t('requestNo')}</button>
      </div>
    {:else if named}
      <p class="hint" role="status">{i18n.t('nameSaved')}</p>
    {:else}
      <form onsubmit={keep}>
        <label for="contact-name">{i18n.t('nameLabel')}</label>
        <div class="pair">
          <input id="contact-name" type="text" maxlength="40" autocomplete="off" placeholder={i18n.t('namePlaceholder')} aria-describedby="contact-name-hint" bind:value={name} />
          <button class="fill" type="submit" disabled={!name.trim()}>{i18n.t('nameSave')}</button>
        </div>
        <p class="hint" id="contact-name-hint">{i18n.t('nameHint')}</p>
      </form>
    {/if}
  </section>
{/key}

<style>
  .card {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    margin: var(--spacing-xs) 0;
    padding: var(--spacing-m);
    border-radius: var(--radius-l);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
  }

  /* Inside its glass panel: the glass is the surface. */
  .card.floating {
    margin: 0;
    padding: var(--spacing-xs);
    background: none;
    border: none;
  }

  .card:is(.request, .saved) {
    border-color: var(--color-accent-line);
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

  .saved .icon {
    background: var(--color-accent);
    color: var(--color-on-accent);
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

  form {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  label {
    font-weight: var(--weight-bold);
    font-size: var(--text-s);
  }

  .pair {
    display: flex;
    gap: var(--spacing-xs);
  }

  .pair > * {
    flex: 1;
  }

  input {
    min-width: 0;
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    color: var(--color-text);
  }

  form .fill {
    flex: 0 0 auto;
    padding: 0 var(--spacing-l);
  }

  .fill,
  .outline {
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-body);
  }

  .fill {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .fill:disabled {
    opacity: 0.5;
  }

  .outline {
    align-self: flex-start;
    padding: 0 var(--spacing-m);
    border: 1.5px solid var(--color-border);
  }

  .pair .outline {
    align-self: auto;
  }

  .hint {
    margin: 0;
    font-size: var(--text-xs);
  }
</style>
