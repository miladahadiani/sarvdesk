#!/usr/bin/env bash
# Installs the Sarvdesk admin panel and its server, with two-factor sign-in.
# Run as root on a server that sarvdesk-setup.sh prepared.
#   bash install-server.sh          install or update
#   bash install-server.sh restore  replace everything with the backup uploaded in the panel
#   bash install-server.sh restore FILE   the same, with a backup file on this server
#   bash install-server.sh remove   go back to the original (accounts and data stay)
set -Eeuo pipefail
BASE="${BASE:-/docker/sarvdesk}"
RELEASE="server-73"
SHA256="4331fb3a7e75e3d97cf5b983422672b8497c91f12f92bd6c4559756da67d1f28"
ID_RELEASE="idserver-13"
ID_SHA256="5348f1cf2573113b339e9b7519cc3d6daf97430b3a01acf7c881a49696c16452"
SOURCE="${SOURCE:-https://github.com/miladahadiani/sarvdesk/releases/download}"
# Where internet addresses are, for the map in the panel.
PLACES_RELEASE="places-1"
PLACES_SHA256="167b0129beb71c48187ff0d656d31303869bbbd48d1d89a5278c29377d2ced7f"
PLACES_SOURCE="${PLACES_SOURCE:-https://github.com/miladahadiani/sarvdesk/releases/download}"
HEALTH="${HEALTH:-http://127.0.0.1:21114/api/version}"
cd "$BASE"
[[ -f docker-compose.yml && -d data/api ]] || { echo "ERROR: $BASE has no Sarvdesk server." >&2; exit 1; }

restart() { docker compose up -d --force-recreate api; }
# The ID server's ports, after the API, which it asks about each sign-in.
connected() {
  for _ in $(seq 1 20); do
    if (: < /dev/tcp/127.0.0.1/21116) 2>/dev/null && (: < /dev/tcp/127.0.0.1/21117) 2>/dev/null; then return 0; fi
    sleep 1
  done
  return 1
}
healthy() {
  for _ in $(seq 1 30); do
    if curl -fsS -o /dev/null "$HEALTH" 2>/dev/null; then return 0; fi
    sleep 1
  done
  return 1
}

if [[ "${1:-}" == "remove" ]]; then
  rm -f docker-compose.override.yml
  systemctl disable --quiet --now sarvdesk-host.path sarvdesk-host.timer sarvdesk-net.timer 2>/dev/null || true
  ip route change $(ip -4 route show default | head -1 | sed 's/ initrwnd [0-9]*//') 2>/dev/null || true
  docker compose up -d --force-recreate
  echo "The original panel and ID server are back. Sign-in needs only a password again,"
  echo "and anyone with the technician app can connect without signing in."
  exit 0
fi

