#!/bin/sh
# Runs the built StrangerLevel server on a dedicated port with a fresh SQLite DB
# for Playwright E2E tests. Cleaned up automatically when the process exits.
set -e

root="$(cd "$(dirname "$0")/.." && pwd)"
port="${E2E_PORT:-18080}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT INT TERM

cd "$root/server"
if [ ! -x ./app ]; then
  echo "server/app not found; run npm run build first" >&2
  exit 1
fi

# E2E_KEY and E2E_DB let a test run two copies on one database, like a deploy.
key="${E2E_KEY:-$(./app key:generate --show | tr -d '\r\n')}"
export APP_NAME=StrangerLevel
export APP_ENV=production
export APP_DEBUG=false
export APP_KEY="$key"
export APP_URL="http://127.0.0.1:$port"
export DATABASE_URL="sqlite:${E2E_DB:-$tmp/e2e.sqlite}"
export SESSION_DRIVER=cookie
export CACHE_STORE=memory
export QUEUE_CONNECTION=sync
export FILESYSTEM_DISK=local
export SERVER_PORT="$port"
export SERVER_MAX_CONNECTIONS=2000
export SERVER_SHUTDOWN_TIMEOUT=5

./app migrate --force >/dev/null
# How tests reach this throwaway database to run app commands (admin:link).
printf 'APP_KEY=%s\nDATABASE_URL=%s\n' "$APP_KEY" "$DATABASE_URL" > "${TMPDIR:-/tmp}/strangerlevel-e2e-$port.env"
exec ./app
