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
  // The admin dashboard, on a computer first.
  adminNav: 232, // the side menu
  adminWide: 1040, // the page's content at most
  adminList: 480, // a list next to its detail; below both, they stack
  adminSide: 380, // the detail beside a list
  adminTile: 200, // a number tile, at least
  adminHalf: 340, // a half-width card, at least
  adminNarrow: 760, // below this the side menu becomes a row on top
  chart: 200, // the chats-per-day bars
  chartAxis: 48, // room for the chart's numbers on the left, and for a percentage
  adminLabel: 144, // a row's label beside its bar
} as const;
