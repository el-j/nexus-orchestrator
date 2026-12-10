import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
import tailwindcss from '@tailwindcss/vite';
import { resolve } from 'path';

export default defineConfig(({ command }) => ({
  base: './',
  plugins: [vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': resolve(import.meta.dirname, './src'),
      // Narrow the desktop runtime to Call in the shipped bundle (see vite/wailsCalls.js).
      ...(command === 'build'
        ? { '@wailsio/runtime': resolve(import.meta.dirname, './vite/wailsCalls.js') }
        : {}),
    },
  },
  // Every component is a <script setup> one, so the runtime can drop Options API support
  // (Vue's documented tree-shaking flag). Adding an Options API component needs this removed.
  define: { __VUE_OPTIONS_API__: false },
  // Dev server: proxy /api and /.well-known to HTTP API on :63987, /mcp to MCP server on :63988
  server: {
    port: 63989,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:63987',
        changeOrigin: true,
      },
      '/mcp': {
        target: 'http://127.0.0.1:63988',
        changeOrigin: true,
      },
      '/.well-known': {
        target: 'http://127.0.0.1:63987',
        changeOrigin: true,
      },
    },
  },
  build: {
    outDir: '../build/frontend',
    emptyOutDir: true,
    // The desktop webview and every supported browser preload modules natively.
    modulePreload: { polyfill: false },
  },
}));
