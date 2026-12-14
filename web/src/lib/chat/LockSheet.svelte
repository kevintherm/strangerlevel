<script lang="ts">
  import Icon, { type IconName } from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { plainMessages } from '$lib/realtime/protocol';
  import Sheet from './Sheet.svelte';

  let { onclose }: { onclose: () => void } = $props();

  const points: [IconName, string][] = $derived([
    ['unlock', i18n.t('lockWhy1', { n: plainMessages })],
    ['lock', i18n.t('lockWhy2')],
    ['server', i18n.t('lockWhy3')],
  ]);
</script>

<Sheet id="lock-title" title={i18n.t('lockSheetTitle')} {onclose}>
  {#snippet text()}
    <ul>
      {#each points as [icon, line] (icon)}
        <li><Icon name={icon} />{line}</li>
      {/each}
    </ul>
  {/snippet}
  <button class="primary" type="button" onclick={onclose}>{i18n.t('lockOk')}</button>
</Sheet>

<style>
  ul {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    margin: var(--spacing-m) 0 var(--spacing-xs);
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    align-items: flex-start;
    gap: var(--spacing-s);
  }

  li :global(svg) {
    color: var(--color-accent-text);
  }
</style>
