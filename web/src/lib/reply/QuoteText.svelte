<script lang="ts">
  import { tokens } from '$design';
  import Icon from '$lib/components/Icon.svelte';
  import type { Quotable } from './reply.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { clock } from '$lib/voice/player.svelte';

  // What a quoted message or Ngobrol answer said, from this phone's own copy.
  let { q }: { q: Quotable | undefined } = $props();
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
