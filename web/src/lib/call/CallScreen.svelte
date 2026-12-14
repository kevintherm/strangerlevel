<script lang="ts">
  import { tokens } from '$design';
  import Bubble from '$lib/games/Bubble.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { dim, rise } from '$lib/motion';
  import { call } from './call.svelte';
  import CallControls from './CallControls.svelte';
  import CallTop from './CallTop.svelte';
  import { media } from './media.svelte';
  import Video from './Video.svelte';

  // The video call, full screen over the chat: your own camera while it
  // rings, then theirs, blurred until you choose to see it.
  let { onmore }: { onmore: () => void } = $props();

  let bottom = $state(0);

  // The chat under the call can't be reached until the call is put away.
  function cover(node: HTMLElement) {
    const under = [...(node.parentElement?.children ?? [])].filter((el): el is HTMLElement => el !== node && el instanceof HTMLElement);
    under.forEach((el) => (el.inert = true));
    return () => under.forEach((el) => (el.inert = false));
  }
</script>

<div class="screen" {@attach cover} role="region" aria-label={i18n.t('callLabel')} transition:dim style:--dock="{bottom}px">
  {#if call.live}
    <Video stream={call.remote} veiled={call.blurred} />
    {#if !call.remote}
      <p class="middle" role="status">{i18n.t('callConnecting')}</p>
    {:else if call.blurred}
      <div class="veil" role="group" aria-labelledby="veil-title" transition:rise>
        <span class="icon"><Icon name="eyeOff" size={tokens.size.iconL} /></span>
        <h2 id="veil-title">{i18n.t('callBlurTitle')}</h2>
        <p>{i18n.t('callBlurBody1')}</p>
        <p>{i18n.t('callBlurBody2')}</p>
        <button type="button" onclick={() => (call.blurred = false)}>{i18n.t('callShow')}</button>
      </div>
    {/if}
  {:else if media.hasCamera && media.camOn}
    <Video stream={media.stream} mine />
  {/if}
  <div class="shade" aria-hidden="true"></div>

  <CallTop {onmore} />

  {#if call.live}
    <div class="pip" role="img" aria-label={i18n.t('callYou')}>
      {#if media.hasCamera && media.camOn}<Video stream={media.stream} mine />{:else}<Icon name="videoOff" />{/if}
    </div>
  {:else}
    <p class="preview">{i18n.t('callPreview')}</p>
  {/if}

  <Bubble label={i18n.t('callThem')} />
  <CallControls bind:height={bottom} />
</div>

<style>
  .screen {
    position: absolute;
    inset: 0;
    overflow: hidden;
    background: var(--color-call-bg);
    color: var(--color-call-text);
    z-index: var(--layer-overlay);
  }

  .shade {
    position: absolute;
    inset: 0;
    pointer-events: none;
    background: linear-gradient(
      to bottom,
      var(--color-call-shade) 0%,
      var(--color-call-shade-clear) 22%,
      var(--color-call-shade-clear) 70%,
      var(--color-call-shade) 100%
    );
  }

  .middle {
    position: absolute;
    top: 50%;
    left: 0;
    right: 0;
    text-align: center;
    color: var(--color-call-muted);
  }

  /* Glass over their blurred video: floating UI. */
  .veil {
    position: absolute;
    top: 50%;
    left: var(--spacing-xl);
    right: var(--spacing-xl);
    transform: translateY(-50%);
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: var(--spacing-xs);
    padding: var(--spacing-l);
    border-radius: var(--radius-panel);
    background: var(--color-call-glass);
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    border: 1px solid var(--glass-border);
    text-align: center;
    z-index: var(--layer-raised);
  }

  .icon {
    display: grid;
    place-items: center;
    width: var(--size-button-m);
    height: var(--size-button-m);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent);
  }

  h2 {
    margin-top: var(--spacing-2xs);
    font-size: var(--text-l);
  }

  .veil p {
    color: var(--color-call-muted);
  }

  .veil button {
    align-self: stretch;
    height: var(--size-button-m);
    margin-top: var(--spacing-xs);
    border-radius: var(--radius-pill);
    background: var(--color-accent);
    color: var(--color-on-accent);
    font: var(--weight-bold) var(--text-m) / var(--leading-none) var(--font-display);
  }

  .pip {
    position: absolute;
    top: var(--size-pip-top);
    right: var(--spacing-m);
    display: grid;
    place-items: center;
    width: var(--size-pip-width);
    height: var(--size-pip-height);
    overflow: hidden;
    border-radius: var(--radius-pip);
    border: 2px solid var(--color-call-pip);
    background: var(--color-call-glass);
    box-shadow: var(--glass-shadow);
    z-index: var(--layer-raised);
  }

  .preview {
    position: absolute;
    left: var(--spacing-l);
    right: var(--spacing-l);
    bottom: calc(var(--dock) + var(--spacing-l));
    text-align: center;
    color: var(--color-call-text);
  }
</style>
