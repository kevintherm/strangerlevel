<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { talking } from '$lib/chat/talk.svelte';
  import { savedName } from '$lib/contacts/partner.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim } from '$lib/motion';
  import QuoteText from './QuoteText.svelte';
  import { quoted, reply } from './reply.svelte';

  // Above the message field while replying: what's being replied to, and a way out.
  const q = $derived(quoted(talking.now.items, reply.to));
  const label = $derived(
    q?.kind === 'answer'
      ? i18n.t(q.from === 'me' ? 'replyToYourAnswer' : 'replyToAnswer')
      : q?.from === 'me'
        ? i18n.t('replyToYou')
        : savedName() ? i18n.t('replyToName', { name: savedName()! }) : i18n.t('replyToThem'),
  );
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && (reply.to = 0)} />

<div class="bar" role="status" in:dim>
  <Icon name="reply" />
  <div class="copy">
    <p class="who">{label}</p>
    <p class="text"><QuoteText {q} /></p>
  </div>
  <button type="button" aria-label={i18n.t('replyCancel')} onclick={() => (reply.to = 0)}>
    <Icon name="close" />
  </button>
</div>

<style>
  /* Concentric with the composer: its radius minus its padding. */
  .bar {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    margin-bottom: var(--spacing-xs);
    padding-left: var(--spacing-m);
    border-radius: calc(var(--radius-panel) - var(--layout-glass-pad));
    background: var(--color-fill);
    color: var(--color-accent-text);
  }

  .copy {
    flex: 1;
    min-width: 0;
    padding: var(--spacing-2xs) 0;
  }

  .who {
    font: var(--weight-bold) var(--text-xs) / var(--leading-normal) var(--font-body);
  }

  .text {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    font-size: var(--text-s);
    color: var(--color-muted);
  }

  button {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    color: var(--color-muted);
  }
</style>
