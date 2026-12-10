#!/usr/bin/env node
// Fails when the same run of lines appears twice in the hand-written TypeScript and Vue sources, so a
// copied block is extracted into one helper instead (the Go side has the dupl linter).
//
// Usage: node scripts/check-ts-duplicates.mjs [minLines=12] [root...]
// A run counts when it has at least minLines meaningful lines in a row; blank lines, comments and lines
// that only close a block are ignored, and indentation does not matter. Specs, tests, type declarations,
// generated bindings and dependencies are not scanned. Each root is a separate package, so a block shared by
// two packages (they do not share a library) is not a duplicate; one repeated inside a package is.
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';

const args = process.argv.slice(2);
const minLines = /^\d+$/.test(args[0] ?? '') ? Number(args.shift()) : 12;
const repo = new URL('..', import.meta.url).pathname;
const roots = (
  args.length > 0 ? args : ['frontend/src', 'docs/src', 'vscode-extension/src', 'github-action/src']
).map((r) => join(repo, r));

const skipDir = new Set(['node_modules', 'dist', 'build', 'coverage', 'wailsjs', 'test']);
const skipFile = /\.(spec|test)\.ts$|\.d\.ts$/;

/** Every scanned source file under dir. */
function files(dir) {
  const out = [];
  for (const name of readdirSync(dir)) {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) {
      if (!skipDir.has(name)) out.push(...files(path));
    } else if (/\.(ts|vue)$/.test(name) && !skipFile.test(name)) {
      out.push(path);
    }
  }
  return out;
}

/** The meaningful lines of a file with their line numbers. */
function meaningful(path) {
  const lines = [];
  readFileSync(path, 'utf8')
    .split('\n')
    .forEach((raw, i) => {
      const text = raw.trim().replace(/\s+/g, ' ');
      if (
        text === '' ||
        /^(\/\/|\/\*|\*|<!--|-->)/.test(text) ||
        /^[)\]}>;,]+$/.test(text) ||
        text === '});'
      )
        return;
      lines.push({ text, no: i + 1 });
    });
  return lines;
}

const found = [];
for (const root of roots) {
  const seen = new Map(); // window text -> first place it was seen in this package
  for (const path of files(root)) {
    const lines = meaningful(path);
    let runStart = -1; // first line of the run being reported, to report each copy once
    for (let i = 0; i + minLines <= lines.length; i++) {
      const key = lines
        .slice(i, i + minLines)
        .map((l) => l.text)
        .join('\n');
      const first = seen.get(key);
      if (first === undefined) {
        seen.set(key, { path, no: lines[i].no });
        runStart = -1;
      } else if (runStart < 0 || i > runStart + 1) {
        found.push(
          `${relative(repo, path)}:${lines[i].no} repeats ${relative(repo, first.path)}:${first.no} (${minLines}+ lines)`,
        );
        runStart = i;
      } else {
        runStart = i;
      }
    }
  }
}

if (found.length > 0) {
  console.error(found.join('\n'));
  process.exit(1);
}
console.log(`no run of ${minLines} lines is repeated`);
