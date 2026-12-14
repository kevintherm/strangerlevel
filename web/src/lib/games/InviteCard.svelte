<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { rise } from '$lib/motion';
  import { games } from './games.svelte';
  import { gameAbout, gameIcons, gameNames, talkKinds } from './names';

  // In the chat: your ask waiting for them, their ask, or a game still going
  // after you went back to the chat.
  const v = $derived(games.view);
  const kind = $derived(v.kind ?? 'doodle');
  const name = $derived(gameNames[kind]);
  const state = $derived(v.phase === 'asked' ? (v.by === 'me' ? 'gameAsked' : 'gameAsking') : 'gameGoing');
</script>

<section class="card" class:mine={state === 'gameAsked'} in:rise|global>
  <div class="head">
    <span class="icon"><Icon name={gameIcons[kind]} /></span>
    <div>
      <h2>{i18n.t(`${state}Title`, { game: name })}</h2>
      <p>{state === 'gameAsking' && talkKinds.includes(kind) ? i18n.t(gameAbout[kind]) : i18n.t(`${state}Body`, { game: name })}</p>
    </div>
  </div>
  {#if state === 'gameAsking'}
    <div class="pair">
      <button class="fill" type="button" onclick={() => games.yes()}>{i18n.t('gamePlay')}</button>
      <button class="outline" type="button" onclick={() => games.no()}>{i18n.t('gameNotNow')}</button>
    </div>
  {:else if state === 'gameAsked'}
    <button class="outline" type="button" onclick={() => games.cancel()}>{i18n.t('gameCancelAsk')}</button>
  {:else}
    <div class="pair">
      <button class="fill" type="button" onclick={() => (games.shown = true)}>{i18n.t('gameBackToGame')}</button>
      <button class="outline" type="button" onclick={() => games.quit()}>{i18n.t('gameQuit')}</button>
    </div>
  {/if}
</section>

<style>
  .card {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    margin: var(--spacing-xs) 0;
    padding: var(--spacing-m);
    border-radius: var(--radius-l);
    background: var(--color-surface);
    border: 1px solid var(--color-accent-line);
  }

  .card.mine {
    border-color: var(--color-border);
  }

  .head {
    display: flex;
    align-items: center;
    gap: var(--spacing-m);
  }

  .icon {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-chip);
    height: var(--size-chip);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }

  h2 {
    font-size: var(--text-l);
    line-height: var(--leading-tight);
  }

  p {
    margin-top: var(--spacing-2xs);
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .pair {
    display: flex;
    gap: var(--spacing-xs);
  }

  .pair > * {
    flex: 1;
  }

  button {
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    font-weight: var(--weight-bold);
  }

  .fill {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .outline {
    border: 1.5px solid var(--color-border);
  }
</style>