if [[ "${1:-}" == "restore" ]]; then
  file="${2:-data/api/restore.sarvdesk}"
  [[ -x app/apimain ]] || { echo "ERROR: run 'bash install-server.sh' first, then restore." >&2; exit 1; }
  [[ -f "$file" ]] || { echo "ERROR: no backup found. Upload it on the panel's Backup page first." >&2; exit 1; }
  umask 077
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  read -r -p "Backup key: " key
  printf '%s' "$key" | ./app/apimain open-backup "$file" "$tmp/open" \
    || { echo "Nothing was changed." >&2; exit 1; }
  for need in api/rustdeskapi.db server/id_ed25519 server/id_ed25519.pub; do
    [[ -s "$tmp/open/$need" ]] || { echo "ERROR: the backup has no $need. Nothing was changed." >&2; exit 1; }
  done
  cat "$tmp/open/about.txt" 2>/dev/null || true
  echo "This replaces the accounts, devices, history and server key on this server."
  read -r -p "Type yes to continue: " answer
  [[ "$answer" == "yes" ]] || { echo "Nothing was changed."; exit 1; }

  docker compose stop api hbbs hbbr
  before="backups/before-restore-$(date +%Y%m%d-%H%M%S)"
  mkdir -p "$before"
  cp -a data/api data/server .env "$before/"
  put_back() {
    trap - ERR
    echo "The restore did not work, so the previous data is being put back." >&2
    docker compose stop api hbbs hbbr || true
    rm -rf data/api data/server
    cp -a "$before/api" "$before/server" data/
    cp -a "$before/.env" .env
    docker compose up -d
    exit 1
  }
  trap put_back ERR
  rm -f data/api/rustdeskapi.db{,-wal,-shm,-journal} data/server/db_v2.sqlite3{,-wal,-shm,-journal}
  cp "$tmp/open/api/rustdeskapi.db" data/api/
  cp "$tmp/open/server/"* data/server/
  public="$(tr -d '\r\n' < data/server/id_ed25519.pub)"
  sed -i "s|^PUBLIC_KEY=.*|PUBLIC_KEY=$public|" .env
  docker compose up -d --force-recreate hbbr hbbs api
  if ! healthy; then docker compose logs --tail 30 api; put_back; fi
  sleep 3
  for name in hbbs hbbr api; do
    [[ "$(docker inspect -f '{{.State.Running}} {{.RestartCount}}' "sarvdesk-$name")" == "true 0" ]] || put_back
  done
  trap - ERR
  # The passwords are now the ones from the backup.
  [[ ! -f admin-password.txt ]] || mv admin-password.txt "$before/"
  rm -f data/api/restore.sarvdesk
  echo
  echo "Done. Sign in with the usernames, passwords and authenticator apps of the old server."
  echo "The data from before is in $BASE/$before"
  echo "Now point your server's name to this server's address, and turn the old server off."
  exit 0
fi

[[ "$(uname -m)" == "x86_64" ]] || { echo "ERROR: this build is for x86_64 servers." >&2; exit 1; }
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
echo "Downloading $RELEASE"
curl -fsSL "$SOURCE/$RELEASE/sarvdesk-server.tar.gz" -o "$tmp/server.tar.gz"
echo "$SHA256  $tmp/server.tar.gz" | sha256sum -c --quiet - \
  || { echo "ERROR: the download does not match. Nothing was changed." >&2; exit 1; }
curl -fsSL "$SOURCE/$ID_RELEASE/sarvdesk-idserver.tar.gz" -o "$tmp/idserver.tar.gz"
echo "$ID_SHA256  $tmp/idserver.tar.gz" | sha256sum -c --quiet - \
  || { echo "ERROR: the ID server's download does not match. Nothing was changed." >&2; exit 1; }
tar -xzf "$tmp/server.tar.gz" -C "$tmp" --no-same-owner
tar -xzf "$tmp/idserver.tar.gz" -C "$tmp" --no-same-owner
# Only the map needs this file, so an update goes on without it.
install -d -m 0755 data/places
if [[ ! -s data/places/places.bin || "$(cat data/places/release 2>/dev/null)" != "$PLACES_RELEASE" ]]; then
  echo "Downloading $PLACES_RELEASE"
  if curl -fsSL --retry 3 "$PLACES_SOURCE/$PLACES_RELEASE/sarvdesk-places.tar.gz" -o "$tmp/places.tar.gz" \
    && echo "$PLACES_SHA256  $tmp/places.tar.gz" | sha256sum -c --quiet - \
    && tar -xzf "$tmp/places.tar.gz" -C "$tmp" --no-same-owner \
    && install -m 0644 "$tmp/sarvdesk-places/places.bin" data/places/places.new \
    && install -m 0644 "$tmp/sarvdesk-places/DBIP-LICENSE" data/places/; then
    mv data/places/places.new data/places/places.bin
    echo "$PLACES_RELEASE" > data/places/release
  else
    rm -f data/places/places.new
    echo "WARNING: the list of places did not arrive, so the map cannot show new places yet. Run this again later." >&2
  fi
fi

echo "Saving a copy of the accounts and data"
docker compose stop api
backup="backups/api-$(date +%Y%m%d-%H%M%S)"
install -d -m 0700 backups
cp -a data/api "$backup"
[[ ! -f docker-compose.override.yml ]] || cp docker-compose.override.yml "$backup/docker-compose.override.yml.saved"

