<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { talking } from '$lib/chat/talk.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim, glide } from '$lib/motion';
  import { maxLength } from '$lib/realtime/protocol';

  // Separate floating minimizable chat window for games that own the bottom
  // keyboard (Wordle Duel), so messages never cram over the game board.
  let {
    open,
    unread,
    preview,
    onopen,
    onmin,
  }: {
    open: boolean;
    unread: number;
    preview: string;
    onopen: () => void;
    onmin: () => void;
  } = $props();

  let draft = $state('');
  let scroller = $state<HTMLDivElement>();

  const messages = $derived(
    talking.now.items.filter((i): i is Extract<typeof i, { kind: 'msg' }> => i.kind === 'msg').slice(-16),
  );

  $effect(() => {
    if (open && scroller) {
      void messages.length;
      scroller.scrollTop = scroller.scrollHeight;
    }
  });

  function send(e: SubmitEvent) {
    e.preventDefault();
    const text = draft.trim();
    if (!text) return;
    talking.now.say(text);
    draft = '';
  }
</script>

{#if !open && unread > 0 && preview}
  <button class="pill" type="button" onclick={onopen} transition:glide={'up'}>
    <span class="badge">{unread}</span>
    <span class="clip">{preview}</span>
  </button>
{/if}

{#if open}
  <div class="scrim" aria-hidden="true" onclick={onmin} transition:dim></div>
  <div class="win" role="dialog" aria-label={i18n.t('gameChatTitle')} transition:glide={'up'}>
    <header>
      <span class="ic"><Icon name="chat" size={16} /></span>
      <div class="head">
        <h2>{i18n.t('gameChatTitle')}</h2>
        <p>{i18n.t('gameChatSub')}</p>
      </div>
      <button class="min" type="button" aria-label={i18n.t('gameChatMin')} onclick={onmin}>
        <Icon name="minus" size={18} />
      </button>
    </header>

    <div class="msgs" bind:this={scroller}>
      {#if messages.length === 0}
        <p class="empty">{i18n.t('gameChatEmpty')}</p>
      {:else}
        {#each messages as m (m.key)}
          <span class="msg" class:me={m.from === 'me'}>{m.text}</span>
        {/each}
      {/if}
    </div>

    <form onsubmit={send}>
      <label class="hidden" for="mini-chat-input">{i18n.t('messageLabel')}</label>
      <input
        id="mini-chat-input"
        bind:value={draft}
        placeholder={i18n.t('messagePlaceholder')}
        maxlength={maxLength}
        autocomplete="off"
        enterkeyhint="send"
      />
      <button class="send" type="submit" aria-label={i18n.t('send')} disabled={!draft.trim()}>
        <Icon name="send" size={18} />
      </button>
    </form>
  </div>
{/if}

<style>
  .pill {
    position: absolute;
    right: var(--spacing-m);
    bottom: calc(210px + var(--spacing-m));
    z-index: var(--layer-overlay);
    display: flex;
    align-items: center;
    gap: var(--spacing-xs);
    max-width: 240px;
    padding: var(--spacing-xs) var(--spacing-s) var(--spacing-xs) var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge), var(--glass-shadow);
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
  }

  .badge {
    min-width: var(--size-badge);
    height: var(--size-badge);
    padding: 0 var(--spacing-2xs);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
    display: grid;
    place-items: center;
    font: var(--weight-bold) var(--text-xs) / var(--leading-none) var(--font-display);
  }

  .clip { font-size: var(--text-s); font-weight: var(--weight-medium); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }

  .scrim { position: absolute; inset: 0; background: var(--color-scrim); z-index: var(--layer-overlay); }

  .win {
    position: absolute;
    left: var(--spacing-s);
    right: var(--spacing-s);
    bottom: var(--spacing-s);
    height: 360px;
    z-index: var(--layer-overlay);
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    padding: var(--spacing-s);
    border-radius: var(--radius-panel);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge), var(--glass-shadow);
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
  }

  header { display: flex; align-items: center; gap: var(--spacing-xs); }
  .ic { width: var(--size-reply-icon); height: var(--size-reply-icon); border-radius: var(--radius-pill); background: var(--color-accent-soft); color: var(--color-accent-text); display: grid; place-items: center; }
  .head { flex: 1; min-width: 0; }
  h2 { font: var(--weight-bold) var(--text-m) / var(--leading-tight) var(--font-display); }
  header p { font-size: var(--text-xs); color: var(--color-muted); }
  .min { width: var(--size-touch); height: var(--size-touch); border-radius: var(--radius-pill); background: var(--color-fill); display: grid; place-items: center; }

  .msgs { flex: 1; overflow-y: auto; display: flex; flex-direction: column; gap: var(--spacing-xs); padding: var(--spacing-2xs) 0; }
  .msgs > * { flex-shrink: 0; }
  .empty { margin: auto; color: var(--color-muted); font-size: var(--text-s); }
  .msg { align-self: flex-start; max-width: 82%; padding: var(--spacing-xs) var(--spacing-s); border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-bubble) var(--radius-xs); background: var(--color-surface2); font-size: var(--text-s); }
  .msg.me { align-self: flex-end; border-radius: var(--radius-bubble) var(--radius-bubble) var(--radius-xs) var(--radius-bubble); background: var(--color-accent); color: var(--color-on-accent); }

  form { display: flex; align-items: center; gap: var(--spacing-xs); }
  input { flex: 1; min-width: 0; height: var(--size-touch); padding: 0 var(--spacing-m); border-radius: var(--radius-pill); background: var(--color-fill); font-size: var(--text-m); }
  .send { width: var(--size-touch); height: var(--size-touch); border-radius: var(--radius-pill); background: var(--color-accent); color: var(--color-on-accent); display: grid; place-items: center; }
  .send:disabled { opacity: 0.45; }
  .hidden { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
</style>
