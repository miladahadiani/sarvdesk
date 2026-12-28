#!/usr/bin/env bash
# Installs the Sarvdesk admin panel. Run as root on the server.
#   bash install-panel.sh          install or update
#   bash install-panel.sh remove   go back to the original panel
set -Eeuo pipefail
BASE="${BASE:-/docker/sarvdesk}"
SOURCE="${SOURCE:-https://raw.githubusercontent.com/miladahadiani/sarvdesk/sarvdesk/sarvdesk/server}"
SHA256="d16868edc262f2802f86533b793c8dc485aacd1b5c2be3d38675a5c61b22c148"
cd "$BASE"

if [[ "${1:-}" == "remove" ]]; then
  rm -f docker-compose.override.yml
  docker compose up -d --force-recreate api
  echo "The original panel is back."
  exit 0
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$SOURCE/panel.tar.gz" -o "$tmp/panel.tar.gz"
echo "$SHA256  $tmp/panel.tar.gz" | sha256sum -c --quiet - \
  || { echo "ERROR: the download is incomplete or outdated. Nothing was changed. Try again in 5 minutes." >&2; exit 1; }
mkdir "$tmp/panel"
tar -xzf "$tmp/panel.tar.gz" -C "$tmp/panel" --no-same-owner

rm -rf panel
cp -R "$tmp/panel" panel
chmod -R a+rX panel

cat > docker-compose.override.yml <<'EOF'
services:
  api:
    environment:
      RUSTDESK_API_ADMIN_TITLE: Sarvdesk Admin
    volumes:
      - ./panel:/app/resources/admin:ro
EOF
docker compose up -d --force-recreate api
echo "Done. Reload the admin panel with Cmd+Shift+R (Ctrl+F5 on Windows)."
