import type { Plugin } from 'vite';
import { toCss } from './src/design/css';

const id = 'virtual:design-tokens.css';
const resolved = `\0${id}`;

/** Serves every design token as CSS variables, generated from src/design/tokens. */
export function designTokens(): Plugin {
  return {
    name: 'design-tokens',
    resolveId: (source) => (source === id ? resolved : undefined),
    load: (source) => (source === resolved ? toCss() : undefined),
    handleHotUpdate({ file, server }) {
      if (!file.includes('/src/design/tokens/')) return;
      const mod = server.moduleGraph.getModuleById(resolved);
      if (mod) server.moduleGraph.invalidateModule(mod);
      server.ws.send({ type: 'full-reload' });
    },
  };
}
