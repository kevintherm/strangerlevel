<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import { call } from '$lib/call/call.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { glide } from '$lib/motion';

  // Floating glass prompt under GameBar when the partner asks for live voice.
</script>

<div class="ask" role="dialog" aria-label={i18n.t('gameVoiceAskTitle')} transition:glide={'down'}>
  <div class="head">
    <span class="ic"><Icon name="mic" size={18} /></span>
    <div>
      <b>{i18n.t('gameVoiceAskTitle')}</b>
      <p>{i18n.t('gameVoiceAskBody')}</p>
    </div>
  </div>
  <div class="btns">
    <button class="no" type="button" onclick={() => call.no()}>{i18n.t('gameNotNow')}</button>
    <button class="yes" type="button" onclick={() => void call.yesVoice()}>{i18n.t('gameVoiceAccept')}</button>
  </div>
</div>

<style>
  .ask {
    position: absolute;
    top: calc(var(--spacing-s) + var(--size-touch) + 2 * var(--layout-glass-pad) + var(--spacing-xs));
    left: var(--spacing-m);
    right: var(--spacing-m);
    z-index: var(--layer-overlay);
    padding: var(--spacing-s);
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    border-radius: var(--radius-card);
    background: var(--glass-fill);
    border: 1px solid var(--glass-border);
    box-shadow: inset 0 1px 0 var(--glass-edge), var(--glass-shadow);
    backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
    -webkit-backdrop-filter: blur(var(--glass-blur)) saturate(var(--glass-saturate));
  }

  .head {
    display: flex;
    align-items: center;
    gap: var(--spacing-s);
  }

  .ic {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-avatar);
    height: var(--size-avatar);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }

  b {
    display: block;
    font-size: var(--text-s);
    font-weight: var(--weight-bold);
  }

  p {
    font-size: var(--text-xs);
    color: var(--color-muted);
  }

  .btns {
    display: flex;
    gap: var(--spacing-xs);
  }

  button {
    flex: 1;
    height: var(--size-touch);
    border-radius: var(--radius-pill);
    font-size: var(--text-s);
    font-weight: var(--weight-bold);
  }

  .no { background: var(--color-fill); }
  .yes { background: var(--color-accent); color: var(--color-on-accent); }
</style>
