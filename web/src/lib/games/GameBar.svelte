<script lang="ts">
  import { tokens } from '$design';
  import Glass from '$lib/chat/Glass.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { clock, secondsLeft } from './clock.svelte';
  import { games } from './games.svelte';
  import GameVoice from './GameVoice.svelte';
  import { gameNames } from './names';

  // The game's floating top bar: back to the chat, the game, the round or
  // whose turn, and the time left (a pill for Doodle Duel, a ring for Word Chain).
  let {
    onhelp,
    onchat,
    chatOpen = false,
    unread = 0,
  }: { onhelp?: () => void; onchat?: () => void; chatOpen?: boolean; unread?: number } = $props();

  const time = secondsLeft();
  const v = $derived(games.view);
  const ring = $derived(v.kind === 'chain' || v.kind === 'quiz' || v.kind === 'four' || v.kind === 'wordle');
  const sub = $derived(
    v.kind === 'chain'
      ? i18n.t(v.turn ? 'gameYourTurn' : 'gameTheirTurn')
      : v.kind === 'quiz'
        ? i18n.t('gameQuizRound', { n: v.round ?? 1, of: v.rounds ?? 7 })
        : v.kind === 'four'
          ? v.four?.moves
            ? i18n.t('gameFourMove', { n: v.four.moves })
            : i18n.t(v.turn ? 'gameYourTurn' : 'gameTheirTurn')
          : v.kind === 'wordle'
            ? i18n.t('gameWordleSub')
            : i18n.t('gameRound', { n: v.round ?? 1, of: v.rounds ?? 4 }),
  );
  // The ring empties over the turn: Word Chain turns last 5 to 10 seconds.
  let full = $state(1);
  $effect(() => {
    void games.until;
    full = Math.max(1, games.view.left ?? 1);
  });
  const r = (tokens.size.touch - tokens.size.ring) / 2;
  const around = 2 * Math.PI * r;
</script>

<Glass class="game-bar" enter="down">
  <div class="row">
    <button class="round" type="button" onclick={() => games.close()} aria-label={i18n.t('gameBack')}><Icon name="down" /></button>
    <div class="title">
      <h1>{gameNames[v.kind ?? 'doodle']}</h1>
      <p>{sub}</p>
    </div>
    {#if v.kind === 'chain' && onhelp}
      <button class="round" type="button" onclick={onhelp} aria-label={i18n.t('gameHelp')}><Icon name="quiz" /></button>
    {/if}
    {#if v.kind === 'wordle' && onchat}
      <button class="round chatbtn" class:on={chatOpen} type="button" onclick={onchat} aria-label={i18n.t('gameChatOpen')}>
        <Icon name="chat" />
        {#if unread > 0 && !chatOpen}<span class="dot">{unread}</span>{/if}
      </button>
    {/if}
    <GameVoice />
    {#if v.phase === 'play' && ring}
      <div class="ring" role="timer" aria-label={i18n.t('gameSecondsLeft', { n: time.left })}>
        <svg width={tokens.size.touch} height={tokens.size.touch} aria-hidden="true">
          <circle class="track" cx="50%" cy="50%" {r} />
          <circle class="left" cx="50%" cy="50%" {r} stroke-dasharray={around} stroke-dashoffset={around * (1 - time.ms / full)} />
        </svg>
        <span>{time.left}</span>
      </div>
    {:else if v.phase === 'play'}
      <div class="pill" role="timer" aria-label={i18n.t('gameSecondsLeft', { n: time.left })}>
        <span class="icon"><Icon name="timer" size={tokens.size.iconS} /></span>{clock(time.left)}
      </div>
    {/if}
  </div>
</Glass>

<style>
  :global(.game-bar) {
    top: var(--spacing-s);
  }

  .row {
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
  }

  .round {
    position: relative;
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
  }

  .chatbtn.on { background: var(--color-accent); color: var(--color-on-accent); }
  .dot {
    position: absolute;
    top: 0;
    right: 0;
    min-width: var(--spacing-m);
    height: var(--spacing-m);
    padding: 0 var(--spacing-2xs);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-xs) / var(--leading-none) var(--font-display);
    display: grid;
    place-items: center;
  }

  .title {
    flex: 1;
    min-width: 0;
  }

  h1 {
    font: var(--weight-bold) var(--text-l) / var(--leading-tight) var(--font-display);
  }

  p {
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .pill {
    display: flex;
    align-items: center;
    gap: var(--spacing-2xs);
    flex-shrink: 0;
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  .icon {
    display: flex;
    color: var(--color-accent-text);
  }

  .ring {
    position: relative;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
  }

  .ring svg {
    transform: rotate(-90deg);
  }

  circle {
    fill: none;
    stroke-width: var(--size-ring);
  }

  .track {
    stroke: var(--color-border);
  }

  .left {
    stroke: var(--color-accent);
    stroke-linecap: round;
    transition: stroke-dashoffset var(--duration-base) linear;
  }

  .ring span {
    position: absolute;
    inset: 0;
    display: grid;
    place-items: center;
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
  }
</style>
