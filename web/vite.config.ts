import { fileURLToPath } from 'node:url';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vite';
import { designTokens } from './design.plugin';
import { emojiData } from './emoji.plugin';

const server = 'http://localhost:8000';

export default defineConfig({
  plugins: [designTokens(), emojiData(), svelte()],
  resolve: {
    alias: {
      $design: fileURLToPath(new URL('./src/design/index.ts', import.meta.url)),
      $lib: fileURLToPath(new URL('./src/lib', import.meta.url)),
    },
  },
  // The Go server serves the built app from its public/ folder.
  build: {
    outDir: '../server/public',
    emptyOutDir: true,
    // Flags stay separate files, fetched only when shown, not inlined into the bundle.
    assetsInlineLimit: (file) => (file.includes('flag-icons') ? false : undefined),
  },
  server: {
    proxy: {
      '/ws': { target: server, ws: true },
      '/online': server,
      '/up': server,
    },
  },
});
