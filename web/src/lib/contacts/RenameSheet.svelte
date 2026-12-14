<script lang="ts">
  import { untrack } from 'svelte';
  import Sheet from '$lib/chat/Sheet.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  // A private name for a contact. Empty goes back to "Kenalan dari …".
  let { name, onsave, onclose }: { name: string; onsave: (name: string) => void; onclose: () => void } = $props();

  let value = $state(untrack(() => name));
  let input: HTMLInputElement;
  $effect(() => input.focus());

  function save(event: SubmitEvent) {
    event.preventDefault();
    onsave(value.trim());
  }
</script>

<Sheet id="rename-title" title={i18n.t('rename')} {onclose}>
  {#snippet text()}<p>{i18n.t('nameHint')}</p>{/snippet}
  <form onsubmit={save}>
    <label class="hidden" for="rename-input">{i18n.t('nameLabel')}</label>
    <input id="rename-input" bind:this={input} bind:value type="text" maxlength="40" autocomplete="off" placeholder={i18n.t('namePlaceholder')} />
    <button class="primary" type="submit">{i18n.t('nameSave')}</button>
  </form>
  <button class="plain" type="button" onclick={onclose}>{i18n.t('cancel')}</button>
</Sheet>

<style>
  form {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  input {
    height: var(--size-button-m);
    padding: 0 var(--spacing-l);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    color: var(--color-text);
  }

  .primary {
    height: var(--size-button-m);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }

  .hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
</style>
