#!/usr/bin/env bash
set -eu
umask 077
test "${CODESPACES:-}" = true || { echo "Use go run companion.go outside Codespaces"; exit 1; }
mkdir -p "$HOME/.config/status-studio"
cd "$(dirname "$0")"
export GOTOOLCHAIN=auto
state="$HOME/.config/status-studio"
(
 flock -n 9 || exit 0
 go build -o "$state/studio" companion.go || exit 1
 for attempt in {1..6}; do
  "$state/studio" && exit 0 || code=$?
  [ "$code" = 75 ] || exit "$code"
  sleep 3
 done
) 9>"$state/process.lock" </dev/null >"$state/start.log" 2>&1 &
echo "Open private port 8791 after the Go build completes. Check ~/.config/status-studio/start.log for startup errors."
