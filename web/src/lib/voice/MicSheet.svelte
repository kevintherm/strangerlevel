<script lang="ts">
  import Sheet from '$lib/chat/Sheet.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  // Refused by the browser, or busy (another app has it) or missing.
  let { busy = false, onclose }: { busy?: boolean; onclose: () => void } = $props();
</script>

<Sheet id="mic-title" title={i18n.t(busy ? 'micBusyTitle' : 'micTitle')} {onclose}>
  {#snippet text()}<p>{i18n.t(busy ? 'micBusyBody' : 'micBody')}</p>{/snippet}
  <button class="primary" type="button" onclick={onclose}>{i18n.t('ok')}</button>
</Sheet>
