<script lang="ts">
  import Sheet from '$lib/chat/Sheet.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  let { onclose }: { onclose: () => void } = $props();
</script>

<Sheet id="mic-title" title={i18n.t('micTitle')} {onclose}>
  {#snippet text()}<p>{i18n.t('micBody')}</p>{/snippet}
  <button class="primary" type="button" onclick={onclose}>{i18n.t('ok')}</button>
</Sheet>
