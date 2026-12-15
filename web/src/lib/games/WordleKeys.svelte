<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  // QWERTY keyboard for Wordle Duel: backspace (⌫) stays on row 3, while
  // Clear (wipes the whole row) and Enter sit in a dedicated 1-row 2-col bar below.
  let {
    marks,
    disabled,
    canEnter,
    canClear,
    onchar,
    onback,
    onclear,
    onenter,
  }: {
    marks: Record<string, 'g' | 'y' | 'x'>;
    disabled: boolean;
    canEnter: boolean;
    canClear: boolean;
    onchar: (ch: string) => void;
    onback: () => void;
    onclear: () => void;
    onenter: () => void;
  } = $props();

  const rows = [
    ['q', 'w', 'e', 'r', 't', 'y', 'u', 'i', 'o', 'p'],
    ['a', 's', 'd', 'f', 'g', 'h', 'j', 'k', 'l'],
    ['z', 'x', 'c', 'v', 'b', 'n', 'm'],
  ];
</script>

<div class="keys" role="group" aria-label="Wordle Duel">
  {#each rows as row, i (i)}
    <div class="row" class:mid={i === 1} class:bot={i === 2}>
      {#each row as k (k)}
        {@const st = marks[k]}
        <button
          type="button"
          class="key"
          class:exact={st === 'g'}
          class:present={st === 'y'}
          class:absent={st === 'x'}
          {disabled}
          onclick={() => onchar(k)}
        >
          {k.toUpperCase()}
        </button>
      {/each}
      {#if i === 2}
        <button type="button" class="key del" {disabled} aria-label={i18n.t('gameWordleDelete')} onclick={onback}>
          <Icon name="backspace" size={18} />
        </button>
      {/if}
    </div>
  {/each}

  <div class="actions">
    <button type="button" class="clear" disabled={disabled || !canClear} onclick={onclear}>
      <Icon name="close" size={16} />
      <span>{i18n.t('gameWordleClear')}</span>
    </button>
    <button type="button" class="enter" disabled={disabled || !canEnter} onclick={onenter}>
      {i18n.t('gameWordleEnter')}
    </button>
  </div>
</div>

<style>
  .keys {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xs);
    padding: var(--layout-glass-pad) var(--spacing-xs);
    border-radius: var(--radius-l);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
  }

  .row {
    display: flex;
    justify-content: center;
    gap: var(--spacing-2xs);
  }

  .row.mid { padding: 0 var(--spacing-s); }
  .row.bot { padding: 0 var(--spacing-xs) 0 var(--spacing-l); }

  .key {
    flex: 1;
    height: var(--size-avatar-m);
    border-radius: var(--radius-s);
    background: var(--color-key-bg);
    color: var(--color-text);
    display: grid;
    place-items: center;
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-display);
  }

  .key.del {
    flex: 1.5;
    background: var(--color-fill);
  }

  .key.exact { background: var(--color-exact); color: var(--color-on-exact); }
  .key.present { background: var(--color-present); color: var(--color-on-present); }
  .key.absent { background: var(--color-absent); color: var(--color-muted); }

  .actions {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--spacing-xs);
    margin-top: var(--spacing-2xs);
  }

  .clear,
  .enter {
    height: var(--size-touch);
    border-radius: var(--radius-m);
    display: flex;
    align-items: center;
    justify-content: center;
    gap: var(--spacing-2xs);
    font: var(--weight-bold) var(--text-s) / var(--leading-none) var(--font-display);
  }

  .clear { background: var(--color-fill); color: var(--color-text); }
  .enter { background: var(--color-accent); color: var(--color-on-accent); }
  button:disabled { opacity: 0.45; }
</style>
