export const font = {
  display: "'Familjen Grotesk Variable', system-ui, sans-serif",
  body: 'system-ui, -apple-system, "Segoe UI", Roboto, sans-serif',
} as const;

// Font sizes in px.
export const text = {
  xs: 12,
  s: 14,
  m: 16,
  l: 20,
  xl: 24,
  '2xl': 32,
  '3xl': 48,
  wordmark: 76,
} as const;

export const weight = {
  regular: 400,
  medium: 500,
  bold: 700,
} as const;

export const leading = {
  none: 1,
  tight: 1.15,
  normal: 1.45,
} as const;

export const tracking = {
  wordmark: '-0.04em',
  tight: '-0.01em',
  normal: '0',
  caps: '0.06em', // small uppercase labels
} as const;
