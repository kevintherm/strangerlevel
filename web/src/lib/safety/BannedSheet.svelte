<script lang="ts">
  import Sheet from '$lib/chat/Sheet.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  let { until, onclose }: { until: number; onclose: () => void } = $props();

  const date = $derived(new Date(until).toLocaleDateString(i18n.lang, { day: 'numeric', month: 'long', year: 'numeric' }));
  const [before, after] = $derived(i18n.t('bannedUntil').split('{date}'));
</script>

<Sheet id="banned-title" title={i18n.t('bannedTitle')} {onclose}>
  {#snippet text()}
    <p>{i18n.t('bannedBody')}</p>
    <p>{before}<b>{date}</b>{after}</p>
  {/snippet}
  <button class="quiet" type="button" onclick={onclose}>{i18n.t('ok')}</button>
</Sheet>

<style>
  b {
    color: var(--color-text);
  }
</style>
