<script lang="ts">
  import Icon, { type IconName } from '$lib/components/Icon.svelte';
  import Logo from '$lib/components/Logo.svelte';
  import { i18n, type Key } from '$lib/i18n/i18n.svelte';
  import { admin } from './admin.svelte';

  // The dashboard's menu: a column on a computer, a row on top on a phone
  // (the parent's .narrow).
  let { page, pages }: { page: string; pages: { id: string; key: Key; icon: IconName }[] } = $props();
</script>

<nav aria-label={i18n.t('adminTitle')}>
  <div class="brand">
    <Logo size={32} />
    <div class="brand-text">
      <span class="word">strangerlevel</span>
      <span class="role">{i18n.t('adminTitle')}</span>
    </div>
  </div>
  <div class="links">
    {#each pages as p (p.id)}
      <a href="#{p.id}" aria-current={page === p.id ? 'page' : undefined}>
        <Icon name={p.icon} />
        <span class="label">{i18n.t(p.key)}</span>
        {#if p.id === 'report' && admin.open > 0}<span class="count">{admin.open}</span>{/if}
      </a>
    {/each}
  </div>
  <a class="out" href="/">{i18n.t('adminExit')}</a>
</nav>

<style>
  nav {
    position: sticky;
    top: 0;
    align-self: start;
    min-height: 100dvh;
    padding: var(--spacing-l) var(--spacing-m);
    background: var(--color-surface);
    border-right: 1px solid var(--color-border);
    display: flex;
    flex-direction: column;
    gap: var(--spacing-l);
  }

  .brand {
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
    padding: 0 var(--spacing-s);
  }

  .brand-text {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xs);
  }

  .word {
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }

  .role {
    font-size: var(--text-s);
    color: var(--color-muted);
  }

  .links {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xs);
  }

  .links a,
  .out {
    min-height: var(--size-touch);
    padding: 0 var(--spacing-s);
    border-radius: var(--radius-nav-item);
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
    color: var(--color-text);
    text-decoration: none;
    white-space: nowrap;
  }

  .links a:hover {
    background: var(--color-fill);
  }

  .links a[aria-current='page'] {
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
    font-weight: var(--weight-bold);
  }

  .label {
    flex: 1;
  }

  .count {
    min-width: var(--size-badge);
    height: var(--size-badge);
    padding: 0 var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-danger);
    color: var(--color-on-danger);
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
    display: grid;
    place-items: center;
  }

  .out {
    margin-top: auto;
    color: var(--color-muted);
  }

  /* A phone: a row on top that scrolls sideways. */
  :global(.narrow) nav {
    position: static;
    min-height: 0;
    min-width: 0;
    border-right: none;
    border-bottom: 1px solid var(--color-border);
  }

  :global(.narrow) .links {
    flex-direction: row;
    overflow-x: auto;
  }

  :global(.narrow) .out {
    display: none;
  }
</style>
