<script lang="ts">
  import { tokens } from '$design';
  import Icon from '$lib/components/Icon.svelte';

  // Your own messages swipe left, so their arrow grows on the right.
  let { mine = false }: { mine?: boolean } = $props();
</script>

<!-- Beside a message being swiped: grows with the swipe (--pull), fills in once letting go replies (data-armed). -->
<span class="arrow" class:mine aria-hidden="true"><Icon name="reply" size={tokens.size.iconS} /></span>

<style>
  .arrow {
    position: absolute;
    top: 50%;
    right: calc(100% + var(--spacing-s));
    width: var(--size-reply-icon);
    height: var(--size-reply-icon);
    display: grid;
    place-items: center;
    border-radius: var(--radius-pill);
    background: var(--color-fill);
    color: var(--color-accent-text);
    opacity: var(--pull, 0);
    transform: translateY(-50%) scale(calc(0.5 + var(--pull, 0) / 2));
    transition: background var(--duration-fast) var(--easing-standard);
    pointer-events: none;
  }

  .arrow.mine {
    right: auto;
    left: calc(100% + var(--spacing-s));
  }

  :global([data-armed]) > .arrow {
    background: var(--color-accent);
    color: var(--color-on-accent);
  }
</style>
