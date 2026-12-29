#!/usr/bin/env bash
# --open also opens the page in the browser.
set -uo pipefail
cd "$(dirname "$0")/.."

port=9994 # the API; the page is on 4999, like an installed diffgrip
export DIFFGRIP_API="http://127.0.0.1:$port"
page=http://127.0.0.1:4999/
export DIFFGRIP_PAGE="$page"

ready() { curl -sf --max-time 2 "$page" | grep -q "<title>diffgrip</title>"; }
open_page() {
  if [ -n "${WSL_DISTRO_NAME:-}" ]; then
    powershell.exe -NoProfile -Command "Start-Process '$page'"
  elif [ "$(uname)" = Darwin ]; then
    open "$page"
  else
    xdg-open "$page"
  fi || echo "Open $page in your browser."
}
if [ "${1:-}" = --open ] && ready; then
  echo "Already running."
  open_page
  exit
fi

if ! node --version >/dev/null 2>&1; then
  echo "make dev needs a working Node.js. In WSL, install it inside WSL." >&2
  exit 1
fi
[ -d web/node_modules ] || (cd web && npm ci) || exit 1

tmp=$(mktemp -d)
server= vite= opener=
cleanup() {
  trap - EXIT INT TERM
  [ -n "$server" ] && kill "$server" 2>/dev/null
  [ -n "$vite" ] && kill "$vite" 2>/dev/null
  [ -n "$opener" ] && kill "$opener" 2>/dev/null
  wait
  rm -rf "$tmp"
}
trap cleanup EXIT
trap 'exit 0' INT TERM

restart() {
  # A failed build keeps the previous server running.
  go build -o "$tmp/next" . || return
  if [ -n "$server" ]; then
    kill "$server" 2>/dev/null
    wait "$server"
  fi
  mv "$tmp/next" "$tmp/diffgrip"
  "$tmp/diffgrip" --no-open --port "$port" >"$tmp/log" &
  server=$!
  sleep 0.3
  if ! grep -q ":$port/" "$tmp/log"; then
    echo "Port $port is in use. Is another make dev running?" >&2
    exit 1
  fi
  echo "[dev] server ready"
}

touch "$tmp/stamp"
restart
(cd web && exec node node_modules/vite/bin/vite.js --port 4999 --strictPort) &
vite=$!
if [ "${1:-}" = --open ]; then
  (until ready; do sleep 0.2; done; open_page) &
  opener=$!
fi

while kill -0 "$vite" 2>/dev/null; do
  sleep 1
  if [ -n "$(find *.go go.mod completion internal web/embed.go -newer "$tmp/stamp" -print -quit)" ]; then
    touch "$tmp/stamp"
    restart
  fi
done
