<script lang="ts">
  import PointsSheet from '$lib/chat/PointsSheet.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  // Signing in is optional: it only brings contacts to other phones.
  let { onclose }: { onclose: () => void } = $props();
</script>

<PointsSheet
  id="signin-title"
  title={i18n.t('signInGoogle')}
  points={[
    ['phone', i18n.t('signInWhy1')],
    ['mask', i18n.t('signInWhy2')],
    ['server', i18n.t('signInWhy3')],
    ['check', i18n.t('signInWhy4')],
  ]}
  main={i18n.t('signInGo')}
  href="/auth/google/redirect"
  cancel={i18n.t('later')}
  {onclose}
/>
