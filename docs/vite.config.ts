import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';
import tailwindcss from '@tailwindcss/vite';
import { resolve } from 'path';
import type {} from 'vite-ssg';
import { markdownPages } from './build-tools/markdownPages.ts'; // augments vite.UserConfig with ssgOptions

export default defineConfig({
  base: process.env.VITE_BASE_PATH ?? '/nexus-orchestrator/',
  plugins: [markdownPages(), vue(), tailwindcss()],
  resolve: {
    alias: {
      '@': resolve(import.meta.dirname, './src'),
    },
  },
  ssgOptions: {
    // Produce route-name/index.html instead of route-name.html so that
    // GitHub Pages resolves /downloads/ → downloads/index.html without any
    // server-side rewrite rules.
    dirStyle: 'nested',
  },
  build: {
    outDir: '../build/docs',
    emptyOutDir: true,
  },
});
