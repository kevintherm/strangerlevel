// One scale for every gap, padding and margin. Pick a step; never a raw number.
export const spacing = {
  '2xs': 4,
  xs: 8,
  s: 12,
  m: 16,
  l: 24,
  xl: 32,
  '2xl': 48,
  '3xl': 64,
} as const;

// Named spacing from the layout rules (AGENTS.md §4).
export const layout = {
  // Inset of 44px pills inside the 44px-radius phone frame (concentric radii).
  gutter: 22,
  block: spacing.l,
  section: spacing.xl,
  maxWidth: 480,
} as const;
