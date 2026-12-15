<script lang="ts">
  import AnalyticsSheet from './AnalyticsSheet.svelte';
  import ConsentBanner from './ConsentBanner.svelte';
  import { consent } from './consent.svelte';

  // Home's analytics: the Privasi sheet, or the banner until this phone
  // answers. Both stay away while another sheet (18+, ban) is open.
  let { hidden }: { hidden: boolean } = $props();
</script>

{#if hidden}
  <!-- another sheet is up -->
{:else if consent.sheet}
  <div class="layer">
    <AnalyticsSheet onclose={() => (consent.sheet = false)} />
  </div>
{:else if consent.asking}
  <div class="layer banner">
    <ConsentBanner bind:height={consent.room} />
  </div>
{/if}

<style>
  .layer {
    position: fixed;
    inset: 0;
    max-width: var(--layout-max-width);
    margin: 0 auto;
    z-index: var(--layer-overlay);
  }

  /* The banner leaves home usable: only the banner itself takes taps. */
  .banner {
    pointer-events: none;
  }

  .banner > :global(*) {
    pointer-events: auto;
  }
</style>
