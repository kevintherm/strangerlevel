<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';
  import { flagUrl } from './flags';

  let { country }: { country: string } = $props();

  const src = $derived(flagUrl(country));
  const name = $derived.by(() => {
    try {
      return new Intl.DisplayNames([i18n.lang], { type: 'region' }).of(country) ?? country;
    } catch {
      return country;
    }
  });
</script>

{#if src}
  <img {src} alt={name} title={name} />
{/if}

<style>
  img {
    display: block;
    width: 100%;
    height: 100%;
    border-radius: var(--radius-pill);
    object-fit: cover;
  }
</style>
