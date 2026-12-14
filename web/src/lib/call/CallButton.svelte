<script lang="ts">
  import { tokens } from '$design';
  import { chat } from '$lib/chat/chat.svelte';
  import { score } from '$lib/chat/score.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { call } from './call.svelte';

  // In the stranger chat's header: a video call from Lv 4. Below that it's
  // locked and only says when it opens.
  const open = $derived(score.level >= 4);
  const going = $derived(call.ringing || call.live);

  function tap() {
    if (!open) call.locked(tokens.duration.hint);
    else if (going) call.shown = call.live || call.view.by === 'me';
    else call.sheet = 'ask';
  }
</script>

{#if chat.phase === 'chat'}
  <button
    class="round"
    class:open
    class:going
    type="button"
    onclick={tap}
    aria-label={!open ? i18n.t('callLocked') : going ? i18n.t('callOpen') : i18n.t('callLabel')}
  >
    <Icon name="video" />
  </button>
{/if}

<style>
  .round {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    border: 1.5px solid var(--color-border);
    color: var(--color-muted);
  }

  .open {
    border-color: var(--color-accent-line);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }

  .open.going {
    background: none;
  }
</style>