rm -rf app.new
cp -R "$tmp/sarvdesk-server" app.new
cp -R "$tmp/sarvdesk-idserver" app.new/idserver
chmod -R a+rX app.new
chmod 0755 app.new/apimain app.new/idserver/hbbs app.new/idserver/hbbr
# Sessions end when the ID server or the relay restarts, so that happens only for a new version.
same_id_server=no
if cmp -s app/idserver/hbbs app.new/idserver/hbbs && cmp -s app/idserver/hbbr app.new/idserver/hbbr \
  && grep -qs SARVDESK_RELAY_PERMITS docker-compose.override.yml; then same_id_server=yes; fi
rm -rf app.old
[[ ! -d app ]] || mv app app.old
mv app.new app

# A small root service carries out the Ubuntu updates that the panel asks for.
UNITS="${UNITS:-/etc/systemd/system}"
HOST_PROGRAM="${HOST_PROGRAM:-/usr/local/sbin/sarvdesk-host}"
install -d -m 0755 data/host data/host/ask data/host/state
install -m 0755 "$tmp/sarvdesk-server/sarvdesk-host.py" "$HOST_PROGRAM"
cat > "$UNITS/sarvdesk-host.service" <<EOF
[Unit]
Description=Ubuntu updates for the Sarvdesk panel
[Service]
Type=oneshot
Environment=SARVDESK_FOLDER=$BASE
ExecStart=$HOST_PROGRAM
EOF
cat > "$UNITS/sarvdesk-host.path" <<EOF
[Unit]
Description=Requests from the Sarvdesk panel
[Path]
PathExists=$BASE/data/host/ask/request
[Install]
WantedBy=multi-user.target
EOF
cat > "$UNITS/sarvdesk-host.timer" <<'EOF'
[Unit]
Description=Keeps the list of Ubuntu updates fresh
[Timer]
OnBootSec=1min
OnUnitInactiveSec=15min
[Install]
WantedBy=timers.target
EOF

# On some networks a computer's first message is lost when it is larger than one packet, so Chrome and
# Edge cannot open the page. With a small first window it arrives in confirmed steps. The provider's
# network renews the route now and then, so this is looked at every minute.
NET_PROGRAM="${NET_PROGRAM:-/usr/local/sbin/sarvdesk-net}"
cat > "$NET_PROGRAM" <<'EOF'
#!/bin/sh
route=$(ip -4 route show default | head -1)
case "$route" in
  *initrwnd*) exit 0 ;;
  *" via "*) exec ip route change $route initrwnd 1 ;;
esac
EOF
chmod 0755 "$NET_PROGRAM"
cat > "$UNITS/sarvdesk-net.service" <<EOF
[Unit]
Description=Small first window, so that browsers reach Sarvdesk from every network
After=network-online.target
[Service]
Type=oneshot
ExecStart=$NET_PROGRAM
EOF
cat > "$UNITS/sarvdesk-net.timer" <<'EOF'
[Unit]
Description=Keeps the small first window after the network changes
[Timer]
OnBootSec=15s
OnUnitInactiveSec=1min
AccuracySec=5s
[Install]
WantedBy=timers.target
EOF
systemctl daemon-reload
systemctl enable --quiet --now sarvdesk-host.path sarvdesk-host.timer sarvdesk-net.timer
systemctl start --no-block sarvdesk-net.service
systemctl start --no-block sarvdesk-host.service

