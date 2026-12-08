import { defineConfig } from 'vitest/config';
import vue from '@vitejs/plugin-vue';
import { resolve } from 'path';
import { markdownPages } from './build-tools/markdownPages.ts';

export default defineConfig({
  plugins: [markdownPages(), vue()],
  resolve: { alias: { '@': resolve(import.meta.dirname, './src') } },
  test: {
    // Cold module transforms on a busy machine or CI runner can pass 5 s; a slow test is not a failing one.
    testTimeout: 20000,
    environment: 'jsdom',
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.spec.ts', 'build-tools/**/*.spec.ts'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'lcov'],
      include: ['src/**/*.{ts,vue}', 'build-tools/**/*.ts'],
      exclude: ['src/**/*.spec.ts', 'build-tools/**/*.spec.ts', 'src/**/*.d.ts', 'src/test/**'],
      thresholds: { statements: 100, lines: 100, functions: 100, branches: 100 },
    },
  },
});
