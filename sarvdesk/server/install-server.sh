#!/usr/bin/env bash
# Installs the Sarvdesk admin panel and its server, with two-factor sign-in.
# Run as root on a server that sarvdesk-setup.sh prepared.
#   bash install-server.sh          install or update
#   bash install-server.sh remove   go back to the original (accounts and data stay)
set -Eeuo pipefail
BASE="${BASE:-/docker/sarvdesk}"
RELEASE="server-3"
SHA256="e1461a8f3675e59681ed65cbbfe23a806fa0e7f90ebddef6bf915102d67e973b"
SOURCE="${SOURCE:-https://github.com/miladahadiani/sarvdesk/releases/download/$RELEASE}"
HEALTH="${HEALTH:-http://127.0.0.1:21114/api/version}"
cd "$BASE"
[[ -f docker-compose.yml && -d data/api ]] || { echo "ERROR: $BASE has no Sarvdesk server." >&2; exit 1; }

restart() { docker compose up -d --force-recreate api; }
healthy() {
  for _ in $(seq 1 30); do
    if curl -fsS -o /dev/null "$HEALTH" 2>/dev/null; then return 0; fi
    sleep 1
  done
  return 1
}

if [[ "${1:-}" == "remove" ]]; then
  rm -f docker-compose.override.yml
  restart
  echo "The original panel is back. Sign-in needs only a password again."
  exit 0
fi

[[ "$(uname -m)" == "x86_64" ]] || { echo "ERROR: this build is for x86_64 servers." >&2; exit 1; }
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
echo "Downloading $RELEASE"
curl -fsSL "$SOURCE/sarvdesk-server.tar.gz" -o "$tmp/server.tar.gz"
echo "$SHA256  $tmp/server.tar.gz" | sha256sum -c --quiet - \
  || { echo "ERROR: the download does not match. Nothing was changed." >&2; exit 1; }
tar -xzf "$tmp/server.tar.gz" -C "$tmp" --no-same-owner

echo "Saving a copy of the accounts and data"
docker compose stop api
backup="backups/api-$(date +%Y%m%d-%H%M%S)"
install -d -m 0700 backups
cp -a data/api "$backup"
[[ ! -f docker-compose.override.yml ]] || cp docker-compose.override.yml "$backup/docker-compose.override.yml.saved"

rm -rf app.new
cp -R "$tmp/sarvdesk-server" app.new
chmod -R a+rX app.new
chmod 0755 app.new/apimain
rm -rf app.old
[[ ! -d app ]] || mv app app.old
mv app.new app

cat > docker-compose.override.yml <<'EOF'
services:
  api:
    environment:
      RUSTDESK_API_ADMIN_TITLE: Sarvdesk Admin
      RUSTDESK_API_APP_REQUIRE_2FA: "true"
    volumes:
      - ./app/apimain:/app/apimain:ro
      - ./app/panel:/app/resources/admin:ro
EOF
restart
if ! healthy; then
  docker compose logs --tail 30 api
  echo "The new server did not start, so the previous one is being put back." >&2
  docker compose stop api
  rm -rf data/api
  cp -a "$backup" data/api
  rm -f data/api/docker-compose.override.yml.saved docker-compose.override.yml
  if [[ -f "$backup/docker-compose.override.yml.saved" ]]; then
    cp "$backup/docker-compose.override.yml.saved" docker-compose.override.yml
  fi
  rm -rf app
  [[ ! -d app.old ]] || mv app.old app
  restart
  exit 1
fi
rm -rf app.old panel hello.html
echo
echo "Done. A copy of the data from before is in $BASE/$backup"
echo "Open the panel and sign in. It asks you to set up two-factor sign-in the first time."
