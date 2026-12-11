#!/usr/bin/env node
// Fails when a TypeScript export is named nowhere else in its package: not in another source file, not in
// a test, and not used again inside its own file. Such an export is dead code that only widens the surface.
// (An export that only tests use, or that its own file uses, is allowed.)
//
// Usage: node scripts/check-ts-unused-exports.mjs [root...]
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';

const args = process.argv.slice(2);
const repo = new URL('..', import.meta.url).pathname;
const roots = (
  args.length > 0 ? args : ['frontend/src', 'docs/src', 'vscode-extension/src', 'github-action/src']
).map((r) => join(repo, r));
const skipDir = new Set(['node_modules', 'dist', 'build', 'coverage', 'wailsjs']);

/** Every .ts and .vue file under dir, except declaration files. */
function files(dir) {
  const out = [];
  for (const name of readdirSync(dir)) {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) {
      if (!skipDir.has(name)) out.push(...files(path));
    } else if (/\.(ts|vue)$/.test(name) && !name.endsWith('.d.ts')) {
      out.push(path);
    }
  }
  return out;
}

/** The names a file exports. */
function exported(text) {
  const names = [
    ...text.matchAll(/^export (?:async )?(?:function|const|let|class|interface|type|enum) (\w+)/gm),
  ].map((m) => m[1]);
  for (const m of text.matchAll(/^export \{([^}]*)\}/gm)) {
    names.push(...[...m[1].matchAll(/(?:\bas\s+)?(\w+)\s*(?:,|$)/g)].map((x) => x[1]));
  }
  return names;
}

const found = [];
for (const root of roots) {
  const all = new Map(files(root).map((f) => [f, readFileSync(f, 'utf8')]));
  const isTest = (f) => /\.(spec|test)\.ts$|[\\/]test[\\/]|[\\/]e2e[\\/]|__tests__/.test(f);
  for (const [file, text] of all) {
    if (isTest(file)) continue;
    for (const name of new Set(exported(text))) {
      const word = new RegExp(`\\b${name}\\b`, 'g');
      const inOwn = (text.match(word) ?? []).length;
      const elsewhere = [...all].some(
        ([f, t]) => f !== file && word.test(t) && ((word.lastIndex = 0), true),
      );
      if (inOwn <= 1 && !elsewhere)
        found.push(`${relative(repo, file)}: ${name} is exported and never used`);
    }
  }
}

if (found.length > 0) {
  console.error(found.join('\n'));
  process.exit(1);
}
console.log('every export is used somewhere');