cat > docker-compose.override.yml <<'EOF'
services:
  api:
    environment:
      RUSTDESK_API_ADMIN_TITLE: Sarvdesk Admin
      RUSTDESK_API_APP_REQUIRE_2FA: "true"
    volumes:
      - ./app/apimain:/app/apimain:ro
      - ./app/panel:/app/resources/admin:ro
      - ./data/server:/app/server-data:ro
      - /etc/os-release:/app/host-release:ro
      - ./data/host/ask:/app/host/ask
      - ./data/host/state:/app/host/state:ro
      - ./data/places:/app/places:ro
  # Only technicians who are signed in can start a session, and every session goes through this server.
  hbbs:
    environment:
      SARVDESK_SIGN_IN_URL: http://127.0.0.1:21114/api/connect
      ALWAYS_USE_RELAY: "Y"
      SARVDESK_RELAY_PERMITS: 127.0.0.1:21117
      # Only Caddy on this server says from where a computer came by HTTPS.
      IP_HEADER: X-Real-IP
      TRUSTED_PROXY_CIDRS: 127.0.0.1/32
    volumes:
      - ./app/idserver/hbbs:/usr/bin/hbbs:ro
  # The relay carries only the sessions that the ID server allowed.
  hbbr:
    environment:
      SARVDESK_RELAY_PERMITS: 127.0.0.1:21117
      IP_HEADER: X-Real-IP
      TRUSTED_PROXY_CIDRS: 127.0.0.1/32
    volumes:
      - ./app/idserver/hbbr:/usr/bin/hbbr:ro
EOF
start_all() {
  restart
  if [[ "$same_id_server" == no ]]; then docker compose up -d --force-recreate hbbr hbbs; fi
}
start_all
# Without this line in its log, the ID server runs without the sign-in rule.
guarded() {
  [[ "$same_id_server" == no ]] || return 0
  for _ in $(seq 1 10); do
    if docker compose logs hbbs 2>&1 | grep -c "Technicians have to sign in: true" >/dev/null \
      && { ! grep -q SARVDESK_RELAY_PERMITS app/idserver/hbbr \
        || docker compose logs hbbr 2>&1 | grep -c "Only sessions that the ID server allowed: true" >/dev/null; }; then return 0; fi
    sleep 1
  done
  echo "The ID server or the relay does not check who may connect." >&2
  return 1
}
if ! { healthy && connected && guarded; }; then
  docker compose logs --tail 30 api hbbs hbbr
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
  start_all
  exit 1
fi
rm -rf app.old panel hello.html

# The apps do everything by HTTPS, so Caddy passes their connections on to the ID server and the relay.
CADDYFILE="${CADDYFILE:-/etc/caddy/Caddyfile}"
if [[ -f "$CADDYFILE" ]] && ! grep -q "/ws/id" "$CADDYFILE"; then
  if [[ "$(grep -c "^[[:space:]]*reverse_proxy 127.0.0.1:21114$" "$CADDYFILE")" == 1 ]]; then
    cp -p "$CADDYFILE" "$tmp/Caddyfile.before"
    awk '/^[[:space:]]*reverse_proxy 127.0.0.1:21114$/ {
      print "\treverse_proxy /ws/id 127.0.0.1:21118 {\n\t\theader_up X-Real-IP {remote_host}\n\t}"
      print "\treverse_proxy /ws/relay 127.0.0.1:21119 {\n\t\theader_up X-Real-IP {remote_host}\n\t}"
    } { print }' "$tmp/Caddyfile.before" > "$CADDYFILE"
    if caddy validate --adapter caddyfile --config "$CADDYFILE" >/dev/null 2>&1 && systemctl restart caddy; then
      echo "The apps can now connect by HTTPS."
    else
      cat "$tmp/Caddyfile.before" > "$CADDYFILE"
      systemctl restart caddy || true
      echo "WARNING: Caddy did not take the new settings, so the old ones are back. The apps cannot connect by HTTPS yet." >&2
    fi
  else
    echo "WARNING: $CADDYFILE was changed by hand. Pass /ws/id to 127.0.0.1:21118 and /ws/relay to 127.0.0.1:21119 there." >&2
  fi
fi

# Only the newest three copies stay, and only folders this script made are ever removed.
old=(backups/api-[0-9][0-9][0-9][0-9][0-9][0-9][0-9][0-9]-[0-9][0-9][0-9][0-9][0-9][0-9])
for ((i = 0; i < ${#old[@]} - 3; i++)); do
  [[ "${old[i]}" == "$backup" || ! -d "${old[i]}" ]] || rm -rf "${old[i]}" || true
done
echo
echo "Done. A copy of the data from before is in $BASE/$backup"
echo "Technicians now have to sign in to Sarvdesk Technician before they can connect."
echo "Open the panel and sign in. It asks you to set up two-factor sign-in the first time."
