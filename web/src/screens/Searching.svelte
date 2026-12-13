<script lang="ts">
  import { dim } from '$lib/motion';
  import { tokens } from '$design';
  import Avatar from '$lib/components/Avatar.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { chat } from '$lib/chat/chat.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import WideCard from '$lib/mood/WideCard.svelte';
</script>

{#if chat.wide}
  <WideCard />
{/if}

<main in:dim>
  <div class="pair" role="img" aria-label={i18n.t('searchArt')}>
    <span class="ring" aria-hidden="true"></span>
    <span class="ring late" aria-hidden="true"></span>
    <span class="you" aria-hidden="true"><Icon name="person" size={tokens.size.iconL} /></span>
    <Avatar />
  </div>

  <div class="copy" role="status">
    <h1>{i18n.t('searchTitle')}</h1>
    <p>{i18n.t('searchHint')}</p>
    <p>{i18n.t('searchStay')}</p>
  </div>

  <button class="cancel" type="button" onclick={() => chat.cancel()}>{i18n.t('cancel')}</button>

  <section>
    <h2>{i18n.t('whileWaiting')}</h2>
    <ul>
      <li><Icon name="heart" />{i18n.t('tipXp')}</li>
      <li><Icon name="retry" />{i18n.t('tipRejoin')}</li>
    </ul>
  </section>
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--layout-section);
    min-height: 100dvh;
    max-width: var(--layout-max-width);
    margin: 0 auto;
    padding: var(--spacing-3xl) var(--layout-gutter) var(--spacing-xl);
    text-align: center;
  }

  main > * {
    flex-shrink: 0;
  }

  .pair {
    position: relative;
    display: flex;
    align-items: center;
    gap: var(--spacing-xl);
    margin-top: var(--spacing-xl);
    padding: var(--spacing-2xl);
  }

  .ring {
    position: absolute;
    top: 50%;
    left: 50%;
    width: 100%;
    aspect-ratio: 1;
    translate: -50% -50%;
    border-radius: var(--radius-pill);
    border: 1.5px solid var(--color-accent-text);
    animation: pulse var(--duration-ring) var(--easing-standard) infinite;
    opacity: 0;
  }

  .late {
    animation-delay: calc(var(--duration-ring) / 2);
  }

  @keyframes pulse {
    from {
      transform: scale(0.6);
      opacity: 0.6;
    }
    to {
      transform: scale(1.1);
      opacity: 0;
    }
  }

  .you {
    display: grid;
    place-items: center;
    width: var(--size-avatar-m);
    height: var(--size-avatar-m);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .copy {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  h1 {
    font-size: var(--text-xl);
    line-height: var(--leading-tight);
  }

  .copy p {
    color: var(--color-muted);
  }

  .cancel {
    height: var(--size-button-m);
    padding: 0 var(--spacing-xl);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }

  section {
    align-self: stretch;
    margin-top: auto;
    padding: var(--spacing-m);
    border-radius: var(--radius-l);
    background: var(--color-surface);
    text-align: start;
  }

  h2 {
    color: var(--color-muted);
    font: var(--weight-bold) var(--text-xs) / var(--leading-none) var(--font-body);
    text-transform: uppercase;
    letter-spacing: var(--tracking-caps);
  }

  ul {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    margin-top: var(--spacing-s);
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    gap: var(--spacing-s);
    font-size: var(--text-s);
  }

  li :global(svg) {
    color: var(--color-accent-text);
  }
</style>
