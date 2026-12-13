import { type Group, type Tokens, tokens, units } from './tokens';
import { light } from './tokens/theme';

const kebab = (s: string) => s.replace(/([a-z0-9])([A-Z])/g, '$1-$2').toLowerCase();

/** The CSS variable name for a token, e.g. cssVar('spacing', 'xl') === '--spacing-xl'. */
export function cssVar(group: Group, key: string): string {
  return `--${kebab(group)}-${kebab(key)}`;
}

function declarations(source: Partial<Record<Group, Record<string, unknown>>>, indent: string): string {
  const lines: string[] = [];
  for (const group of Object.keys(source) as Group[]) {
    const unit = units[group] ?? '';
    for (const [key, value] of Object.entries(source[group] ?? {})) {
      const css = typeof value === 'number' && unit ? `${value}${unit}` : String(value);
      lines.push(`${indent}${cssVar(group, key)}: ${css};`);
    }
  }
  return lines.join('\n');
}

/**
 * Every token as a `:root { ... }` block (dark), then the light overrides for
 * phones set to light mode. Used by the Vite plugin at build time.
 */
export function toCss(source: Tokens = tokens): string {
  return [
    `:root {\n${declarations(source, '  ')}\n}`,
    `@media (prefers-color-scheme: light) {\n  :root {\n${declarations(light, '    ')}\n  }\n}`,
    '',
  ].join('\n');
}
