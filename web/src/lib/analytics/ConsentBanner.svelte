<script lang="ts">
  import Glass from '$lib/chat/Glass.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { consent } from './consent.svelte';

  // Asks once whether Google Analytics may run (AGENTS.md §2, "Analytics").
  // It doesn't block home: Mulai ngobrol still works under it. No and yes
  // are the same size, so saying no is as easy as yes.
  let { height = $bindable(0) }: { height?: number } = $props();
</script>

<Glass edge="sheet" enter="up" exit bind:height>
  <section aria-labelledby="consent-title">
    <div class="text">
      <h2 id="consent-title">{i18n.t('consentTitle')}</h2>
      <p>{i18n.t('consentBody')}</p>
      <p>{i18n.t('consentSafe')}</p>
    </div>
    <div class="row">
      <button class="quiet" type="button" onclick={() => consent.choose(false)}>{i18n.t('consentNo')}</button>
      <button class="primary" type="button" onclick={() => consent.choose(true)}>{i18n.t('consentYes')}</button>
    </div>
  </section>
</Glass>

<style>
  section {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .text {
    padding: var(--spacing-m) var(--spacing-s) var(--spacing-s);
  }

  h2 {
    font-size: var(--text-xl);
    line-height: var(--leading-tight);
  }

  p {
    margin-top: var(--spacing-xs);
    color: var(--color-muted);
    line-height: var(--leading-normal);
  }

  .row {
    display: flex;
    gap: var(--spacing-xs);
  }

  /* Pills concentric with the sheet, like the sheet's own buttons. */
  button {
    flex: 1;
    height: var(--size-button-m);
    border-radius: var(--radius-pill);
    font-weight: var(--weight-bold);
  }

  .quiet {
    background: var(--color-fill);
  }

  .primary {
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }
</style>
