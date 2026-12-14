<script lang="ts">
  import { tokens } from '$design';
  import Icon from '$lib/components/Icon.svelte';
  import { games } from '$lib/games/games.svelte';
  import { named } from '$lib/games/names';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import Reactable from '$lib/reactions/Reactable.svelte';
  import { answers } from './answers.svelte';
  import Dots from './Dots.svelte';
  import { ngobrol, type TalkCard } from './ngobrol.svelte';

  // Rate It: 5 rounds, rate a thing 1 to 10; both numbers open together.
  let { card }: { card: TalkCard } = $props();

  const t = $derived(card.talk);
  const done = $derived(card.over || card.kept);
  const scale = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10] as const;

  $effect(() => {
    for (const p of t.rated ?? []) {
      answers.set(p.ref, 'them', `${named(p.thing)}: ${p.theirs}/10`);
    }
  });
</script>

{#if !done}
  <div class="subject">
    <p class="thing">{named(t.question)}</p>
    <p class="prompt">{i18n.t('talkRatePrompt')}</p>
  </div>
  <div class="scale" role="radiogroup" aria-label={i18n.t('talkRateLabel')}>
    {#each scale as n (n)}
      <button
        type="button"
        role="radio"
        aria-checked={t.choice === n}
        class:on={t.choice === n}
        disabled={t.choice !== -1}
        onclick={() => ngobrol.rate(n)}
      >
        {n}
      </button>
    {/each}
  </div>
  {#if t.choice !== -1}
    <p class="wait" role="status"><Dots />{i18n.t('talkWaitPick')}</p>
  {:else if t.answered.them}
    <p class="picked" role="status"><Icon name="lock" size={tokens.size.iconS} />{i18n.t('talkTheyPicked')}</p>
  {/if}
{/if}

{#if t.rated?.length}
  <ul aria-label={i18n.t('talkRounds')}>
    {#each t.rated as past, i (past.ref ?? i)}
      <li>
        <Reactable seq={past.ref ?? 0} from="them" fill>
          <div class="past">
            <span class="name">{named(past.thing)}</span>
            <span class="badge">{i18n.t('gameYou')} {past.mine}</span>
            <span class="badge">{i18n.t('gameThem')} {past.theirs}</span>
          </div>
        </Reactable>
      </li>
    {/each}
  </ul>
{/if}

{#if done && !card.kept && games.view.phase === 'over'}
  <button class="act" type="button" onclick={() => games.invite('rate')}>{i18n.t('talkAgain')}</button>
{:else if !done}
  <button class="act" type="button" onclick={() => ngobrol.stop()}>{i18n.t('gameQuit')}</button>
{/if}

<style>
  .thing {
    font: var(--weight-bold) var(--text-xl) / var(--leading-tight) var(--font-display);
  }

  .prompt {
    margin-top: var(--spacing-2xs);
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .scale {
    display: grid;
    grid-template-columns: repeat(5, 1fr);
    gap: var(--spacing-2xs);
  }

  .scale button {
    height: var(--size-touch);
    border-radius: var(--radius-quote);
    background: var(--color-fill);
    font: var(--weight-bold) var(--text-l) / var(--leading-none) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  .scale button.on {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .scale button:disabled {
    cursor: default;
  }

  .picked {
    display: flex;
    align-items: center;
    gap: var(--spacing-2xs);
    color: var(--color-accent-text);
    font-size: var(--text-s);
    font-weight: var(--weight-bold);
  }

  ul {
    margin: 0;
    padding: var(--spacing-xs) 0 0;
    list-style: none;
    border-top: 1px solid var(--color-border);
  }

  li {
    padding: var(--spacing-2xs) 0;
  }

  .past {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    font-size: var(--text-s);
  }

  .name {
    flex: 1;
    min-width: 0;
  }
</style>
