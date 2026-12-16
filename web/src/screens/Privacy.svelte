<script lang="ts">
  import AnalyticsSheet from '$lib/analytics/AnalyticsSheet.svelte';
  import { consent } from '$lib/analytics/consent.svelte';
  import Glass from '$lib/chat/Glass.svelte';
  import Icon, { type IconName } from '$lib/components/Icon.svelte';
  import Logo from '$lib/components/Logo.svelte';
  import { nav } from '$lib/contacts/nav.svelte';
  import { i18n, type Key } from '$lib/i18n/i18n.svelte';
  import { dim } from '$lib/motion';

  let top = $state(0);

  const summary: readonly [IconName, Key, Key][] = [
    ['lock', 'privacySum1', 'privacySum1Body'],
    ['server', 'privacySum2', 'privacySum2Body'],
    ['shield', 'privacySum3', 'privacySum3Body'],
  ];

  const sections: readonly { title: Key; paragraphs: readonly Key[] }[] = [
    { title: 'privacyS1Title', paragraphs: ['privacyS1P1', 'privacyS1P2'] },
    { title: 'privacyS2Title', paragraphs: ['privacyS2P1', 'privacyS2P2', 'privacyS2P3'] },
    { title: 'privacyS3Title', paragraphs: ['privacyS3P1', 'privacyS3P2'] },
    { title: 'privacyS4Title', paragraphs: ['privacyS4P1', 'privacyS4P2'] },
  ];
</script>

<svelte:head><title>{i18n.t('privacyPolicy')} — strangerlevel</title></svelte:head>

<div class="frame" style:--list-top="{top}px" in:dim>
  <div class="glow" aria-hidden="true"></div>
  <div class="scroll">
    <div class="intro">
      <h1>{i18n.t('privacyHeading')}</h1>
      <p>{i18n.t('privacyIntro')}</p>
      <span class="date">{i18n.t('privacyDate')}</span>
    </div>

    <section class="card" aria-labelledby="privacy-summary">
      <h2 id="privacy-summary" class="accent">{i18n.t('privacySummary')}</h2>
      {#each summary as [icon, title, body] (title)}
        <div class="row">
          <span class="badge"><Icon name={icon} /></span>
          <div class="copy">
            <strong>{i18n.t(title)}</strong>
            <span>{i18n.t(body)}</span>
          </div>
        </div>
      {/each}
    </section>

    {#each sections as sec, idx (sec.title)}
      <section class="card">
        <h2>{i18n.t(sec.title)}</h2>
        {#each sec.paragraphs as p (p)}
          <p>{i18n.t(p)}</p>
        {/each}
        {#if idx === sections.length - 1 && consent.id}
          <button class="cta" type="button" onclick={() => (consent.sheet = true)}>{i18n.t('privacyManageGa')}</button>
        {/if}
      </section>
    {/each}
  </div>

  <div class="fade" aria-hidden="true"></div>
  <Glass class="privacy-bar" bind:height={top} enter="down">
    <button class="round" type="button" onclick={() => nav.back()} aria-label={i18n.t('backHome')}>
      <Icon name="back" />
    </button>
    <Logo size={28} />
    <span class="bar-title">{i18n.t('privacy')}</span>
    <button class="lang" type="button" onclick={i18n.toggle} aria-label={i18n.t('switchLang')}>
      {i18n.lang.toUpperCase()}
    </button>
  </Glass>

  {#if consent.sheet}
    <AnalyticsSheet onclose={() => (consent.sheet = false)} />
  {/if}
</div>

<style>
  .frame {
    position: fixed;
    inset: 0;
    max-width: var(--layout-max-width);
    margin: 0 auto;
    overflow: hidden;
    --list-top: 0px;
  }

  .glow {
    position: absolute;
    top: calc(var(--size-glow) / -3);
    left: calc(var(--size-glow) / -3);
    width: var(--size-glow);
    height: var(--size-glow);
    border-radius: var(--radius-pill);
    background: var(--color-glow);
    filter: blur(var(--glass-glow));
    pointer-events: none;
  }

  .scroll {
    position: absolute;
    inset: 0;
    overflow-y: auto;
    scrollbar-width: none;
    display: flex;
    flex-direction: column;
    gap: var(--spacing-m);
    padding: calc(var(--list-top) + var(--spacing-l)) var(--layout-gutter) var(--spacing-2xl);
  }

  .scroll > :global(*) { flex-shrink: 0; }

  .fade {
    position: absolute;
    inset: 0 0 auto;
    height: calc(var(--list-top) + var(--spacing-l));
    background: linear-gradient(to bottom, var(--color-fade) 65%, var(--color-fade-clear));
    pointer-events: none;
    z-index: var(--layer-raised);
  }

  .frame :global(.privacy-bar) {
    top: var(--spacing-s);
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
  }

  .round,
  .lang {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    min-width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
  }

  .lang {
    padding: 0 var(--spacing-s);
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-display);
  }

  .bar-title {
    flex: 1;
    font: var(--weight-bold) var(--text-xl) / var(--leading-none) var(--font-display);
  }

  .intro { display: flex; flex-direction: column; gap: var(--spacing-xs); }
  h1 { font: var(--weight-bold) var(--text-2xl) / var(--leading-tight) var(--font-display); }
  .intro p, .card p { color: var(--color-muted); font-size: var(--text-s); line-height: var(--leading-normal); }
  .date { color: var(--color-muted); font-size: var(--text-xs); }

  .card {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    padding: var(--spacing-m);
    border-radius: var(--radius-l);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
  }

  h2 { font: var(--weight-bold) var(--text-l) / var(--leading-tight) var(--font-display); }
  .accent { color: var(--color-accent-text); font-size: var(--text-m); }

  .row { display: flex; align-items: flex-start; gap: var(--spacing-s); }
  .badge {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-avatar);
    height: var(--size-avatar);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }

  .copy { display: flex; flex-direction: column; gap: var(--spacing-2xs); }
  .copy strong { font-size: var(--text-s); font-weight: var(--weight-bold); }
  .copy span { color: var(--color-muted); font-size: var(--text-xs); line-height: var(--leading-normal); }

  .cta {
    height: var(--size-button-m);
    margin-top: var(--spacing-2xs);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-m) / var(--leading-none) var(--font-display);
  }
</style>
