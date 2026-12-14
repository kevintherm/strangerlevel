<script lang="ts">
  import PointsSheet from '$lib/chat/PointsSheet.svelte';
  import Sheet from '$lib/chat/Sheet.svelte';
  import { allowSteps } from '$lib/components/allow';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { recorder } from './recorder.svelte';

  // Refused (by the browser for this site, or by the phone for the whole
  // browser), or busy (another app has it) or missing.
  let { busy = false, onclose }: { busy?: boolean; onclose: () => void } = $props();
</script>

{#if busy}
  <Sheet id="mic-title" title={i18n.t('micBusyTitle')} {onclose}>
    {#snippet text()}<p>{i18n.t('micBusyBody')}</p>{/snippet}
    <button class="primary" type="button" onclick={onclose}>{i18n.t('ok')}</button>
  </Sheet>
{:else}
  <PointsSheet
    id="mic-title"
    title={i18n.t('micTitle')}
    body={i18n.t(recorder.blocked === 'phone' ? 'micPhoneBody' : 'micBody')}
    points={allowSteps(recorder.blocked, false)}
    main={i18n.t('ok')}
    {onclose}
  />
{/if}
