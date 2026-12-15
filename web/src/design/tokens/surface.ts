// Liquid Glass, for floating UI only (top chips, bars, sheets). Thick enough
// to read: ~78% fill, strong blur, bright edge (AGENTS.md §3).
export const glass = {
  fill: 'rgba(30, 44, 45, 0.78)',
  edge: 'rgba(255, 255, 255, 0.12)', // bright top edge
  border: 'rgba(255, 255, 255, 0.12)',
  blur: '24px',
  glow: '70px', // softens the aqua light in the home's corner
  veil: '28px', // the blur over their video until you choose to see it
  saturate: '1.8',
  shadow: '0 8px 24px rgba(0, 0, 0, 0.24)', // lifts glass that floats over content, like the reaction picker
} as const;

export const layer = {
  base: 0,
  raised: 10,
  sticky: 100,
  overlay: 1000,
  toast: 2000,
} as const;
