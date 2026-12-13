<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import Sheet from './Sheet.svelte';

  let { onstay, onleave }: { onstay: () => void; onleave: () => void } = $props();
</script>

<Sheet id="leave-title" title={i18n.t('leaveTitle')} onclose={onstay}>
  {#snippet text()}<p>{i18n.t('leaveBody')}</p>{/snippet}
  <button class="primary" type="button" onclick={onstay}>{i18n.t('stay')}</button>
  <button class="quiet leave" type="button" onclick={onleave}>{i18n.t('leaveConfirm')}</button>
</Sheet>

<style>
  .leave {
    color: var(--color-danger);
  }
</style>
