<script lang="ts">
  import Sheet from '$lib/chat/Sheet.svelte';
  import Icon, { type IconName } from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  // A contact's ⋯ menu: rename, delete, block or report.
  type Pick = 'rename' | 'forget' | 'block' | 'report';
  let { title, onclose, onpick }: { title: string; onclose: () => void; onpick: (what: Pick) => void } = $props();

  const rows: [Pick, IconName, string, string, boolean][] = [
    ['rename', 'pencil', 'rename', 'nameHint', false],
    ['forget', 'trash', 'forget', 'forgetBody', true],
    ['block', 'block', 'block', 'contactBlockBody', true],
    ['report', 'flag', 'report', 'contactReportBody', true],
  ];
</script>

<Sheet id="contact-more-title" {title} {onclose}>
  {#each rows as [what, icon, name, body, danger] (what)}
    <button class="row" type="button" onclick={() => onpick(what)}>
      <span class="icon" class:danger><Icon name={icon} /></span>
      <span><span class="name">{i18n.t(name as 'rename')}</span><span class="what">{i18n.t(body as 'nameHint')}</span></span>
    </button>
  {/each}
  <button class="plain" type="button" onclick={onclose}>{i18n.t('cancel')}</button>
</Sheet>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
    min-height: calc(var(--size-touch) + var(--spacing-xl));
    padding: var(--spacing-s) var(--spacing-m) var(--spacing-s) var(--spacing-s);
    border-radius: var(--radius-in-sheet);
    background: var(--color-fill);
    text-align: left;
  }

  .icon {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }

  .icon.danger {
    background: var(--color-danger-soft);
    color: var(--color-danger);
  }

  .name,
  .what {
    display: block;
  }

  .name {
    font-weight: var(--weight-bold);
  }

  .what {
    margin-top: var(--spacing-2xs);
    color: var(--color-muted);
    font-size: var(--text-s);
  }
</style>
