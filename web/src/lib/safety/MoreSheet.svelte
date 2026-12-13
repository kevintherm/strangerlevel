<script lang="ts">
  import Sheet from '$lib/chat/Sheet.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  // The chat's ⋯ menu: block, or report (which blocks too).
  let {
    onclose,
    onblock,
    onreport,
    canBlock,
  }: { onclose: () => void; onblock: () => void; onreport: () => void; canBlock: boolean } = $props();
</script>

<Sheet id="more-title" title={i18n.t('moreTitle')} {onclose}>
  {#if canBlock}
    <button class="row" type="button" onclick={onblock}>
      <span class="icon"><Icon name="block" /></span>
      <span><span class="name">{i18n.t('block')}</span><span class="what">{i18n.t('blockBody')}</span></span>
    </button>
  {/if}
  <button class="row" type="button" onclick={onreport}>
    <span class="icon"><Icon name="flag" /></span>
    <span><span class="name">{i18n.t('report')}</span><span class="what">{i18n.t('reportBody')}</span></span>
  </button>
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
