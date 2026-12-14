<script lang="ts">
  import Sheet from '$lib/chat/Sheet.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { maxLine } from '$lib/realtime/protocol';
  import { ngobrol } from './ngobrol.svelte';

  // Two Truths and a Lie: three things about you, and which one is the lie.
  let { onclose }: { onclose: () => void } = $props();

  let lines = $state(['', '', '']);
  let lie = $state(-1);
  const ready = $derived(lie !== -1 && lines.every((l) => l.trim()));

  function send(event: SubmitEvent) {
    event.preventDefault();
    if (ready) void ngobrol.write(lines.map((l) => l.trim()), lie);
  }
</script>

<Sheet id="truths-title" title={i18n.t('talkSheetTitle')} {onclose}>
  {#snippet text()}
    <p>{i18n.t('talkSheetBody')}</p>
    <p>{i18n.t('talkSheetSafe')}</p>
  {/snippet}
  <form onsubmit={send}>
    {#each lines as _, i (i)}
      <div class="line">
        <label class="hidden" for="truth-{i}">{i18n.t('talkLine', { n: i + 1 })}</label>
        <input id="truth-{i}" bind:value={lines[i]} placeholder={i18n.t('talkLine', { n: i + 1 })} maxlength={maxLine} autocomplete="off" />
        <button
          type="button"
          class="pick"
          class:on={lie === i}
          aria-pressed={lie === i}
          aria-label={i18n.t('talkLieN', { n: i + 1 })}
          onclick={() => (lie = i)}>{i18n.t('talkLie')}</button>
      </div>
    {/each}
    <p class="hint">{i18n.t(lie === -1 ? 'talkPickLie' : 'talkLieIs', { n: lie + 1 })}</p>
    <button class="send" type="submit" disabled={!ready}>{i18n.t('talkSendLines')}</button>
  </form>
</Sheet>

<style>
  form {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .line {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    padding: var(--spacing-2xs);
    border-radius: var(--radius-in-sheet);
    background: var(--color-fill);
  }

  /* Inside the row: its radius minus the 4px inset. */
  input {
    flex: 1;
    min-width: 0;
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: calc(var(--radius-in-sheet) - var(--spacing-2xs));
    font-size: var(--text-m);
  }

  input::placeholder {
    color: var(--color-muted);
  }

  .pick {
    flex-shrink: 0;
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    border: 1.5px solid var(--color-border);
    color: var(--color-muted);
    font-weight: var(--weight-bold);
  }

  .pick.on {
    border-color: var(--color-danger);
    background: var(--color-danger-soft);
    color: var(--color-danger);
  }

  .hint {
    margin: 0 var(--spacing-s);
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  .send {
    height: var(--size-button-m);
    border-radius: var(--radius-in-sheet);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-m) / var(--leading-none) var(--font-display);
  }

  .send:disabled {
    opacity: 0.5;
    cursor: default;
  }

  .hidden {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
  }
</style>
