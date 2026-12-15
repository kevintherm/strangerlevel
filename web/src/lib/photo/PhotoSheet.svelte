<script lang="ts">
  import Sheet from '$lib/chat/Sheet.svelte';
  import Icon, { type IconName } from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { photo } from './photo.svelte';

  // Optional profile photo: symmetric (both must upload) and server-blurred
  // from Lv 1 to Lv 3, becoming sharp at Lv 4.
  let { onclose }: { onclose: () => void } = $props();

  let picker = $state<HTMLInputElement>();

  const points: readonly [IconName, Parameters<typeof i18n.t>[0], Parameters<typeof i18n.t>[0]][] = [
    ['personSaved', 'photoRule1', 'photoRule1Body'],
    ['eyeOff', 'photoRule2', 'photoRule2Body'],
    ['shield', 'photoRule3', 'photoRule3Body'],
  ];

  const steps = [
    { lv: 1, blur: '10px' },
    { lv: 2, blur: '6px' },
    { lv: 3, blur: '2.5px' },
    { lv: 4, blur: '0px' },
  ];

  async function picked(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (file) await photo.upload(file);
  }
</script>

<Sheet id="photo-title" title={i18n.t('photoTitle')} {onclose}>
  {#snippet text()}
    <p>{i18n.t('photoSub')}</p>
  {/snippet}

  <div class="preview" aria-label={i18n.t('photoStages')}>
    {#each steps as s (s.lv)}
      <div class="stage">
        <span class="circle" class:sharp={s.lv === 4}>
          {#if photo.has}
            <img src={photo.meUrl()} alt="" style:filter={s.lv < 4 ? `blur(${s.blur})` : undefined} />
          {:else}
            <span class="placeholder" style:filter={s.lv < 4 ? `blur(${s.blur})` : undefined}>
              <Icon name="person" />
            </span>
          {/if}
        </span>
        <span class="lv">Lv {s.lv}</span>
      </div>
    {/each}
  </div>

  <ul>
    {#each points as [icon, title, sub] (title)}
      <li>
        <span class="badge"><Icon name={icon} /></span>
        <div>
          <strong>{i18n.t(title)}</strong>
          <span>{i18n.t(sub)}</span>
        </div>
      </li>
    {/each}
  </ul>

  {#if photo.error}
    <p class="err" role="alert">{i18n.t(photo.error === 'large' ? 'photoErrLarge' : 'photoErrInvalid')}</p>
  {/if}

  <input bind:this={picker} class="hidden" type="file" accept="image/jpeg,image/png" onchange={picked} />
  <button class="primary" type="button" disabled={photo.busy} onclick={() => picker?.click()}>
    {i18n.t(photo.has ? 'photoChange' : 'photoPick')}
  </button>
  {#if photo.has}
    <button class="quiet danger" type="button" disabled={photo.busy} onclick={() => void photo.remove()}>
      {i18n.t('photoRemove')}
    </button>
  {/if}
  <button class="quiet" type="button" onclick={onclose}>{i18n.t('plusClose')}</button>
</Sheet>

<style>
  .preview {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: var(--spacing-xs);
    padding: var(--spacing-s);
    border-radius: var(--radius-l);
    background: var(--color-fill);
  }

  .stage { display: flex; flex-direction: column; align-items: center; gap: var(--spacing-2xs); }

  .circle {
    width: var(--size-avatar-l);
    height: var(--size-avatar-l);
    border-radius: var(--radius-pill);
    overflow: hidden;
    display: grid;
    place-items: center;
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
    border: 1.5px solid var(--color-border);
  }

  .circle.sharp { border-color: var(--color-accent); }
  .circle img { width: 100%; height: 100%; object-fit: cover; transform: scale(1.12); }
  .placeholder { display: grid; place-items: center; width: 100%; height: 100%; }
  .lv { font-size: var(--text-xs); font-weight: var(--weight-bold); color: var(--color-muted); }

  ul { list-style: none; display: flex; flex-direction: column; gap: var(--spacing-s); margin: var(--spacing-xs) 0; }
  li { display: flex; align-items: flex-start; gap: var(--spacing-s); }
  li > div { display: flex; flex-direction: column; gap: 2px; }
  strong { font-size: var(--text-s); font-weight: var(--weight-bold); }
  li span:not(.badge) { color: var(--color-muted); font-size: var(--text-xs); }

  .badge {
    display: grid;
    place-items: center;
    flex-shrink: 0;
    width: var(--size-avatar);
    height: var(--size-avatar);
    border-radius: var(--radius-pill);
    background: var(--color-accent-soft);
    color: var(--color-accent-text);
  }

  .err { color: var(--color-danger); font-size: var(--text-s); }
  .danger { color: var(--color-danger); }
  button:disabled { opacity: 0.5; }
  .hidden { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
</style>
