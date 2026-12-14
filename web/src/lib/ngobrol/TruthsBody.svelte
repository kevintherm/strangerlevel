<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import Reactable from '$lib/reactions/Reactable.svelte';
  import { answers } from './answers.svelte';
  import Dots from './Dots.svelte';
  import { ngobrol, type TalkCard } from './ngobrol.svelte';

  // Two Truths and a Lie: one writes three things, the other taps the lie.
  let { card }: { card: TalkCard } = $props();

  const t = $derived(card.talk);
  const open = $derived(!card.kept && !card.over);
  const lines = $derived(ngobrol.lines(t.lines));
  const guessed = $derived(t.guess !== -1);
  const caught = $derived(t.guess === t.lie);
  const result = $derived(t.write ? (caught ? 'talkFound' : 'talkFooled') : caught ? 'talkCaught' : 'talkMissed');

  $effect(() => {
    if (!guessed || !lines || !t.lineRefs) return;
    const from = t.write ? 'me' : 'them';
    for (let i = 0; i < 3; i++) answers.set(t.lineRefs[i], from, lines[i]);
  });

  function badge(i: number) {
    if (t.lie === i) return 'talkLie';
    if (t.guess === i) return t.write ? 'talkTheirGuess' : 'talkYourGuess';
    return '';
  }
</script>

{#if !t.lines}
  {#if t.write && open}
    <p>{i18n.t('talkWriteBody')}</p>
    <div class="pair">
      <button class="act" type="button" onclick={() => ngobrol.stop()}>{i18n.t('gameQuit')}</button>
      <button class="act fill" type="button" onclick={() => (ngobrol.writing = true)}>{i18n.t('talkWrite')}</button>
    </div>
  {:else if open}
    <p class="wait" role="status"><Dots />{i18n.t('talkWriting')}</p>
  {:else}
    <p class="note">{i18n.t('talkStopped')}</p>
  {/if}
{:else}
  <ul aria-label={i18n.t(t.write ? 'talkYourLines' : 'talkTheirLines')}>
    {#each lines ?? ['', '', ''] as line, i (i)}
      {@const b = badge(i)}
      <li>
        <Reactable seq={guessed ? (t.lineRefs?.[i] ?? 0) : 0} from={t.write ? 'me' : 'them'} fill>
          <button
            type="button"
            class:lie={b === 'talkLie'}
            aria-pressed={t.guess === i}
            disabled={!open || t.write || guessed}
            onclick={() => ngobrol.lie(i)}
          >
            <span class="text">{line}</span>
            {#if b}<span class="badge">{i18n.t(b)}</span>{/if}
          </button>
        </Reactable>
      </li>
    {/each}
  </ul>
  {#if guessed}
    <p class="big" class:caught role="status">{i18n.t(result)}</p>
  {/if}
  {#if !open}
    <!-- A finished round: nothing to tap. -->
  {:else if !guessed && !t.write}
    <p class="note">{i18n.t('talkOneTap')}</p>
  {:else if !guessed}
    <p class="wait" role="status"><Dots />{i18n.t('talkWaitGuess')}</p>
  {:else if !t.write}
    <div class="pair">
      <button class="act" type="button" onclick={() => ngobrol.stop()}>{i18n.t('gameQuit')}</button>
      <button class="act fill" type="button" onclick={() => ngobrol.swap()}>{i18n.t('talkSwap')}</button>
    </div>
  {:else}
    <p class="wait" role="status"><Dots />{i18n.t('talkWaitSwap')}</p>
    <button class="act" type="button" onclick={() => ngobrol.stop()}>{i18n.t('gameQuit')}</button>
  {/if}
{/if}

<style>
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  li button {
    width: 100%;
    min-height: var(--size-button-m);
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    padding: var(--spacing-s) var(--spacing-m);
    border-radius: var(--radius-quote);
    border: 1px solid transparent;
    background: var(--color-fill);
    text-align: left;
    font-size: var(--text-m);
  }

  li button:disabled {
    cursor: default;
  }

  li button[aria-pressed='true'] {
    border-color: var(--color-border);
  }

  .text {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
  }

  li button.lie {
    border-color: var(--color-danger);
    background: var(--color-danger-soft);
  }

  li button.lie .badge {
    background: var(--color-danger-soft);
    color: var(--color-danger);
  }

  .caught {
    color: var(--color-accent-text);
  }
</style>
