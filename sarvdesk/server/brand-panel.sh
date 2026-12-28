#!/usr/bin/env bash
# Puts the Sarvdesk logo, name and welcome message in the admin panel.
# Run as root on the server. Run it again after updating the server images.
set -Eeuo pipefail
BASE="${BASE:-/docker/sarvdesk}"
BRAND="${BRAND:-https://raw.githubusercontent.com/miladahadiani/sarvdesk/sarvdesk/sarvdesk/brand}"
cd "$BASE"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$BRAND/icon-256.png" -o "$tmp/logo.png"
curl -fsSL "$BRAND/icon.ico" -o "$tmp/favicon.ico"

# Take the panel's own files from the installed image, not from an already branded copy.
image="$(sed -n 's/^API_REF=//p' .env)"
box="$(docker create "$image")"
docker cp -q "$box:/app/resources/admin" "$tmp/panel"
docker rm "$box" >/dev/null

mapfile -t logos < <(find "$tmp/panel" -type f -name 'logo*.png')
[[ ${#logos[@]} -gt 0 ]] || { echo "ERROR: no logo found in the panel files. Nothing was changed." >&2; exit 1; }
for f in "${logos[@]}"; do cp "$tmp/logo.png" "$f"; done
cp "$tmp/favicon.ico" "$tmp/panel/favicon.ico"
sed -i 's|<title>[^<]*</title>|<title>Sarvdesk Admin</title>|' "$tmp/panel/index.html"

rm -rf panel
cp -r "$tmp/panel" panel
chmod -R a+rX panel
echo '<h2>Welcome to Sarvdesk, {{username}}</h2>' > hello.html

cat > docker-compose.override.yml <<'EOF'
services:
  api:
    environment:
      RUSTDESK_API_ADMIN_TITLE: Sarvdesk Admin
    volumes:
      - ./hello.html:/app/conf/admin/hello.html:ro
      - ./panel:/app/resources/admin:ro
EOF
docker compose up -d --force-recreate api
echo "Done. Reload the admin panel with Cmd+Shift+R (Ctrl+F5 on Windows)."
