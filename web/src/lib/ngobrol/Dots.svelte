<script lang="ts">
  // Three dots that pulse while waiting for the other person.
</script>

<span class="dots" aria-hidden="true"><i></i><i></i><i></i></span>

<style>
  .dots {
    display: flex;
    gap: var(--spacing-2xs);
  }

  i {
    width: var(--spacing-2xs);
    height: var(--spacing-2xs);
    border-radius: var(--radius-pill);
    background: currentColor;
    animation: pulse var(--duration-beat) var(--easing-standard) infinite;
  }

  i:nth-child(2) {
    animation-delay: calc(var(--duration-beat) / 5);
  }

  i:nth-child(3) {
    animation-delay: calc(var(--duration-beat) * 2 / 5);
  }

  @keyframes pulse {
    50% {
      opacity: 0.3;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    i {
      animation: none;
    }
  }
</style>
