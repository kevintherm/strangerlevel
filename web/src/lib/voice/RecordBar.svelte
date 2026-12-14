<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim } from '$lib/motion';
  import { talking } from '$lib/chat/talk.svelte';
  import { clock } from './player.svelte';
  import { recorder } from './recorder.svelte';

  const time = $derived(clock(recorder.elapsed));

  async function send() {
    const note = await recorder.finish();
    if (note) talking.now.sayVoice(note);
  }
</script>

<div class="bar" in:dim>
  <button class="delete" type="button" aria-label={i18n.t('recDelete')} onclick={() => recorder.cancel()}>
    <Icon name="trash" />
  </button>
  <div class="track" role="timer" aria-label={i18n.t('recording', { time })}>
    <span class="dot" class:live={recorder.state === 'recording'} aria-hidden="true"></span>
    <span class="time">{time}</span>
    <div class="wave" aria-hidden="true">
      {#each recorder.live as level, i (i)}
        <span style:height="{Math.max(0.12, level) * 100}%"></span>
      {/each}
    </div>
  </div>
  <button class="send" type="button" aria-label={i18n.t('recSend')} onclick={send}>
    <Icon name="send" />
  </button>
</div>

<style>
  .bar {
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
  }

  button {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
  }

  .delete {
    background: var(--color-fill);
    color: var(--color-danger);
  }

  .send {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }

  .track {
    flex: 1;
    min-width: 0;
    height: var(--size-touch);
    padding: 0 var(--spacing-m);
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
  }

  .dot {
    flex-shrink: 0;
    width: var(--size-rec-dot);
    height: var(--size-rec-dot);
    border-radius: var(--radius-pill);
    background: var(--color-danger);
  }

  .dot.live {
    animation: pulse var(--duration-march) var(--easing-standard) infinite alternate;
  }

  .time {
    flex-shrink: 0;
    font: var(--weight-bold) var(--text-m) / var(--leading-none) var(--font-display);
    font-variant-numeric: tabular-nums;
  }

  /* Newest on the right; older levels slide off the left. */
  .wave {
    flex: 1;
    min-width: 0;
    height: var(--size-wave);
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: var(--size-wave-gap);
  }

  .wave span {
    flex-shrink: 0;
    width: var(--size-wave-bar);
    border-radius: var(--radius-pill);
    background: var(--color-muted);
  }

  @keyframes pulse {
    to {
      opacity: 0.35;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .dot.live {
      animation: none;
    }
  }
</style>
