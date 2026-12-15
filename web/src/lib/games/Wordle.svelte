<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { games } from './games.svelte';
  import WordleKeys from './WordleKeys.svelte';

  // Wordle Duel: 5-letter Indonesian word race, 6 tries.
  let { muted = false }: { muted?: boolean } = $props();

  const slots = [0, 1, 2, 3, 4];
  const rows = [0, 1, 2, 3, 4, 5];

  const v = $derived(games.view);
  const w = $derived(v.wordle);
  const mine = $derived(w?.mine ?? []);
  const theirs = $derived(w?.theirs ?? []);
  const playing = $derived(v.phase === 'play');
  const solved = $derived(mine.some((r) => r.m === 'ggggg'));
  const locked = $derived(!playing || solved || mine.length >= 6);

  let draft = $state('');
  let prevCount = 0;

  $effect(() => {
    if (mine.length !== prevCount || v.phase === 'versus') {
      prevCount = mine.length;
      draft = '';
    }
  });

  // Best known status per letter: g > y > x.
  const keyMarks = $derived.by(() => {
    const out: Record<string, 'g' | 'y' | 'x'> = {};
    const rank = { g: 3, y: 2, x: 1 };
    for (const row of mine) {
      for (let i = 0; i < row.w.length; i++) {
        const ch = row.w[i];
        const m = row.m[i];
        if (!ch || (m !== 'g' && m !== 'y' && m !== 'x')) continue;
        const cur = out[ch];
        if (!cur || rank[m] > rank[cur]) out[ch] = m;
      }
    }
    return out;
  });

  function addChar(ch: string) {
    if (!locked && draft.length < 5) draft += ch;
  }

  function backspace() {
    if (!locked && draft.length > 0) draft = draft.slice(0, -1);
  }

  function clearRow() {
    if (!locked) draft = '';
  }

  function submit() {
    if (locked || draft.length !== 5) return;
    games.word(draft);
  }

  function onKey(e: KeyboardEvent) {
    if (muted || locked || e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.key === 'Backspace') return backspace();
    if (e.key === 'Escape') return clearRow();
    if (e.key === 'Enter') return submit();
    if (/^[a-zA-Z]$/.test(e.key)) addChar(e.key.toLowerCase());
  }

  const hint = $derived(
    games.refused === 'short'
      ? i18n.t('gameWordleNeedFive')
      : games.refused
        ? i18n.t(`gameRefused_${games.refused}`)
        : w?.answer
          ? i18n.t('gameWordleAnswer', { word: w.answer.toUpperCase() })
          : '',
  );
</script>

<svelte:window onkeydown={onKey} />

<div class="wordle">
  <div class="stat">
    <div class="side">
      <span class="me"><Icon name="person" /></span>
      <div>
        <b>{i18n.t('gameYou')}</b>
        <span class="sub">
          {solved ? i18n.t('gameWordleSolved', { n: mine.length }) : i18n.t('gameWordleTry', { n: Math.min(6, mine.length + 1) })}
        </span>
      </div>
    </div>
    <div class="side right">
      <div class="opp">
        <span class="label">{i18n.t('gameWordleTheirs')}</span>
        <div class="mini" aria-hidden="true">
          {#each theirs as m, i (i)}
            <div class="mini-row">
              {#each m.split('') as ch, j (j)}
                <span class:g={ch === 'g'} class:y={ch === 'y'} class:x={ch === 'x'}></span>
              {/each}
            </div>
          {/each}
        </div>
      </div>
      <span class="them">?</span>
    </div>
  </div>

  <div class="grid" role="group" aria-label="Wordle Duel">
    {#each rows as r (r)}
      {@const past = mine[r]}
      {@const active = !past && r === mine.length && !locked}
      <div class="line">
        {#each slots as c (c)}
          {@const ch = (past ? past.w[c] : active ? draft[c] : '') ?? ''}
          {@const mk = (past ? past.m[c] : '') ?? ''}
          <span class="tile" class:exact={mk === 'g'} class:present={mk === 'y'} class:absent={mk === 'x'} class:typed={active && !!ch}>
            {ch.toUpperCase()}
          </span>
        {/each}
      </div>
    {/each}
  </div>

  {#if hint}<p class="note" class:reveal={!!w?.answer} role="status">{hint}</p>{/if}

  <div class="pad">
    <WordleKeys marks={keyMarks} disabled={locked} canEnter={draft.length === 5} canClear={draft.length > 0} onchar={addChar} onback={backspace} onclear={clearRow} onenter={submit} />
  </div>
</div>

<style>
  .wordle { display: flex; flex-direction: column; flex: 1; min-height: 0; gap: var(--spacing-m); }
  .stat { display: flex; align-items: center; justify-content: space-between; padding: var(--spacing-xs) var(--spacing-s); border-radius: var(--radius-l); background: var(--color-surface); border: 1px solid var(--color-border); }
  .side { display: flex; align-items: center; gap: var(--spacing-xs); }
  .side > div { display: flex; flex-direction: column; }
  .side b { font-size: var(--text-s); font-weight: var(--weight-bold); }
  .sub { font-size: var(--text-xs); color: var(--color-accent-text); font-weight: var(--weight-medium); }
  .me, .them { display: grid; place-items: center; width: var(--size-avatar); height: var(--size-avatar); border-radius: var(--radius-pill); }
  .me { background: var(--color-accent); color: var(--color-on-accent); }
  .them { background: var(--color-surface2); border: 1.5px solid var(--color-border); color: var(--color-muted); font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display); }
  .opp { align-items: flex-end; gap: var(--spacing-2xs); }
  .label { font-size: var(--text-xs); color: var(--color-muted); }
  .mini { display: flex; flex-direction: column; gap: var(--size-wave-gap); align-items: flex-end; }
  .mini-row { display: flex; gap: var(--size-wave-gap); }
  .mini-row span { width: var(--spacing-xs); height: var(--spacing-xs); border-radius: 2px; background: var(--color-absent); }
  .mini-row span.g { background: var(--color-exact); }
  .mini-row span.y { background: var(--color-present); }
  /* Generous breathing room below the Kamu stat card. */
  .grid { width: 100%; max-width: 280px; margin: var(--spacing-xs) auto 0; display: flex; flex-direction: column; gap: var(--layout-voice-inset); }
  .line { display: grid; grid-template-columns: repeat(5, 1fr); gap: var(--layout-voice-inset); }
  .tile { aspect-ratio: 1; border-radius: var(--radius-quote); background: var(--color-surface); border: 1.5px solid var(--color-border); display: grid; place-items: center; font: var(--weight-bold) var(--text-xl) / var(--leading-none) var(--font-display); }
  .tile.typed { background: var(--color-surface2); border-color: var(--color-accent-text); }
  .tile.exact { background: var(--color-exact); color: var(--color-on-exact); border-color: transparent; }
  .tile.present { background: var(--color-present); color: var(--color-on-present); border-color: transparent; }
  .tile.absent { background: var(--color-absent); color: var(--color-muted); border-color: transparent; }
  .note { text-align: center; font-size: var(--text-s); color: var(--color-muted); font-weight: var(--weight-medium); }
  .note.reveal { color: var(--color-accent-text); font-weight: var(--weight-bold); }
  .pad { margin-top: auto; }
</style>
