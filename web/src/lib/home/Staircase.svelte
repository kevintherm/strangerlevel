<script lang="ts">
  import { tokens } from '$design';
  import { flagUrl } from '$lib/components/flags';
  import { paths } from '$lib/components/Icon.svelte';
  import { i18n } from '$lib/i18n/i18n.svelte';

  // The hero: four rising steps, one per level, with what each unlocks. You
  // and the stranger stand on the first; a dotted rope climbs to a heart.
  // Geometry is in the SVG's own units (AGENTS.md §3, "Hero visual").
  let { country = '' }: { country?: string } = $props();

  const steps = [
    { icon: paths.chat, y: 108 },
    { icon: paths.mic, y: 82 },
    { icon: paths.game, y: 56 },
    { icon: paths.video, y: 30 },
  ];
  // The stranger could be from anywhere: their flag changes every beat.
  const anywhere = ['jp', 'bd', 'id', 'ua', 'pl', 'de', 'nl', 'ee', 'fr', 'it', 'ie', 'ng', 'br', 'kr', 'my', 'ph', 'us', 'in', 'th', 'sg'];
  let at = $state(0);
  $effect(() => {
    const timer = setInterval(() => {
      at = (at + 1 + Math.floor(Math.random() * (anywhere.length - 1))) % anywhere.length;
    }, tokens.duration.flagCycle);
    return () => clearInterval(timer);
  });
</script>

<svg viewBox="-2 0 354 176" role="img" aria-label={i18n.t('heroLabel')}>
  <defs>
    <clipPath id="flag-you"><circle cx="36" cy="98" r="7.75" /></clipPath>
    <clipPath id="flag-them"><circle cx="78" cy="98" r="7.75" /></clipPath>
  </defs>
  <path class="rope march" d="M94 66 Q 180 -2 276 14" />
  <path class="rope nudge" d="M265 7 L277 14 L265 21" />
  <path class="heart" d="M308.5 11 c-3-5-11-4-11 2 c0 5 7 9 11 12 c4-3 11-7 11-12 c0-6-8-7-11-2z" />

  {#each steps as s, i (i)}
    {@const x = i * 89}
    <rect class="step" class:on={i === 0} {x} y={s.y} width="83" height={174 - s.y} rx="16" />
    <path class="icon" class:on={i === 0} d={s.icon} transform="translate({x + 31.5} {s.y + 12}) scale(0.833)" />
    <text class:on={i === 0} x={x + 41.5} y={s.y + 50}>Lv {i + 1}</text>
  {/each}

  <circle class="you" cx="22" cy="84" r="19" />
  <path class="icon on" d={paths.person} transform="translate(12 74) scale(0.833)" />
  <circle class="them" cx="64" cy="84" r="19" />
  <text class="ask" x="64" y="91">?</text>

  {#each [{ cx: 36, id: 'you', code: country }, { cx: 78, id: 'them', code: anywhere[at] }] as f (f.id)}
    {@const src = f.code && flagUrl(f.code)}
    {#if src}
      <circle class="ring" cx={f.cx} cy="98" r="9.5" />
      <image href={src} x={f.cx - 7.75} y="90.25" width="15.5" height="15.5" clip-path="url(#flag-{f.id})" preserveAspectRatio="xMidYMid slice" />
    {/if}
  {/each}
</svg>

<style>
  svg {
    display: block;
    width: 100%;
    max-width: var(--layout-hero);
    overflow: visible;
  }

  .rope {
    fill: none;
    stroke: var(--color-rope);
    stroke-width: 2.5;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .march {
    stroke-dasharray: 2 7;
    animation: march var(--duration-march) linear infinite;
  }

  .nudge {
    animation: nudge var(--duration-nudge) ease-in-out infinite;
  }

  .heart,
  .you,
  .step.on {
    fill: var(--color-accent);
  }

  .step,
  .them {
    fill: var(--color-surface2);
    stroke: var(--color-border);
    stroke-width: 1.5;
  }

  .step.on {
    stroke: none;
  }

  .you,
  .ring {
    stroke: var(--color-bg);
    stroke-width: 3;
  }

  .ring {
    fill: var(--color-bg);
  }

  .icon {
    fill: none;
    stroke: var(--color-muted);
    stroke-width: 2.2;
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .icon.on {
    stroke: var(--color-on-accent);
  }

  text {
    fill: var(--color-muted);
    font: var(--weight-bold) var(--text-xs) var(--font-display);
    text-anchor: middle;
  }

  text.on {
    fill: var(--color-on-accent);
  }

  .ask {
    font-size: var(--text-l);
  }

  @keyframes march {
    to {
      stroke-dashoffset: -9;
    }
  }

  @keyframes nudge {
    50% {
      transform: translate(4px, -1px);
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .march,
    .nudge {
      animation: none;
    }
  }
</style>
