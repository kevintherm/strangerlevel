<script lang="ts">
  import { tokens } from '$design';
  import Icon from '$lib/components/Icon.svelte';
  import type { Item } from '$lib/chat/items';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { clock } from '$lib/voice/player.svelte';

  // What a quoted message said, from this phone's copy; undefined once it's gone.
  let { q }: { q: Extract<Item, { kind: 'msg' | 'voice' }> | undefined } = $props();
</script>

{#if !q}
  {i18n.t('replyGone')}
{:else if q.kind === 'voice'}
  <span class="voice"><Icon name="mic" size={tokens.size.iconS} />{i18n.t('replyVoice', { time: clock(q.ms) })}</span>
{:else}
  {q.text}
{/if}

<style>
  .voice {
    display: inline-flex;
    align-items: center;
    gap: var(--spacing-2xs);
    vertical-align: bottom;
  }
</style>
