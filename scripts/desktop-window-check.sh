#!/usr/bin/env bash
# Opens the Linux desktop app on a virtual display and checks that its window exists and shows the frontend.
# It needs xvfb, x11-utils (xwininfo), imagemagick (import, identify) and dbus-x11.
#
#   scripts/desktop-window-check.sh build/bin/nexusOrchestrator [screenshot.png]
#
# The embedded daemon answering is not enough: this is the check that the WebView started, loaded the
# embedded frontend and drew it. A WebView that failed to load draws a nearly empty page; a drawn dashboard
# has hundreds of distinct colours (antialiased text, borders, status colours).
#
# WebKit starts its web process in a bubblewrap sandbox. Where user namespaces are restricted (containers, and
# the GitHub Ubuntu runners) the sandbox cannot start; set WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1 for the
# run in that case. It is only ever set by the caller, never by this script.
set -euo pipefail

app="$(cd "$(dirname "${1:?usage: desktop-window-check.sh <path to nexusOrchestrator> [screenshot.png]}")" && pwd)/$(basename "$1")"
shot="${2:-desktop-window.png}"
min_colours="${MIN_COLOURS:-300}"

export DISPLAY=":${XVFB_DISPLAY:-97}"
home="$(mktemp -d)"
Xvfb "$DISPLAY" -screen 0 1280x1024x24 >/dev/null 2>&1 &
xvfb=$!
(cd "$home" && HOME="$home" dbus-run-session -- "$app" >"$home/app.log" 2>&1) &
pid=$!
cleanup() { kill "$pid" "$xvfb" 2>/dev/null || true; pkill -f "$app" 2>/dev/null || true; }
trap cleanup EXIT

if ! curl -sf --retry 40 --retry-delay 1 --retry-connrefused http://127.0.0.1:63987/api/health >/dev/null; then
  echo "the app's API never answered" >&2
  cat "$home/app.log" >&2
  exit 1
fi

window=""
for _ in $(seq 1 60); do
  window="$(xwininfo -root -tree 2>/dev/null | grep -i 'nexusOrchestrator' | head -1 || true)"
  [ -n "$window" ] && break
  sleep 1
done
if [ -z "$window" ]; then
  echo "no window titled nexusOrchestrator appeared on $DISPLAY" >&2
  cat "$home/app.log" >&2
  exit 1
fi
echo "window: $window"

sleep "${RENDER_WAIT:-8}" # the WebView loads the embedded frontend and draws it
import -window root "$shot"
colours="$(identify -format %k "$shot")"
echo "the screenshot $shot has $colours distinct colours (at least $min_colours expected)"
if [ "$colours" -lt "$min_colours" ]; then
  echo "the window is open but it shows no frontend" >&2
  cat "$home/app.log" >&2
  exit 1
fi
