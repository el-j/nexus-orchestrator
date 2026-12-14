#!/usr/bin/env bash
# Proves that the lint of every Node package still bites. For each package with an .oxlintrc.json it
# writes a throw-away file with an explicit `any` and an unused variable, runs oxlint on it and requires
# both to be reported. A package whose config was loosened, or whose rules stopped applying, fails here
# although its real sources lint clean.
#
#   scripts/check-oxlint-rules.sh            # frontend docs vscode-extension github-action
set -euo pipefail
cd "$(dirname "$0")/.."

seed="__seeded_lint_check.ts"
status=0
for pkg in frontend docs vscode-extension github-action; do
  [ -f "$pkg/.oxlintrc.json" ] || { echo "$pkg: no .oxlintrc.json" >&2; status=1; continue; }
  (
    cd "$pkg"
    trap 'rm -f "$seed"' EXIT
    printf 'export const a: any = 1;\nconst unused = 2;\n' >"$seed"
    out="$(npx --no-install oxlint "$seed" 2>&1 || true)"
    for rule in "no-explicit-any" "no-unused-vars"; do
      if ! grep -q "$rule" <<<"$out"; then
        echo "$pkg: oxlint did not report $rule on a seeded mistake" >&2
        exit 1
      fi
    done
    echo "$pkg: lint reports a seeded any and an unused variable"
  ) || status=1
done
exit "$status"
