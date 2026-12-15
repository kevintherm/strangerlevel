<script lang="ts">
  import { call } from '$lib/call/call.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';
  import { recorder } from '$lib/voice/recorder.svelte';
  import { talking } from './talk.svelte';
  import { tip } from './tip.svelte';

  // The hint over the composer: what a locked choice needs, how to hold the
  // mic, or that the browser is waiting on its mic prompt.
  let { height }: { height: number } = $props();

  const level = $derived(talking.now.score.level);
  const tipKeys = $derived(
    recorder.waiting ? (['micAskTitle', 'micAskBody'] as const)
    : tip.now === 'mic' ? (['micLocked', 'micTipBody'] as const)
    : tip.now === 'game' ? (['gameLocked', 'gameLockedBody'] as const)
    : tip.now === 'save' ? (['saveLocked', 'saveLockedBody'] as const)
    : tip.now === 'hold' ? (['holdTitle', 'holdBody'] as const)
    : tip.now === 'offline' ? (['contactOfflineTitle', 'contactOfflineBody'] as const)
    : tip.now === 'photo' ? (['photoLocked', 'photoLockedBody'] as const)
    : call.lockTip ? (['callLocked', 'callLockedBody'] as const)
    : talking.now.score.solo ? (['soloTitle', 'soloBody'] as const)
    : null,
  );

  $effect(() => {
    if ((tip.now === 'mic' && level >= 2) || (tip.now === 'game' && level >= 3) || ((tip.now === 'save' || tip.now === 'photo') && level >= 2)) tip.clear();
  });
</script>

{#if tipKeys}
  {#key tipKeys[0]}
    <div class="tip" role="status" transition:rise style:bottom="calc({height}px + var(--spacing-s) + var(--spacing-xs))">
      <p class="tip-title">{i18n.t(tipKeys[0])}</p>
      <p>{i18n.t(tipKeys[1])}</p>
    </div>
  {/key}
{/if}

<style>
  .tip {
    position: absolute;
    left: var(--spacing-s);
    max-width: calc(100% - 2 * var(--spacing-s));
    padding: var(--spacing-s) var(--spacing-m);
    border-radius: var(--radius-bubble);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge);
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    z-index: var(--layer-sticky);
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .tip-title {
    color: var(--color-text);
    font-weight: var(--weight-bold);
  }

</style>
