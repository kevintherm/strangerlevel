import { color } from './color';
import { duration, easing } from './motion';
import { radius, size } from './shape';
import { layout, spacing } from './spacing';
import { glass, layer } from './surface';
import { font, leading, text, tracking, weight } from './type';

// The single source of truth for every design value. CSS gets them as
// variables (--spacing-xl), TypeScript as references (v.spacing.xl).
export const tokens = {
  color,
  spacing,
  layout,
  radius,
  size,
  font,
  text,
  weight,
  leading,
  tracking,
  duration,
  easing,
  glass,
  layer,
} as const;

export type Tokens = typeof tokens;
export type Group = keyof Tokens;

// Units for numeric groups; groups not listed are unitless or already strings.
export const units: Partial<Record<Group, string>> = {
  spacing: 'px',
  layout: 'px',
  radius: 'px',
  size: 'px',
  text: 'px',
  duration: 'ms',
};
