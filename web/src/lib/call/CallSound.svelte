<script lang="ts">
  import { call } from './call.svelte';

  // Their voice while the call screen is put away and the chat shows.
  function play(el: HTMLAudioElement) {
    el.srcObject = call.remote;
    el.play().catch(() => {
      // Blocked until a tap; "Balik" brings the call back.
    });
  }
</script>

{#key call.remote}
  <audio autoplay {@attach play}></audio>
{/key}
