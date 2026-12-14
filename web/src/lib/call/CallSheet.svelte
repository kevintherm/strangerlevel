<script lang="ts">
  import PointsSheet from '$lib/chat/PointsSheet.svelte';
  import { allowSteps } from '$lib/components/allow';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { call } from './call.svelte';
  import { media } from './media.svelte';

  // Before asking for a call, and when the camera wouldn't open.
  let { camera = false }: { camera?: boolean } = $props();

  const close = () => (call.sheet = '');
  const blocked = $derived(media.problem !== 'missing');
</script>

{#if !camera}
  <PointsSheet
    id="call-title"
    title={i18n.t('callLabel')}
    body={i18n.t('callSheetBody')}
    points={[
      ['camera', i18n.t('callWhy1'), i18n.t('callWhy1Body')],
      ['eyeOff', i18n.t('callWhy2'), i18n.t('callWhy2Body')],
      ['shield', i18n.t('callWhy3'), i18n.t('callWhy3Body')],
    ]}
    main={i18n.t('callAsk')}
    onmain={() => void call.ask()}
    onclose={close}
  />
{:else}
  <PointsSheet
    id="cam-title"
    title={i18n.t(blocked ? 'camTitle' : 'camMissingTitle')}
    body={blocked ? i18n.t(media.blocked === 'phone' ? 'camPhoneBody' : 'camBody') : undefined}
    points={blocked ? allowSteps(media.blocked, true) : [['camera', i18n.t('camMissingBody')]]}
    main={i18n.t('camOk')}
    cancel={i18n.t('camWithout')}
    oncancel={() => void call.withoutCamera()}
    onclose={close}
  />
{/if}
