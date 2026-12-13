// Corner radii. Nested shapes follow: inner = outer - gap (AGENTS.md §4.1).
export const radius = {
  xs: 6,
  s: 10,
  m: 16,
  l: 22,
  xl: 28,
  frame: 44,
  pill: 999,
} as const;

export const size = {
  touch: 44,
  chip: 44,
  button: 64,
  avatar: 38,
  iconS: 16,
  iconM: 20,
  iconL: 24,
} as const;
