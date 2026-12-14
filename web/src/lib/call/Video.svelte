<script lang="ts">
  // A camera's picture. Your own is mirrored and silent; theirs plays its sound.
  let {
    stream,
    mine = false,
    veiled = false,
    label,
  }: { stream: MediaStream | null; mine?: boolean; veiled?: boolean; label?: string } = $props();

  function play(el: HTMLVideoElement) {
    el.srcObject = stream;
    el.play().catch(() => {
      // Sound before a tap is blocked; "Liat videonya" plays it again.
    });
  }
</script>

{#key stream}
  <!-- svelte-ignore a11y_media_has_caption: a live call has no captions -->
  <video
    class:mine
    class:veiled
    autoplay
    playsinline
    muted={mine}
    aria-label={label}
    aria-hidden={label ? undefined : 'true'}
    {@attach (el) => {
      void veiled;
      play(el);
    }}
  ></video>
{/key}

<style>
  video {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
    background: var(--color-call-bg);
    transition: filter var(--duration-slow) var(--easing-standard), transform var(--duration-slow) var(--easing-standard);
  }

  .mine {
    transform: scaleX(-1);
  }

  /* Blurred and a little larger, so the blur's soft edge stays off screen. */
  .veiled {
    filter: blur(var(--glass-veil)) saturate(0.8);
    transform: scale(1.15);
  }
</style>
