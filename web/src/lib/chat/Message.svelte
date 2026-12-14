<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';
  import Reactable from '$lib/reactions/Reactable.svelte';
  import Quote from '$lib/reply/Quote.svelte';
  import VoiceBubble from '$lib/voice/VoiceBubble.svelte';
  import { talking } from './talk.svelte';
  import type { Item } from './items';

  // One message or voice note in the chat, with its quote when it's a reply.
  let { item }: { item: Extract<Item, { kind: 'msg' | 'voice' }> } = $props();
  // Bubbles grow out of their tail corner.
  const tail = { me: 'right bottom', them: 'left bottom' };
</script>

{#if item.kind === 'msg'}
  {#if item.state === 'failed'}
    <button class="bubble me failed" type="button" onclick={() => talking.now.retry(item.key)} in:rise|global={tail.me}>
      {item.text}
      <span class="note">{i18n.t('failed')}</span>
    </button>
  {:else if item.state === 'blocked'}
    <p class="bubble me failed" in:rise|global={tail.me}>
      {item.text}
      <span class="note">{i18n.t('filtered')}</span>
    </p>
  {:else}
    <!-- The same element from sending to sent, so a message rises in once. -->
    <Reactable seq={item.seq} from={item.from}>
      <p class="bubble {item.from} full" class:sending={item.state === 'sending'}>{#if item.re}<Quote re={item.re} mine={item.from === 'me'} />{/if}{item.text}</p>
    </Reactable>
  {/if}
{:else if item.kind === 'voice'}
  <Reactable seq={item.seq} from={item.from}>
    {#if item.re}
      <!-- A voice note's pill has no room for a quote: it sits on top. -->
      <div class="quoted {item.from}">
        <Quote re={item.re} alone />
        <VoiceBubble {item} onretry={() => talking.now.retry(item.key)} />
      </div>
    {:else}
      <VoiceBubble {item} onretry={() => talking.now.retry(item.key)} />
    {/if}
  </Reactable>
{/if}

<style>
  .quoted {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--spacing-2xs);
  }

  .quoted.me {
    align-items: flex-end;
  }

  .bubble {
    max-width: 78%;
    padding: var(--spacing-xs) var(--spacing-m);
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-bubble) var(--radius-xs);
    background: var(--color-surface2);
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    text-align: start;
    transition: opacity var(--duration-base) var(--easing-standard);
  }

  .me {
    align-self: flex-end;
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-xs) var(--radius-bubble);
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .them {
    align-self: flex-start;
  }

  /* Inside a Reactable, which already holds it to 78%. */
  .full {
    max-width: 100%;
  }

  .sending {
    opacity: 0.6;
  }

  .failed {
    background: var(--color-surface2);
    color: var(--color-text);
    border: 1px solid var(--color-danger);
  }

  .note {
    display: block;
    margin-top: var(--spacing-2xs);
    color: var(--color-danger);
    font: var(--text-xs) / var(--leading-normal) var(--font-body);
  }
</style>
