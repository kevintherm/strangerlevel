<script lang="ts">
  import { i18n } from '$lib/i18n/i18n.svelte';

  // Square flags from flag-icons (MIT), one file per country, loaded by URL.
  const files = import.meta.glob<string>('/node_modules/flag-icons/flags/1x1/*.svg', {
    query: '?url',
    import: 'default',
    eager: true,
  });

  let { country }: { country: string } = $props();

  const src = $derived(files[`/node_modules/flag-icons/flags/1x1/${country.toLowerCase()}.svg`]);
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
