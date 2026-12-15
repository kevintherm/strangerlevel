<script lang="ts">
  import Sheet from '$lib/chat/Sheet.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { consent } from './consent.svelte';

  // Changing the analytics answer later, from Privasi on home. Only Google
  // Analytics has a switch: Cloudflare and the server's own counts set no
  // cookie and know nobody, so they always run.
  let { onclose }: { onclose: () => void } = $props();

  const on = $derived(consent.answer === 'yes');
</script>

<Sheet id="analytics-title" title={i18n.t('analyticsTitle')} {onclose}>
  <div class="row">
    <span class="what" id="ga-label">
      <strong>{i18n.t('analyticsGa')}</strong>
      <span>{i18n.t('analyticsGaSub')}</span>
    </span>
    <button
      class="switch"
      class:on
      type="button"
      role="switch"
      aria-checked={on}
      aria-labelledby="ga-label"
      onclick={() => consent.choose(!on)}><span aria-hidden="true"></span></button
    >
  </div>
  <div class="row">
    <span class="what">
      <strong>{i18n.t('analyticsOwn')}</strong>
      <span>{i18n.t('analyticsOwnSub')}</span>
      <span>{i18n.t('analyticsOwnSub2')}</span>
    </span>
  </div>
  <p class="never">{i18n.t('analyticsNever')}</p>
  <button class="primary" type="button" onclick={onclose}>{i18n.t('analyticsDone')}</button>
</Sheet>

<style>
  .row {
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
    padding: var(--spacing-m);
    border-radius: var(--radius-in-sheet);
    background: var(--color-fill);
  }

  .what {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xs);
  }

  .what span {
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .switch {
    flex-shrink: 0;
    width: var(--size-switch-w);
    height: var(--size-switch-h);
    padding: calc((var(--size-switch-h) - var(--size-knob)) / 2);
    border-radius: var(--radius-pill);
    background: var(--color-border);
    display: flex;
    justify-content: flex-start;
    transition: background var(--duration-fast) var(--easing-standard);
  }

  .switch span {
    width: var(--size-knob);
    height: var(--size-knob);
    border-radius: var(--radius-pill);
    background: var(--color-text);
  }

  .switch.on {
    background: var(--color-accent);
    justify-content: flex-end;
  }

  .switch.on span {
    background: var(--color-on-accent);
  }

  .never {
    padding: var(--spacing-xs) var(--spacing-s);
    color: var(--color-muted);
    font-size: var(--text-s);
    line-height: var(--leading-normal);
  }
</style>
