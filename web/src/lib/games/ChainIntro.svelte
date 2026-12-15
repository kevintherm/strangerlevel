<script lang="ts">
  import Icon, { type IconName } from '$lib/components/Icon.svelte';
  import Sheet from '$lib/chat/Sheet.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  // One-time intro sheet for Word Chain, also reopened from GameBar's "?" button.
  let { onclose }: { onclose: () => void } = $props();

  const rules = [
    ['chain', 'chainIntroRule1', 'chainIntroRule1Body'],
    ['book', 'chainIntroRule2', 'chainIntroRule2Body'],
    ['timer', 'chainIntroRule3', 'chainIntroRule3Body'],
  ] as const satisfies readonly [IconName, Parameters<typeof i18n.t>[0], Parameters<typeof i18n.t>[0]][];
</script>

<Sheet id="chain-intro" title={i18n.t('chainIntroTitle')} {onclose}>
  {#snippet text()}
    <p>{i18n.t('chainIntroSub')}</p>
    <div class="demo" aria-hidden="true">
      {#if i18n.lang === 'en'}
        <span class="me">appl<u>e</u></span>
        <span class="sep">→</span>
        <span class="them"><em>e</em>art<u>h</u></span>
        <span class="sep">→</span>
        <span class="me"><u>h</u>ouse</span>
      {:else}
        <span class="me">maka<u>n</u></span>
        <span class="sep">→</span>
        <span class="them"><em>n</em>as<u>i</u></span>
        <span class="sep">→</span>
        <span class="me"><u>i</u>kan</span>
      {/if}
    </div>
    <ul>
      {#each rules as [icon, title, body] (title)}
        <li>
          <span class="ic"><Icon name={icon} /></span>
          <span class="copy">
            <b>{i18n.t(title)}</b>
            <span>{i18n.t(body)}</span>
          </span>
        </li>
      {/each}
    </ul>
  {/snippet}
  <button class="primary" type="button" onclick={onclose}>{i18n.t('chainIntroGo')}</button>
</Sheet>

<style>
  .demo {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--spacing-xs);
    margin: var(--spacing-m) 0;
    padding: var(--spacing-s);
    border-radius: var(--radius-l);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }

  .me,
  .them {
    padding: var(--spacing-xs) var(--spacing-s);
    border-radius: var(--radius-quote);
  }

  .me {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .them {
    background: var(--color-surface2);
  }

  .them em,
  .them u {
    color: var(--color-accent-text);
    font-style: normal;
  }

  u {
    text-decoration-thickness: var(--size-underline);
    text-underline-offset: var(--spacing-2xs);
  }

  .sep {
    color: var(--color-muted);
  }

  ul {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    margin: 0 0 var(--spacing-xs);
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    align-items: flex-start;
    gap: var(--spacing-s);
  }

  .ic {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-avatar-m);
    height: var(--size-avatar-m);
    border-radius: var(--radius-quote);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }

  .copy {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xs);
  }

  .copy b {
    font-size: var(--text-m);
    font-weight: var(--weight-bold);
  }

  .copy span {
    color: var(--color-muted);
    font-size: var(--text-s);
  }
</style>
