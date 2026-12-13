<script lang="ts">
  import Sheet from '$lib/chat/Sheet.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import type { ReportReason } from '$lib/realtime/protocol';

  // One tap on a reason sends the report.
  let { onclose, onreport }: { onclose: () => void; onreport: (reason: ReportReason) => void } = $props();

  const reasons: ReportReason[] = ['spam', 'abuse', 'sexual', 'minor', 'other'];
</script>

<Sheet id="report-title" title={i18n.t('reportTitle')} {onclose}>
  {#snippet text()}<p>{i18n.t('reportAnon')}</p>{/snippet}
  {#each reasons as reason (reason)}
    <button class="quiet reason" type="button" onclick={() => onreport(reason)}>{i18n.t(`reason_${reason}`)}</button>
  {/each}
  <button class="plain" type="button" onclick={onclose}>{i18n.t('cancel')}</button>
</Sheet>

<style>
  .reason {
    padding: 0 var(--spacing-l);
    text-align: left;
  }
</style>
