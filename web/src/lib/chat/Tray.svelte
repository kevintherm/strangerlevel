<script lang="ts">
  import { tokens } from '$design';
  import { call } from '$lib/call/call.svelte';
  import Icon, { type IconName } from '$lib/components/Icon.svelte';
  import { contacts } from '$lib/contacts/contacts.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim, rise, still } from '$lib/motion';
  import { chat } from './chat.svelte';
  import { talking } from './talk.svelte';
  import { tip } from './tip.svelte';

  // The composer's "+": games, optional saving each other (stranger chat only),
  // and the video call, each dimmed with the level it opens at until then.
  let {
    bottom,
    onclose,
    ongame,
    onsave,
    online = true,
  }: { bottom: number; onclose: () => void; ongame: () => void; onsave?: () => void; online?: boolean } = $props();

  type Tile = { icon: IconName; label: string; sub: string; locked: boolean; off?: boolean; pick: () => void };

  const opens = (n: number) => i18n.t('trayLocked', { n });
  const level = $derived(talking.now.score.level);
  const going = $derived(call.ringing || call.live);

  const tiles = $derived<Tile[]>([
    {
      icon: 'game',
      label: i18n.t('trayGame'),
      sub: level < 3 ? opens(3) : !online ? i18n.t('contactOffline') : i18n.t('trayGameSub'),
      locked: level < 3 || !online,
      pick: () => (level < 3 ? tip.show('game') : !online ? tip.show('offline') : ongame()),
    },
    ...(onsave
      ? [
          {
            icon: (contacts.offer === 'saved' ? 'personSaved' : contacts.offer === 'asked' ? 'personWait' : 'personAdd') as IconName,
            label: i18n.t('traySave'),
            sub:
              level < 2 ? opens(2)
              : contacts.offer === 'saved' ? i18n.t('traySaved')
              : contacts.offer === 'asked' || contacts.offer === 'request' ? i18n.t('trayAsked')
              : contacts.offer === 'closed' ? i18n.t('trayClosed')
              : i18n.t('traySaveSub'),
            locked: level < 2,
            off: contacts.offer === 'asked' || contacts.offer === 'closed',
            pick: save,
          },
        ]
      : []),
    {
      icon: 'video',
      label: i18n.t('trayCall'),
      sub: level < 4 ? opens(4) : !online && !going ? i18n.t('contactOffline') : going ? i18n.t('trayCallLive') : i18n.t('trayCallSub'),
      locked: level < 4 || (!online && !going),
      pick: video,
    },
  ]);

  function save() {
    if (level < 2) return tip.show('save');
    if (contacts.offer === 'saved' || contacts.offer === 'request')
      document.getElementById('offer-card')?.scrollIntoView({ behavior: still() ? 'auto' : 'smooth', block: 'center' });
    else if (!contacts.offer) onsave?.();
  }

  function video() {
    if (level < 4) call.locked(tokens.duration.hint);
    else if (!online && !going) tip.show('offline');
    else if (going) call.shown = call.live || call.view.by === 'me';
    else call.sheet = 'ask';
  }

  function pick(tile: Tile) {
    onclose();
    tile.pick();
  }

  const live = $derived(!onsave || chat.phase === 'chat');
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && onclose()} />

<button class="scrim" type="button" tabindex="-1" aria-label={i18n.t('plusClose')} onclick={onclose} transition:dim></button>
<div
  id="composer-tray"
  class="tray"
  class:two={tiles.length === 2}
  role="group"
  aria-label={i18n.t('plusLabel')}
  style:bottom="calc({bottom}px + var(--spacing-s) + var(--spacing-xs))"
  transition:rise
>
  {#each tiles as tile (tile.icon + tile.label)}
    <button class="tile" class:locked={tile.locked} type="button" aria-disabled={!tile.locked && (tile.off || !live)} onclick={() => pick(tile)}>
      <span class="icon"><Icon name={tile.icon} /></span>
      <span class="label">{tile.label}</span>
      <span class="sub">{tile.sub}</span>
    </button>
  {/each}
</div>

<style>
  .scrim {
    position: absolute;
    inset: 0;
    background: var(--color-scrim);
    z-index: var(--layer-sticky);
    cursor: default;
  }

  /* Concentric with the frame like the composer: radius panel, inset spacing.s. */
  .tray {
    position: absolute;
    left: var(--spacing-s);
    right: var(--spacing-s);
    padding: var(--layout-glass-pad);
    border-radius: var(--radius-panel);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge), var(--glass-shadow);
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    z-index: var(--layer-sticky);
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: var(--spacing-xs);
  }

  .tray.two {
    grid-template-columns: repeat(2, 1fr);
  }

  /* Inside the tray: panel radius (32) minus its padding (10). */
  .tile {
    height: var(--size-tile);
    padding: var(--spacing-s) var(--spacing-2xs);
    border-radius: var(--radius-l);
    background: var(--color-fill);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--spacing-2xs);
    text-align: center;
  }

  .icon {
    display: grid;
    place-items: center;
    width: var(--size-touch);
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }

  .locked .icon {
    background: var(--color-fill);
    color: var(--color-muted);
  }

  .label {
    font-size: var(--text-s);
    font-weight: var(--weight-bold);
  }

  .sub {
    color: var(--color-muted);
    font-size: var(--text-xs);
  }

  .locked .label {
    color: var(--color-muted);
  }
</style>
