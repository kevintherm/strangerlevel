<script lang="ts" module>
  // Inline stroke icons (AGENTS.md §4: no emoji). Paths use a 24-unit grid.
  export const paths = {
    close: 'M6 6l12 12M18 6L6 18',
    person: 'M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM4 21a8 8 0 0 1 16 0',
    send: 'M12 19V5M6 11l6-6 6 6',
    mic: 'M9 6a3 3 0 0 1 6 0v5a3 3 0 0 1-6 0zM5 11a7 7 0 0 0 14 0M12 18v3',
    game: 'M7 8h10a5 5 0 0 1 5 5v1a3 3 0 0 1-5.2 2L15 14H9l-1.8 2A3 3 0 0 1 2 14v-1a5 5 0 0 1 5-5zM7.5 10.5v4M5.5 12.5h4M15.5 12h.01M18 13.5h.01',
    video: 'M3 7h12v10H3zM15 11l6-3v8l-6-3',
    heart: 'M12 20s-7-4.5-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.5-7 10-7 10z',
    retry: 'M4 12a8 8 0 1 0 2.3-5.7M4 4v4h4',
    block: 'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM5.6 5.6l12.8 12.8',
    flag: 'M5 21V4h12l-2 4 2 4H5',
    check: 'M5 12.5l4.5 4.5L19 7.5',
    trash: 'M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6',
    reply: 'M9 14L4 9l5-5M4 9h10a6 6 0 0 1 6 6v4',
    shuffle: 'M16 3h5v5M4 20L21 3M21 16v5h-5M15 15l6 6M4 4l5 5',
    lock: 'M7 11h10a1 1 0 0 1 1 1v8a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1v-8a1 1 0 0 1 1-1zM8 11V7a4 4 0 0 1 8 0v4',
    unlock: 'M7 11h10a1 1 0 0 1 1 1v8a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1v-8a1 1 0 0 1 1-1zM8 11V7a4 4 0 0 1 7.5-2',
    server: 'M4 6a8 3 0 1 0 16 0a8 3 0 1 0-16 0M4 6v12c0 1.7 3.6 3 8 3s8-1.3 8-3V6M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3',
    back: 'M15 5l-7 7 7 7',
    personAdd: 'M5 8a4 4 0 1 0 8 0a4 4 0 1 0-8 0M2 21a7 7 0 0 1 14 0M19 8v6M16 11h6',
    personWait: 'M5 8a4 4 0 1 0 8 0a4 4 0 1 0-8 0M2 21a7 7 0 0 1 14 0M19 9v3l2 1',
    personSaved: 'M5 8a4 4 0 1 0 8 0a4 4 0 1 0-8 0M2 21a7 7 0 0 1 14 0M16 11l2 2 4-4',
    contacts: 'M5.5 8a3.5 3.5 0 1 0 7 0a3.5 3.5 0 1 0-7 0M2.5 20a6.5 6.5 0 0 1 13 0M14.5 9a2.5 2.5 0 1 0 5 0a2.5 2.5 0 1 0-5 0M17 14a5 5 0 0 1 4.5 5',
    chat: 'M21 12a8 8 0 0 1-11.6 7.1L4 20l1-4.6A8 8 0 1 1 21 12z',
    bars: 'M4 20V10M10 20V4M16 20v-7M22 20H2',
    search: 'M11 4a7 7 0 1 0 0 14a7 7 0 1 0 0-14zM20 20l-4-4',
    pencil: 'M4 20h4L19 9l-4-4L4 16zM13 7l4 4',
    phone: 'M9 2h6a3 3 0 0 1 3 3v14a3 3 0 0 1-3 3H9a3 3 0 0 1-3-3V5a3 3 0 0 1 3-3zM11 18h2',
    mask: 'M12 3l8 3v6c0 4.5-3.4 8-8 9-4.6-1-8-4.5-8-9V6z',
    brush: 'M18 3l3 3-9 9-4 1 1-4zM7 17c-2 0-3 1.5-3 4 2.5 0 4-1 4-3',
    same: 'M21 12a8 8 0 0 1-11.6 7.1L4 20l1-4.6A8 8 0 1 1 21 12zM10 9.5a2.2 2.2 0 1 1 3 2c-.6.3-1 .8-1 1.5M12 15.5v.01',
    thisor: 'M12 21v-8M12 13L6 7M12 13l6-6M6 7v4M6 7h4M18 7v4M18 7h-4',
    truths: 'M3 6h11M3 12h11M3 18h11M17 5.5l1.5 1.5 3-3M17 11.5l1.5 1.5 3-3M17.5 16.5l4 4M21.5 16.5l-4 4',
    chain: 'M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1',
    trophy: 'M8 21h8M12 17v4M7 4h10v5a5 5 0 0 1-10 0zM7 6H4v1a3 3 0 0 0 3 3M17 6h3v1a3 3 0 0 1-3 3',
    down: 'M6 9l6 6 6-6',
    timer: 'M12 5a8 8 0 1 0 0 16 8 8 0 0 0 0-16zM12 9v4l2.5 2M10 2h4',
    undo: 'M9 14L4 9l5-5M4 9h10a6 6 0 0 1 0 12h-3',
    videoOff: 'M3 7h9M15 11l6-3v8l-6-3M3 7v10h12v-2M3 3l18 18',
    micOff: 'M9 6a3 3 0 0 1 6 0v5M5 11a7 7 0 0 0 11 5.7M12 18v3M3 3l18 18',
    flip: 'M4 10a8 8 0 0 1 14.3-3.8L20 8M20 4v4h-4M20 14a8 8 0 0 1-14.3 3.8L4 16M4 20v-4h4',
    hangUp: 'M3.5 14.5c4.7-4.4 12.3-4.4 17 0l-2 2.5-3.5-1.3v-2.4a11 11 0 0 0-6 0v2.4L5.5 17z',
    eyeOff: 'M3 3l18 18M10.6 6.1A9.8 9.8 0 0 1 12 6c5.5 0 9 6 9 6a16 16 0 0 1-2.7 3.4M6.6 6.6C4.3 8.1 3 12 3 12s3.5 6 9 6a9 9 0 0 0 4.4-1.1M9.9 9.9a3 3 0 0 0 4.2 4.2',
    camera: 'M4 8h3l2-3h6l2 3h3v11H4zM12 16.5a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7z',
    shield: 'M12 3l8 3v6c0 4.5-3.4 8.2-8 9-4.6-.8-8-4.5-8-9V6zM9 12l2 2 4-4',
    one: 'M10 8l2-1.5V17',
    two: 'M9 9a3 3 0 0 1 6 0c0 2.5-6 4.5-6 8h6',
    three: 'M9 7h6l-3.5 4a3 3 0 1 1-2.5 5',
    star: 'M12 3l2.7 5.6 6.1.9-4.4 4.3 1 6.1L12 17l-5.4 2.9 1-6.1-4.4-4.3 6.1-.9z',
    rate: 'M4 20V10M10 20V4M16 20v-7M22 20H2',
    quiz: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM9.5 9a2.5 2.5 0 1 1 3.5 2.3c-.7.4-1 1-1 1.7v.5M12 17h.01',
    four: 'M4 4h16v16H4zM8.5 8.5h.01M12 8.5h.01M15.5 8.5h.01M8.5 12h.01M12 12h.01M15.5 12h.01M8.5 15.5h.01M12 15.5h.01M15.5 15.5h.01',
    arrowDown: 'M12 4v14M6 12l6 6 6-6',
    book: 'M4 5.5A2.5 2.5 0 0 1 6.5 3H20v18H6.5A2.5 2.5 0 0 1 4 18.5zM4 18.5A2.5 2.5 0 0 1 6.5 16H20',
    wordle: 'M4 5h6v6H4zM14 5h6v6h-6zM4 13h6v6H4zM14 13h6v6h-6z',
    backspace: 'M21 6H9l-6 6 6 6h12zM12 9l6 6M18 9l-6 6',
    minus: 'M6 12h12',
    forward: 'M5 12h14M13 6l6 6-6 6',
    plus: 'M12 5v14M5 12h14',
    up: 'M6 15l6-6 6 6',
  } as const;

  export type IconName = keyof typeof paths | 'more' | 'play' | 'pause';
</script>

<script lang="ts">
  import { tokens } from '$design';

  let { name, size = tokens.size.iconM }: { name: IconName; size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true">
  {#if name === 'play'}
    <path d="M8 5.5v13l10.5-6.5z" fill="currentColor" />
  {:else if name === 'pause'}
    <g fill="currentColor">
      <rect x="6" y="5" width="4.5" height="14" rx="1.2" />
      <rect x="13.5" y="5" width="4.5" height="14" rx="1.2" />
    </g>
  {:else if name === 'more'}
    <g fill="currentColor">
      <circle cx="5" cy="12" r="1.8" />
      <circle cx="12" cy="12" r="1.8" />
      <circle cx="19" cy="12" r="1.8" />
    </g>
  {:else}
    <path d={paths[name]} fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" />
  {/if}
</svg>

<style>
  svg {
    flex-shrink: 0;
  }
</style>
