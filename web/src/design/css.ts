import { type Group, type Tokens, tokens, units } from './tokens';

const kebab = (s: string) => s.replace(/([a-z0-9])([A-Z])/g, '$1-$2').toLowerCase();

/** The CSS variable name for a token, e.g. cssVar('spacing', 'xl') === '--spacing-xl'. */
export function cssVar(group: Group, key: string): string {
  return `--${kebab(group)}-${kebab(key)}`;
}

/** Every token as a `:root { ... }` block. Used by the Vite plugin at build time. */
export function toCss(source: Tokens = tokens): string {
  const lines: string[] = [];
  for (const group of Object.keys(source) as Group[]) {
    const unit = units[group] ?? '';
    for (const [key, value] of Object.entries(source[group])) {
      const css = typeof value === 'number' && unit ? `${value}${unit}` : String(value);
      lines.push(`  ${cssVar(group, key)}: ${css};`);
    }
  }
  return `:root {\n${lines.join('\n')}\n}\n`;
}
