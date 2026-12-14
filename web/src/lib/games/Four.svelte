<script lang="ts">
  import { untrack } from 'svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { games } from './games.svelte';

  // Four in a Row: 7×6 board. Tap a column on your turn to drop a disc.
  const cols = [0, 1, 2, 3, 4, 5, 6];
  const rows = [0, 1, 2, 3, 4, 5];

  const v = $derived(games.view);
  const f = $derived(v.four);
  const board = $derived(f?.board ?? '');
  const turn = $derived(!!v.turn);
  const winSet = $derived(new Set(f?.win ?? []));
  const ended = $derived(v.phase === 'pause');

  let hover = $state<number | null>(null);
  let lastMoves = untrack(() => games.view.four?.moves ?? 0);
  let fresh = $state<{ idx: number; move: number } | null>(null);

  const cell = (r: number, c: number) => board[r * 7 + c] ?? '0';
  const full = (c: number) => cell(0, c) !== '0';
  const landRow = (c: number) => {
    for (let r = 5; r >= 0; r--) if (cell(r, c) === '0') return r;
    return -1;
  };

  $effect(() => {
    const moves = f?.moves ?? 0;
    const col = f?.last ?? -1;
    if (moves <= lastMoves) {
      lastMoves = moves;
      return;
    }
    lastMoves = moves;
    if (col < 0) return;
    for (let r = 0; r < 6; r++) {
      if (cell(r, col) !== '0') {
        fresh = { idx: r * 7 + col, move: moves };
        navigator.vibrate?.(12);
        return;
      }
    }
  });

  const aim = $derived.by(() => {
    if (!turn) return -1;
    if (hover !== null && !full(hover)) return hover;
    const pick = f && f.last >= 0 ? f.last : 3;
    return !full(pick) ? pick : (cols.find((c) => !full(c)) ?? -1);
  });

  const statusKey = $derived(
    ended ? (v.result === 'win' ? 'gameWon' : v.result === 'lose' ? 'gameLost' : 'gameTie') : turn ? 'gameYourTurn' : 'gameTheirTurn',
  );
</script>

<div class="four">
  <p class="turn" class:mine={turn || (ended && v.result === 'win')} role="status">{i18n.t(statusKey)}</p>

  <div class="arrows" aria-hidden="true">
    {#each cols as c (c)}
      <span class="arrow" class:on={aim === c}><Icon name="arrowDown" /></span>
    {/each}
  </div>

  <div class="board" role="group" aria-label={i18n.t('gameFourBoard')} onpointerleave={() => (hover = null)}>
    {#each cols as c (c)}
      {@const blocked = !turn || full(c)}
      {@const ghost = turn && hover === c ? landRow(c) : -1}
      <button
        type="button"
        class="col"
        class:hot={!blocked && hover === c}
        disabled={blocked}
        aria-label={i18n.t('gameFourCol', { n: c + 1 })}
        onpointerenter={() => (hover = c)}
        onfocus={() => (hover = c)}
        onblur={() => (hover = null)}
        onclick={() => games.drop(c)}
      >
        {#each rows as r (r)}
          {@const idx = r * 7 + c}
          {@const d = cell(r, c)}
          <span class="hole" class:ghost={ghost === r}>
            {#if d !== '0'}
              {#key fresh?.idx === idx ? fresh.move : 0}
                <span
                  class="piece"
                  class:me={d === '1'}
                  class:them={d === '2'}
                  class:drop={fresh?.idx === idx}
                  class:win={winSet.has(idx)}
                  class:dim={winSet.size > 0 && !winSet.has(idx)}
                  style:--row={r}
                ></span>
              {/key}
            {/if}
          </span>
        {/each}
      </button>
    {/each}
  </div>

  <p class="hint">{i18n.t('gameFourHint')}</p>
</div>

<style>
  .four { display: flex; flex-direction: column; align-items: center; gap: var(--spacing-s); }
  .turn { font: var(--weight-bold) var(--text-xl) / var(--leading-tight) var(--font-display); color: var(--color-muted); }
  .turn.mine { color: var(--color-accent-text); }
  .arrows { width: 100%; display: grid; grid-template-columns: repeat(7, 1fr); padding: 0 var(--layout-glass-pad); color: var(--color-accent-text); }
  .arrow { height: var(--size-icon-l); display: flex; justify-content: center; opacity: 0; transition: opacity var(--duration-fast) var(--easing-standard); }
  .arrow.on { opacity: 1; animation: bob var(--duration-nudge) var(--easing-standard) infinite; }

  .board {
    width: 100%;
    padding: var(--layout-glass-pad);
    border-radius: var(--radius-xl);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    gap: var(--layout-voice-inset);
    overflow: hidden;
  }

  .col {
    display: flex;
    flex-direction: column;
    gap: var(--layout-voice-inset);
    padding: 0;
    border-radius: var(--radius-m);
    background: transparent;
    cursor: pointer;
    transition: background var(--duration-fast) var(--easing-standard);
  }
  .col.hot { background: var(--color-fill); }
  .col:disabled { cursor: default; }

  .hole {
    position: relative;
    width: 100%;
    aspect-ratio: 1;
    border-radius: var(--radius-pill);
    background: var(--color-hole);
    box-shadow: inset 0 2px 4px var(--color-hole-shade);
  }
  .hole.ghost::after {
    content: '';
    position: absolute;
    inset: 0;
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    border: 2px dashed var(--color-accent-line);
  }

  .piece { position: absolute; inset: 0; border-radius: var(--radius-pill); transition: opacity var(--duration-base) var(--easing-standard); }
  .piece.me { background: var(--color-accent); }
  .piece.them { background: var(--color-text); }
  .piece.drop { animation: drop calc(var(--duration-base) + var(--row) * 40ms) var(--easing-emphasized) both; }
  .piece.win {
    box-shadow: 0 0 0 3px var(--color-accent-text);
    animation: win var(--duration-march) var(--easing-spring) var(--duration-slow) infinite alternate;
  }
  .piece.drop.win {
    animation:
      drop calc(var(--duration-base) + var(--row) * 40ms) var(--easing-emphasized) both,
      win var(--duration-march) var(--easing-spring) var(--duration-slow) infinite alternate;
  }
  .piece.dim { opacity: 0.4; }
  .hint { font-size: var(--text-s); color: var(--color-muted); }

  @keyframes drop {
    0% { transform: translateY(calc(-1 * (var(--row) + 1) * 118%)); }
    72% { transform: translateY(0); }
    86% { transform: translateY(-14%); }
    100% { transform: translateY(0); }
  }
  @keyframes bob {
    0%, 100% { transform: translateY(0); }
    50% { transform: translateY(4px); }
  }
  @keyframes win {
    from { transform: scale(0.92); }
    to { transform: scale(1.06); }
  }
  @media (prefers-reduced-motion: reduce) {
    .arrow.on, .piece.drop, .piece.win, .piece.drop.win { animation: none; }
  }
</style>
