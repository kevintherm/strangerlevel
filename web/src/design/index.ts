import { cssVar } from './css';
import { type Group, type Tokens, tokens } from './tokens';

export { tokens } from './tokens';
export { cssVar } from './css';

type Refs = { [G in Group]: { [K in keyof Tokens[G]]: string } };

function refs(): Refs {
  const out: Record<string, Record<string, string>> = {};
  for (const group of Object.keys(tokens) as Group[]) {
    out[group] = {};
    for (const key of Object.keys(tokens[group])) {
      out[group][key] = `var(${cssVar(group, key)})`;
    }
  }
  return out as Refs;
}

/**
 * Token references for TypeScript and inline styles: `v.spacing.xl` is
 * `var(--spacing-xl)`. Use `tokens` instead only when you need the raw
 * number, e.g. for SVG geometry.
 */
export const v = refs();
