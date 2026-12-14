<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim, pop } from '$lib/motion';
  import { emojis, type Emoji } from '$lib/reactions/reactions.svelte';
  import { games } from './games.svelte';

  // Word Chain's board: the last words, newest at the bottom with its last
  // letter underlined, and the letter the next word starts with. Tap their
  // word for the six quick reactions; no replies while the clock runs.
  const v = $derived(games.view);
  const all = $derived(v.words ?? []);
  const start = $derived(Math.max(0, all.length - 5));
  const recent = $derived(all.slice(start));
  const letter = $derived((v.letter ?? '').toUpperCase());
  const playing = $derived(v.phase === 'play');

  let openIdx = $state(-1);

  const emojiOf = (reacts: { from: 'me' | 'them'; cipher?: string }[] | undefined, from: 'me' | 'them'): Emoji | undefined => {
    const r = reacts?.find((x) => x.from === from);
    return r?.cipher ? games.wordEmoji[r.cipher] : undefined;
  };

  function pick(idx: number, mine: Emoji | undefined, emoji: Emoji) {
    openIdx = -1;
    void games.reactWord(idx, mine === emoji ? undefined : emoji);
  }
</script>

<svelte:window onkeydown={(e) => openIdx !== -1 && e.key === 'Escape' && (openIdx = -1)} />

{#if openIdx !== -1}
  <button class="away" type="button" tabindex="-1" aria-label={i18n.t('reactClose')} onclick={() => (openIdx = -1)} transition:dim></button>
{/if}

<div class="chain">
  <ol class="words" aria-label={i18n.t('gameChainWords')}>
    {#each recent as w, i (start + i)}
      {@const idx = start + i}
      {@const mine = emojiOf(w.reacts, 'me')}
      {@const theirs = emojiOf(w.reacts, 'them')}
      {@const badge = mine || theirs}
      {@const open = playing && !w.me && openIdx === idx}
      <li class:me={w.me} class:open class:reacted={!!badge} style:opacity={open ? 1 : 0.45 + (i + 5 - recent.length) * 0.14}>
        {#if !w.me && playing}
          <button class="word" type="button" aria-expanded={open} onclick={() => (openIdx = open ? -1 : idx)}>
            {w.w.slice(0, -1).toUpperCase()}<u>{w.w.slice(-1).toUpperCase()}</u>
          </button>
        {:else}
          <span class="word">{w.w.slice(0, -1).toUpperCase()}<u>{w.w.slice(-1).toUpperCase()}</u></span>
        {/if}
        {#if badge}
          <span class="badge" role="img" aria-label={i18n.t(mine ? 'reactMe' : 'reactThem', { emoji: badge })} in:pop|global>{badge}</span>
        {/if}
        {#if games.burst?.idx === idx}
          {#key games.burst.n}<span class="burst" aria-hidden="true">{games.burst.emoji}</span>{/key}
        {/if}
        {#if open}
          <div class="bar" role="toolbar" aria-label={i18n.t('reactWord')} transition:pop={'left bottom'}>
            {#each emojis as [emoji, label] (emoji)}
              <button type="button" class:on={mine === emoji} aria-label={i18n.t(label)} aria-pressed={mine === emoji} onclick={() => pick(idx, mine, emoji)}>
                {emoji}
              </button>
            {/each}
          </div>
        {/if}
      </li>
    {/each}
  </ol>
  <div class="next" role="status">
    {#key letter}<span class="tile">{letter}</span>{/key}
    <b>{i18n.t('gameFromLetter', { letter })}</b>
    <span class="rule">{games.refused ? i18n.t(`gameRefused_${games.refused}`) : i18n.t('gameNoRepeats')}</span>
  </div>
</div>

<style>
  .away {
    position: fixed;
    inset: 0;
    z-index: var(--layer-overlay);
    background: var(--color-scrim);
  }

  .chain { display: flex; flex-direction: column; gap: var(--spacing-xl); }

  .words {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    min-height: calc(5 * var(--size-touch));
    justify-content: flex-end;
    list-style: none;
    padding: 0;
  }

  li { position: relative; align-self: flex-start; }
  li.me { align-self: flex-end; }
  li.open { z-index: var(--layer-overlay); }
  li.reacted { margin-bottom: var(--spacing-s); }

  .word {
    display: block;
    padding: var(--spacing-xs) var(--spacing-m);
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-bubble) var(--radius-xs);
    background: var(--color-surface2);
    font: var(--weight-bold) var(--text-l) / var(--leading-tight) var(--font-display);
    letter-spacing: var(--tracking-caps);
    outline: 2px solid transparent;
    outline-offset: 2px;
  }

  li.me .word {
    border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-xs) var(--radius-bubble);
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  li.open .word { outline-color: var(--color-accent-text); }

  u { text-decoration-thickness: var(--size-underline); text-underline-offset: var(--spacing-2xs); }

  .badge {
    position: absolute;
    bottom: calc(var(--spacing-xs) - var(--size-react));
    right: var(--spacing-xs);
    height: var(--size-react);
    padding: 0 var(--spacing-xs);
    display: flex;
    align-items: center;
    border-radius: var(--radius-pill);
    background: var(--color-surface2);
    border: 2px solid var(--color-bg);
    font-size: var(--text-s);
  }

  li.me .badge { right: auto; left: var(--spacing-xs); }

  .burst {
    position: absolute;
    left: calc(-1 * var(--spacing-l));
    top: calc(-1 * var(--spacing-xs));
    font-size: var(--text-xl);
    pointer-events: none;
    animation: rise var(--duration-gain) var(--easing-standard) forwards;
  }

  .bar {
    position: absolute;
    bottom: calc(100% + var(--spacing-xs));
    left: 0;
    z-index: var(--layer-overlay);
    padding: var(--spacing-2xs);
    display: flex;
    gap: var(--spacing-2xs);
    border-radius: var(--radius-pill);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge), var(--glass-shadow);
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
  }

  .bar button { width: var(--size-touch); height: var(--size-touch); border-radius: var(--radius-pill); font-size: var(--text-xl); line-height: var(--leading-none); }
  .bar button.on { background: var(--color-accent-soft); }

  .next { display: flex; flex-direction: column; align-items: center; gap: var(--spacing-xs); text-align: center; }

  .tile {
    display: grid;
    place-items: center;
    width: var(--size-letter);
    height: var(--size-letter);
    border-radius: var(--radius-l);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-3xl) / var(--leading-none) var(--font-display);
    animation: beat var(--duration-slow) var(--easing-spring);
  }

  b { font: var(--weight-bold) var(--text-l) / var(--leading-tight) var(--font-display); }
  .rule { color: var(--color-muted); font-size: var(--text-s); }

  @keyframes beat { from { transform: scale(0.6); } }
  @keyframes rise {
    0% { transform: translateY(var(--spacing-xs)) scale(0.7); opacity: 0; }
    20% { opacity: 1; }
    100% { transform: translateY(calc(-1 * var(--spacing-3xl))) scale(1.2); opacity: 0; }
  }
  @media (prefers-reduced-motion: reduce) { .tile, .burst { animation: none; } }
</style>
