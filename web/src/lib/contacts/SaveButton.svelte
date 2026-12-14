<script lang="ts">
  import { chat } from '$lib/chat/chat.svelte';
  import { score } from '$lib/chat/score.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { pop, still } from '$lib/motion';
  import { contacts } from './contacts.svelte';

  // In the stranger chat's header from Lv 2: ask to save each other. Once
  // asked or saved it only says where that stands.
  let { onsave }: { onsave: () => void } = $props();

  const live = $derived(chat.phase === 'chat' && score.level >= 2 && contacts.offer !== 'closed');
  const state = $derived(
    contacts.offer === 'saved'
      ? { icon: 'personSaved' as const, label: i18n.t('savedLabel') }
      : contacts.offer === 'asked'
        ? { icon: 'personWait' as const, label: i18n.t('waitingLabel') }
        : { icon: 'personAdd' as const, label: i18n.t('saveLabel') },
  );

  // Saved: back to the card, wherever the chat has scrolled since.
  function tap() {
    if (contacts.offer === 'saved') document.getElementById('offer-card')?.scrollIntoView({ behavior: still() ? 'auto' : 'smooth', block: 'center' });
    else if (!contacts.offer && live) onsave();
  }
</script>

{#if live || contacts.offer === 'saved'}
  <button
    class="round"
    class:saved={contacts.offer === 'saved'}
    type="button"
    aria-label={state.label}
    aria-disabled={(!!contacts.offer && contacts.offer !== 'saved') || !live}
    onclick={tap}
    in:pop={'center'}
  >
    <Icon name={state.icon} />
  </button>
{/if}

<style>
  .round {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    transition:
      background var(--duration-base) var(--easing-standard),
      color var(--duration-base) var(--easing-standard);
  }

  .saved {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }
</style>
