<script lang="ts">
  import Icon, { type IconName } from '$lib/components/Icon.svelte';
  import Sheet from './Sheet.svelte';

  // A sheet that explains something in a few points, then one main action.
  // href makes the main action a link (signing in leaves for Google).
  let {
    id,
    title,
    points,
    main,
    onmain,
    href,
    cancel,
    onclose,
  }: {
    id: string;
    title: string;
    points: [IconName, string][];
    main: string;
    onmain?: () => void;
    href?: string;
    cancel?: string;
    onclose: () => void;
  } = $props();
</script>

<Sheet {id} {title} {onclose}>
  {#snippet text()}
    <ul>
      {#each points as [icon, line] (line)}
        <li><Icon name={icon} />{line}</li>
      {/each}
    </ul>
  {/snippet}
  {#if href}
    <a class="primary" {href}>{main}</a>
  {:else}
    <button class="primary" type="button" onclick={onmain ?? onclose}>{main}</button>
  {/if}
  {#if cancel}<button class="plain" type="button" onclick={onclose}>{cancel}</button>{/if}
</Sheet>

<style>
  ul {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-s);
    margin: var(--spacing-m) 0 var(--spacing-xs);
    padding: 0;
    list-style: none;
  }

  li {
    display: flex;
    align-items: flex-start;
    gap: var(--spacing-s);
  }

  li :global(svg) {
    flex-shrink: 0;
    color: var(--color-accent-text);
  }

  a.primary {
    display: grid;
    place-items: center;
    text-decoration: none;
  }
</style>
