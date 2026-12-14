<script lang="ts">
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

  let hover = $state<number | null>(null);

  const cell = (r: number, c: number) => board[r * 7 + c] ?? '0';
  const full = (c: number) => cell(0, c) !== '0';

  const aim = $derived.by(() => {
    if (!turn) return -1;
    if (hover !== null && !full(hover)) return hover;
    const pick = f && f.last >= 0 ? f.last : 3;
    if (!full(pick)) return pick;
    return cols.find((c) => !full(c)) ?? -1;
  });
</script>

<div class="four">
  <p class="turn" class:mine={turn} role="status">{i18n.t(turn ? 'gameYourTurn' : 'gameTheirTurn')}</p>

  <div class="arrows" aria-hidden="true">
    {#each cols as c (c)}
      <span class="arrow" class:on={aim === c}><Icon name="arrowDown" /></span>
    {/each}
  </div>

  <div class="board" role="group" aria-label={i18n.t('gameFourBoard')} onpointerleave={() => (hover = null)}>
    {#each cols as c (c)}
      {@const blocked = !turn || full(c)}
      <button
        type="button"
        class="col"
        disabled={blocked}
        aria-label={i18n.t('gameFourCol', { n: c + 1 })}
        onpointerenter={() => (hover = c)}
        onfocus={() => (hover = c)}
        onblur={() => (hover = null)}
        onclick={() => games.drop(c)}
      >
        {#each rows as r (r)}
          {@const d = cell(r, c)}
          <span class="disc" class:me={d === '1'} class:them={d === '2'} class:empty={d === '0'}></span>
        {/each}
      </button>
    {/each}
  </div>

  <p class="hint">{i18n.t('gameFourHint')}</p>
</div>

<style>
  .four {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--spacing-s);
  }

  .turn {
    font: var(--weight-bold) var(--text-xl) / var(--leading-tight) var(--font-display);
    color: var(--color-muted);
  }

  .turn.mine {
    color: var(--color-accent-text);
  }

  .arrows {
    width: 100%;
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    padding: 0 var(--layout-glass-pad);
    color: var(--color-accent-text);
  }

  .arrow {
    height: var(--size-icon-l);
    display: flex;
    justify-content: center;
    opacity: 0;
    transition: opacity var(--duration-fast) var(--easing-standard);
  }

  .arrow.on {
    opacity: 1;
  }

  .board {
    width: 100%;
    padding: var(--layout-glass-pad);
    border-radius: var(--radius-xl);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
    display: grid;
    grid-template-columns: repeat(7, 1fr);
    gap: var(--layout-voice-inset);
  }

  .col {
    display: flex;
    flex-direction: column;
    gap: var(--layout-voice-inset);
    padding: 0;
    border-radius: var(--radius-m);
    background: transparent;
    cursor: pointer;
  }

  .col:disabled {
    cursor: default;
  }

  .disc {
    width: 100%;
    aspect-ratio: 1;
    border-radius: var(--radius-pill);
    background: var(--color-hole);
    transition: background var(--duration-fast) var(--easing-standard);
  }

  .disc.empty {
    box-shadow: inset 0 2px 4px var(--color-hole-shade);
  }

  .disc.me {
    background: var(--color-accent);
  }

  .disc.them {
    background: var(--color-text);
  }

  .hint {
    font-size: var(--text-s);
    color: var(--color-muted);
  }
</style>
