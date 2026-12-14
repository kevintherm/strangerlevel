<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { games } from '$lib/games/games.svelte';
  import { named } from '$lib/games/names';
  import Reactable from '$lib/reactions/Reactable.svelte';
  import { answers } from './answers.svelte';
  import Dots from './Dots.svelte';
  import { ngobrol, type TalkCard } from './ngobrol.svelte';

  // This or That: quick picks, then how many were the same.
  let { card }: { card: TalkCard } = $props();

  const t = $derived(card.talk);
  const done = $derived(card.over || card.kept);
  const [a, b] = $derived(t.options ?? []);
  const pastLine = (o: [{ id: string; en: string }, { id: string; en: string }]) =>
    i18n.t('talkOrLine', { a: named(o[0]), b: named(o[1]).toLocaleLowerCase(i18n.lang) });

  $effect(() => {
    for (const p of t.past ?? []) {
      const picked = p.options[p.theirs];
      if (picked) answers.set(p.ref, 'them', named(picked));
    }
  });
</script>

{#if done}
  <div class="score">
    <b>{t.alike} / {t.past?.length ?? 0}</b>
    <span>{i18n.t('talkAlikeCount')}</span>
  </div>
{:else}
  <p class="big">{i18n.t('talkOr', { a: named(a), b: named(b).toLocaleLowerCase(i18n.lang) })}</p>
  <div class="pair">
    {#each [a, b] as option, i (i)}
      <button
        class="option"
        class:on={t.choice === i}
        type="button"
        aria-pressed={t.choice === i}
        disabled={t.choice !== -1}
        onclick={() => ngobrol.choose(i)}
      >
        {named(option)}
        {#if t.choice === i}<span>{i18n.t('talkYourPick')}</span>{/if}
      </button>
    {/each}
  </div>
  {#if t.choice !== -1}
    <p class="wait" role="status"><Dots />{i18n.t('talkWaitPick')}</p>
  {:else if t.answered.them}
    <p class="note" role="status">{i18n.t('talkTheyPicked')}</p>
  {/if}
{/if}
{#if t.past?.length}
  <ul aria-label={i18n.t('talkRounds')}>
    {#each t.past as past, i (past.ref ?? i)}
      <li>
        <Reactable seq={past.ref ?? 0} from="them" fill>
          <div class="past">
            <span>{pastLine(past.options)}</span>
            <span class="badge" class:alike={past.alike}>{i18n.t(past.alike ? 'talkAlike' : 'talkDiffer')}</span>
          </div>
        </Reactable>
      </li>
    {/each}
  </ul>
{/if}
{#if done && !card.kept && games.view.phase === 'over'}
  <button class="act" type="button" onclick={() => games.invite('thisor')}>{i18n.t('talkAgain')}</button>
{:else if !done}
  <button class="act" type="button" onclick={() => ngobrol.stop()}>{i18n.t('gameQuit')}</button>
{/if}

<style>
  .option {
    height: var(--size-option);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    border-radius: var(--radius-quote);
    background: var(--color-fill);
    font: var(--weight-bold) var(--text-l) / var(--leading-tight) var(--font-display);
  }

  .option.on {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .option:disabled {
    cursor: default;
  }

  .option span {
    font: var(--weight-bold) var(--text-xs) / var(--leading-normal) var(--font-body);
  }

  .score {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: var(--spacing-2xs) 0;
  }

  .score b {
    color: var(--color-accent-text);
    font: var(--weight-bold) var(--text-3xl) / var(--leading-none) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  .score span {
    color: var(--color-muted);
    font-size: var(--text-s);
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
    justify-content: space-between;
    gap: var(--spacing-xs);
    font-size: var(--text-s);
  }

  .badge.alike {
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }
</style>
