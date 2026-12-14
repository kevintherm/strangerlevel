<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { plainMessages } from '$lib/realtime/protocol';
  import PointsSheet from './PointsSheet.svelte';

  let { onclose }: { onclose: () => void } = $props();
</script>

<PointsSheet
  id="lock-title"
  title={i18n.t('lockSheetTitle')}
  points={[
    ['unlock', i18n.t('lockWhy1', { n: plainMessages })],
    ['lock', i18n.t('lockWhy2')],
    ['server', i18n.t('lockWhy3')],
  ]}
  main={i18n.t('lockOk')}
  {onclose}
/>
