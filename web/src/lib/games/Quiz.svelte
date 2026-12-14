<script lang="ts">
  import { tokens } from '$design';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { games } from './games.svelte';
  import { named } from './names';

  // Quiz Duel's question card: category, prompt, four options, and status.
  const v = $derived(games.view);
  const q = $derived(v.quiz);
  const locked = $derived(!q || q.choice !== -1 || v.phase !== 'play');
  const revealed = $derived(!!q && q.answer !== -1);
</script>

{#if q}
  <section class="card" aria-label={named(q.cat)}>
    <span class="cat">{named(q.cat)}</span>
    <p class="prompt">{named(q.q)}</p>
    <div class="options">
      {#each q.options as opt, i (i)}
        {@const on = q.choice === i}
        {@const right = revealed && q.answer === i}
        {@const wrong = revealed && on && q.answer !== i}
        <button
          type="button"
          class:on={on && !revealed}
          class:right
          class:wrong
          aria-pressed={on}
          disabled={locked}
          onclick={() => games.pick(i)}
        >
          <span class="text">{named(opt)}</span>
          {#if right}
            <span class="tag">{i18n.t('gameQuizRight')}</span>
          {:else if on}
            <span class="tag">{i18n.t('talkYourPick')}</span>
          {/if}
        </button>
      {/each}
    </div>
    {#if !revealed && q.them}
      <p class="status" role="status"><Icon name="lock" size={tokens.size.iconS} />{i18n.t('gameQuizTheyAnswered')}</p>
    {/if}
  </section>
{/if}

<style>
  .card {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    padding: var(--spacing-m);
    border-radius: var(--radius-xl);
    background: var(--color-surface);
    border: 1px solid var(--color-border);
  }

  .cat {
    align-self: flex-start;
    padding: var(--spacing-2xs) var(--spacing-s);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    color: var(--color-muted);
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
  }

  .prompt {
    margin-bottom: var(--spacing-2xs);
    font: var(--weight-bold) var(--text-xl) / var(--leading-tight) var(--font-display);
  }

  .options {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  button {
    min-height: var(--size-call-button);
    padding: var(--spacing-s) var(--spacing-m);
    border-radius: var(--radius-quote);
    border: 1px solid transparent;
    background: var(--color-fill);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--spacing-xs);
    text-align: left;
    font-size: var(--text-m);
    font-weight: var(--weight-bold);
  }

  button:disabled {
    cursor: default;
  }

  button.on,
  button.right {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  button.wrong {
    border-color: var(--color-danger);
    background: var(--color-danger-soft);
    color: var(--color-danger);
  }

  .text {
    flex: 1;
    min-width: 0;
  }

  .tag {
    flex-shrink: 0;
    font-size: var(--text-xs);
    font-weight: var(--weight-bold);
  }

  .status {
    display: flex;
    align-items: center;
    gap: var(--spacing-2xs);
    color: var(--color-accent-text);
    font-size: var(--text-s);
    font-weight: var(--weight-bold);
  }
</style>
