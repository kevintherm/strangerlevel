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
  maxWidth: 720, // the app's column: phones fill it, desktops get a wide one
  hero: 460, // the home staircase at its widest
  // Padding of glass panels: panel radius (32) minus a 44px pill's radius (22),
  // so the pills inside sit concentric (AGENTS.md §4.1). Sheets: 36 - 26.
  glassPad: 10,
  // Inside a voice note: its radius (radius.xl, 28) minus the play button's (22).
  voiceInset: 6,
} as const;
