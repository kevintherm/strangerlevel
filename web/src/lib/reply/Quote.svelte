<script lang="ts">
  import { talking } from '$lib/chat/talk.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import QuoteText from './QuoteText.svelte';
  import { quoted, reply } from './reply.svelte';

  // The message a reply quotes, on top of the reply. Tapping it shows the original.
  // alone: above a voice note, which has no room inside its pill.
  let { re, mine = false, alone = false }: { re: number; mine?: boolean; alone?: boolean } = $props();
  const q = $derived(quoted(talking.now.items, re));
  const who = $derived(
    !q ? ''
    : q.kind === 'answer' ? (q.from === 'me' ? 'replyYourAnswer' : 'replyAnswer')
    : q.from === 'me' ? 'replyYou' : 'replyThem',
  );
</script>

<button class="quote" class:mine class:alone type="button" onclick={() => reply.show(re)}>
  {#if who}<span class="who">{i18n.t(who)}</span>{/if}
  <span class="text"><QuoteText {q} /></span>
</button>

<style>
  /* Inset spacing.xs from the bubble's edges, so radius = bubble - xs. */
  .quote {
    display: block;
    margin: 0 calc(var(--spacing-xs) - var(--spacing-m)) var(--spacing-2xs);
    padding: var(--spacing-2xs) var(--spacing-s);
    border-radius: var(--radius-quote);
    background: var(--color-fill);
    text-align: start;
    white-space: normal;
  }

  .mine {
    background: var(--color-on-accent-soft);
  }

  .alone {
    margin: 0;
    padding: var(--spacing-xs) var(--spacing-m);
    border-radius: var(--radius-bubble);
    background: var(--color-surface2);
  }

  .who {
    display: block;
    font: var(--weight-bold) var(--text-xs) / var(--leading-normal) var(--font-body);
    color: var(--color-accent-text);
  }

  .mine:not(.alone) .who {
    color: var(--color-on-accent);
  }

  .text {
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    font-size: var(--text-s);
    color: var(--color-muted);
  }

  .mine:not(.alone) .text {
    color: var(--color-on-accent);
  }
</style>
