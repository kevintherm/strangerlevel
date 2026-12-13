import { fileURLToPath } from 'node:url';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vite';
import { designTokens } from './design.plugin';

const server = 'http://localhost:8000';

export default defineConfig({
  plugins: [designTokens(), svelte()],
  resolve: {
    alias: {
      $design: fileURLToPath(new URL('./src/design/index.ts', import.meta.url)),
      $lib: fileURLToPath(new URL('./src/lib', import.meta.url)),
    },
  },
  // The Go server serves the built app from its public/ folder.
  build: { outDir: '../server/public', emptyOutDir: true },
  server: {
    proxy: {
      '/ws': { target: server, ws: true },
      '/online': server,
      '/up': server,
    },
  },
});
