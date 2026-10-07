import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// One build, three entries. Nothing is inlined (no data: URIs, no modulepreload polyfill),
// so every surface can run under a policy that forbids inline script and style.
export default defineConfig({
  root: '.',
  base: '/',
  publicDir: 'public',
  plugins: [svelte()],
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    assetsInlineLimit: 0,
    modulePreload: { polyfill: false },
    sourcemap: false,
    license: { fileName: 'licences/bundled.md' },
    rolldownOptions: {
      input: {
        app: 'app/index.html',
        embed: 'embed/index.html',
        console: 'console/index.html',
      },
    },
  },
});
