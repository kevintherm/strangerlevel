#!/bin/sh
# Zero-downtime deploy: build, upload, start the new copy on the free port,
# switch Caddy to it, then stop the old copy (which hands its phones over).
# Usage: DEPLOY_HOST=user@vps sh deploy/deploy.sh
set -eu
: "${DEPLOY_HOST:?set DEPLOY_HOST=user@host}"
root=/srv/strangerlevel
release=$(date +%Y%m%d%H%M%S)
cd "$(dirname "$0")/.."

npm run build -w web
(cd server && GOOS=linux GOARCH=amd64 go build -ldflags='-s -w' -o ../.release/app .)
cp -R server/public .release/public

ssh "$DEPLOY_HOST" "mkdir -p $root/releases/$release"
rsync -az .release/ "$DEPLOY_HOST:$root/releases/$release/"
rm -rf .release

ssh "$DEPLOY_HOST" ROOT="$root" RELEASE="$release" sh -s <<'REMOTE'
set -eu
live=$(cat "$ROOT/shared/live-port" 2>/dev/null || echo 8002)
next=$([ "$live" = 8001 ] && echo 8002 || echo 8001)

ln -sfn "$ROOT/shared/storage" "$ROOT/releases/$RELEASE/storage"
ln -sfn "$ROOT/releases/$RELEASE" "$ROOT/$next"
(cd "$ROOT/$next" && set -a && . "$ROOT/shared/.env" && ./app migrate --force)

sudo systemctl enable "strangerlevel@$next"
sudo systemctl restart "strangerlevel@$next"
for _ in $(seq 1 50); do
  curl -fs "http://127.0.0.1:$next/up" >/dev/null && break
  sleep 0.2
done
curl -fs "http://127.0.0.1:$next/up" >/dev/null || { echo "new copy failed /up"; exit 1; }

echo "to 127.0.0.1:$next" | sudo tee /etc/caddy/strangerlevel-upstream.caddy >/dev/null
sudo systemctl reload caddy
echo "$next" > "$ROOT/shared/live-port"

sudo systemctl disable --now "strangerlevel@$live" || true
echo "live on $next"
REMOTE
