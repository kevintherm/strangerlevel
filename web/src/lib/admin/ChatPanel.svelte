<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { api, type LiveChat } from './api';
  import { levelName } from './format';

  // Moves one running chat: to the start of a level, or a few turns on. The
  // server does it like real turns, so both phones see the XP and the level.
  let { chat, levels, changed }: { chat: LiveChat; levels: number[]; changed: () => void } = $props();

  let busy = $state(false);
  let failed = $state(false);

  async function set(turns: number) {
    busy = true;
    failed = false;
    try {
      await api.setTurns(chat.ref, turns);
      changed();
    } catch {
      failed = true;
    } finally {
      busy = false;
    }
  }

  const beyond = $derived(chat.level >= levels.length);
  const progress = $derived(Math.min(100, ((chat.turns - chat.start) / Math.max(1, chat.next - chat.start)) * 100));
</script>

<section class="card side" aria-label={i18n.t('adminChatPicked')} aria-busy={busy}>
  <div>
    <p class="sub">{i18n.t(chat.mine ? 'adminYourChat' : 'adminTheirChat')}</p>
    <h2 class="title">{i18n.t('adminLv', { n: chat.level })}</h2>
    <p class="name">{levelName(chat.level)}</p>
    <div class="progress">
      <span
        class="track"
        role="progressbar"
        aria-label={i18n.t('adminToNext')}
        aria-valuemin={chat.start}
        aria-valuemax={chat.next}
        aria-valuenow={chat.turns}
      >
        <span class="fill" style:width="{progress}%"></span>
      </span>
      <span class="count">{beyond ? chat.turns : `${chat.turns} / ${chat.next}`}</span>
    </div>
  </div>

  <div>
    <h3>{i18n.t('adminJump')}</h3>
    <div class="levels" role="group" aria-label={i18n.t('adminJump')}>
      {#each levels as at, i (i)}
        <button type="button" aria-pressed={chat.level === i + 1} disabled={busy} onclick={() => set(at)}>
          <span class="lv">{i18n.t('adminLv', { n: i + 1 })}</span>
          <span class="lvname">{levelName(i + 1)}</span>
        </button>
      {/each}
    </div>
  </div>

  <div>
    <h3>{i18n.t('adminAdd')}</h3>
    <div class="adds">
      {#each [1, 10, 50] as n (n)}
        <button type="button" disabled={busy} onclick={() => set(chat.turns + n)}>+{n}</button>
      {/each}
    </div>
  </div>

  {#if failed}<p class="note" role="alert">{i18n.t('adminError')}</p>{/if}
  <p class="note">{i18n.t('adminBothSee')}</p>
  <p class="note">{i18n.t('adminDownCloses')}</p>
</section>

<style>
  .title {
    margin-top: var(--spacing-2xs);
    font: var(--weight-bold) var(--text-xl) / var(--leading-tight) var(--font-display);
  }

  .name {
    color: var(--color-muted);
  }

  .progress {
    margin-top: var(--spacing-s);
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
  }

  .track {
    flex: 1;
    height: var(--spacing-xs);
    border-radius: var(--radius-xs);
    background: var(--color-fill);
    overflow: hidden;
  }

  .fill {
    display: block;
    height: 100%;
    border-radius: var(--radius-xs);
    background: var(--color-accent);
  }

  .count {
    font-weight: var(--weight-bold);
    font-variant-numeric: tabular-nums;
  }

  h3 {
    font-size: var(--text-m);
  }

  .levels,
  .adds {
    margin-top: var(--spacing-s);
    display: grid;
    gap: var(--spacing-xs);
  }

  .levels {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }

  .adds {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .levels button {
    min-height: var(--size-button);
    padding: var(--spacing-xs) var(--spacing-2xs);
    border-radius: var(--radius-m);
    background: var(--color-fill);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
  }

  .levels button[aria-pressed='true'] {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .lv {
    font-weight: var(--weight-bold);
  }

  .lvname {
    font: var(--text-xs) / var(--leading-tight) var(--font-body);
    text-align: center;
  }

  .adds button {
    min-height: var(--size-button-m);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    font-weight: var(--weight-bold);
  }

  button:disabled {
    opacity: 0.5;
    cursor: default;
  }
</style>
