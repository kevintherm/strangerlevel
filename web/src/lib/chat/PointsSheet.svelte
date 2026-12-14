<script lang="ts">
  import Icon, { type IconName } from '$lib/components/Icon.svelte';
  import Sheet from './Sheet.svelte';

  // A sheet that explains something in a few points, then one main action.
  // href makes the main action a link (signing in leaves for Google). A
  // point may have a second, quieter line.
  let {
    id,
    title,
    body,
    points,
    main,
    onmain,
    href,
    cancel,
    oncancel,
    onclose,
  }: {
    id: string;
    title: string;
    body?: string;
    points: [IconName, string, string?][];
    main: string;
    onmain?: () => void;
    href?: string;
    cancel?: string;
    oncancel?: () => void;
    onclose: () => void;
  } = $props();
</script>

<Sheet {id} {title} {onclose}>
  {#snippet text()}
    {#if body}<p>{body}</p>{/if}
    <ul>
      {#each points as [icon, line, more] (line)}
        <li>
          <Icon name={icon} />
          {#if more}<span class="two"><span>{line}</span><span class="more">{more}</span></span>{:else}{line}{/if}
        </li>
      {/each}
    </ul>
  {/snippet}
  {#if href}
    <a class="primary" {href}>{main}</a>
  {:else}
    <button class="primary" type="button" onclick={onmain ?? onclose}>{main}</button>
  {/if}
  {#if cancel}<button class="plain" type="button" onclick={oncancel ?? onclose}>{cancel}</button>{/if}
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

  .two {
    display: flex;
    flex-direction: column;
  }

  .two > span:first-child {
    font-weight: var(--weight-bold);
  }

  .more {
    color: var(--color-muted);
    font-size: var(--text-s);
  }

  a.primary {
    display: grid;
    place-items: center;
    text-decoration: none;
  }
</style>
