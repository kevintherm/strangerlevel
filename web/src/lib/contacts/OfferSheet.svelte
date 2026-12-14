<script lang="ts">
  import PointsSheet from '$lib/chat/PointsSheet.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { contacts } from './contacts.svelte';

  // Before asking a stranger to save each other: what it means.
  let { onclose }: { onclose: () => void } = $props();

  function ask() {
    contacts.save();
    onclose();
  }
</script>

<PointsSheet
  id="offer-title"
  title={i18n.t('offerTitle')}
  points={[
    ['chat', i18n.t('offerWhy1')],
    ['check', i18n.t('offerWhy2')],
    ['server', i18n.t('offerWhy3')],
    ['phone', i18n.t('offerWhy4')],
  ]}
  main={i18n.t('offerAsk')}
  onmain={ask}
  cancel={i18n.t('cancel')}
  {onclose}
/>
