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

# The panel keeps its small logo inside the JavaScript, so find it there by its checksum.
python3 - "$tmp/panel" "$tmp/logo.png" <<'PY'
import base64, hashlib, pathlib, re, sys
OLD = "8d2523dcc7e61bcd2b39d2e17579c0a75e34b5972c30b8cb125f0015945403c7"
panel, logo = pathlib.Path(sys.argv[1]), pathlib.Path(sys.argv[2]).read_bytes()
new = "data:image/png;base64," + base64.b64encode(logo).decode()
count = 0
def swap(m):
    global count
    if hashlib.sha256(base64.b64decode(m.group(1))).hexdigest() != OLD:
        return m.group(0)
    count += 1
    return new
for f in panel.rglob("*.js"):
    text = f.read_text(encoding="utf-8")
    changed = re.sub(r"data:image/png;base64,([A-Za-z0-9+/]+=*)", swap, text)
    if changed != text:
        f.write_text(changed, encoding="utf-8")
for f in panel.rglob("logo*.png"):
    f.write_bytes(logo)
    count += 1
if not count:
    sys.exit("ERROR: the panel's logo was not found. Nothing was changed.")
print(f"Logo replaced in {count} place(s).")
PY
cp "$tmp/favicon.ico" "$tmp/panel/favicon.ico"
sed -i 's|<title>[^<]*</title>|<title>Sarvdesk Admin</title>|' "$tmp/panel/index.html"

rm -rf panel
cp -R "$tmp/panel" panel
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
