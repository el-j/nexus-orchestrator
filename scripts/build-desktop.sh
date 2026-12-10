#!/usr/bin/env bash
# Builds the desktop app (the Wails 3 shell in the repository root) for one platform.
#
#   scripts/build-desktop.sh <darwin|windows|linux> <amd64|arm64> <output dir> [version]
#
# The frontend must already be built into build/frontend (cd frontend && npm run build).
#   darwin  -> <out>/nexusOrchestrator.app   (bundle with Info.plist and icon)
#   windows -> <out>/nexusOrchestrator.exe   (needs the wails3 CLI once, for the icon and manifest resource)
#   linux   -> <out>/nexusOrchestrator       (needs libgtk-4-dev and libwebkitgtk-6.0-dev; pass EXTRA_TAGS=gtk3 for GTK 3)
set -euo pipefail

goos="${1:?usage: build-desktop.sh <darwin|windows|linux> <amd64|arm64> <output dir> [version]}"
goarch="${2:?missing architecture}"
out="${3:?missing output directory}"
version="${4:-dev}"
plain_version="${version#v}"

cd "$(git rev-parse --show-toplevel)"
test -f build/frontend/index.html || { echo "build/frontend is missing: run 'cd frontend && npm run build' first" >&2; exit 1; }

tags="production${EXTRA_TAGS:+,${EXTRA_TAGS}}"
ldflags="-w -s -X main.version=${version}"
export CGO_ENABLED=1 CGO_CFLAGS="${CGO_CFLAGS:--DSQLITE_ENABLE_FTS5}" GOOS="$goos" GOARCH="$goarch"
mkdir -p "$out"

case "$goos" in
  darwin)
    export MACOSX_DEPLOYMENT_TARGET="${MACOSX_DEPLOYMENT_TARGET:-13.0}"
    app="$out/nexusOrchestrator.app/Contents"
    rm -rf "$out/nexusOrchestrator.app"
    mkdir -p "$app/MacOS" "$app/Resources"
    go build -tags "$tags" -trimpath -buildvcs=false -ldflags "$ldflags" -o "$app/MacOS/nexusOrchestrator" .
    sed "s/@VERSION@/${plain_version}/g" packaging/desktop/darwin/Info.plist >"$app/Info.plist"
    cp packaging/desktop/darwin/icons.icns "$app/Resources/icons.icns"
    ;;
  windows)
    work="$(mktemp -d)"
    trap 'rm -rf "$work"; rm -f wails_windows_*.syso' EXIT
    sed "s/@VERSION@/${plain_version}/g" packaging/desktop/windows/info.json >"$work/info.json"
    wails3 generate syso -arch "$goarch" -icon packaging/desktop/windows/icon.ico \
      -manifest packaging/desktop/windows/wails.exe.manifest -info "$work/info.json" \
      -out "wails_windows_${goarch}.syso"
    go build -tags "$tags" -trimpath -buildvcs=false -ldflags "$ldflags -H windowsgui" -o "$out/nexusOrchestrator.exe" .
    ;;
  linux)
    go build -tags "$tags" -trimpath -buildvcs=false -ldflags "$ldflags" -o "$out/nexusOrchestrator" .
    ;;
  *)
    echo "unsupported platform: $goos" >&2
    exit 1
    ;;
esac
echo "built the desktop app for $goos/$goarch in $out"
