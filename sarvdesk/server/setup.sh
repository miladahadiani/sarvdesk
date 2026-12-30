#!/usr/bin/env bash
#
# Turns a fresh Ubuntu 24.04 server into a Sarvdesk server. Keep install-server.sh in the same folder.
# Safe to run again: it keeps keys, data and passwords, and remembers the names.
# It downloads only from Ubuntu's package servers and from our GitHub.
#
# It asks for the name and address:
#   bash setup.sh
# Or without questions. A public server, with HTTPS by itself:
#   SERVER_HOST=desk.example.com ADMIN_HOST=desk.example.com bash setup.sh
# Public server behind your own HTTPS proxy:
#   SERVER_HOST=id.example.com ADMIN_HOST=desk.example.com PROXY_IP=10.0.0.5 bash setup.sh
#
#   SERVER_HOST  name the apps connect to
#   ADMIN_HOST   name of the admin panel, served over HTTPS
#   PROXY_IP     private address of the proxy. Only it can reach the panel's port.
# For a lab on a private network: LAB=1 bash setup.sh
# Without ADMIN_HOST the admin panel is never public.
#
set -Eeuo pipefail
trap 'echo; echo "FAILED at line $LINENO. Copy everything above and send it over." >&2' ERR

INSTALLER="$(cd "$(dirname "$0")" && pwd)/install-server.sh"
BASE="${BASE:-/docker/sarvdesk}"
UPDATE="${UPDATE:-0}"
TIMEZONE="${TIMEZONE:-America/Toronto}"
REBOOT_TIME="${REBOOT_TIME:-04:00}"   # used only when an Ubuntu update needs a restart
APT_CONF="${APT_CONF:-/etc/apt/apt.conf.d/52sarvdesk-auto-updates}"
IMAGES="images-0"
IMAGES_SHA256="0"
SOURCE="${SOURCE:-https://github.com/miladahadiani/sarvdesk/releases/download}"
TLS_INTERNAL="${TLS_INTERNAL:-0}"      # 1: a certificate browsers do not trust, for tests

step() { printf '\n==> %s\n' "$*"; }
apt_get() { apt-get -q -o DPkg::Lock::Timeout=600 "$@"; }
die()  { printf '\nERROR: %s\n' "$*" >&2; exit 1; }

# ---------------------------------------------------------------- checks
[[ $EUID -eq 0 ]] || die "Run this with sudo."
[[ -f "$INSTALLER" ]] || die "Put install-server.sh in the same folder first."
[[ "$(uname -m)" == "x86_64" ]] || die "Sarvdesk needs an Intel or AMD (x86_64) server."
. /etc/os-release
[[ "${ID:-}" == "ubuntu" ]] || die "This script expects Ubuntu, found ${ID:-unknown}."

VM_IP="$(ip -4 route get 1.1.1.1 | awk '{for (i=1;i<NF;i++) if ($i=="src") {print $(i+1); exit}}')"
[[ -n "$VM_IP" ]] || die "Could not work out this VM's IP address."
# Private address = lab. Public address = data center, where neighbours on the
# same network range are strangers and must not reach the admin port.
LAN=""
if [[ "$VM_IP" =~ ^(10\.|192\.168\.|172\.(1[6-9]|2[0-9]|3[01])\.) ]]; then
  LAN="$(ip -4 route show scope link | awk -v ip="$VM_IP" '$1 ~ /\// && $0 ~ ("src " ip "( |$)") {print $1; exit}')"
fi

ENV_FILE="$BASE/.env"
saved() { [[ -f "$ENV_FILE" ]] && sed -n "s/^$1=//p" "$ENV_FILE" | head -n1 || true; }

NAME='^[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?$'
IPV4='^[0-9]{1,3}(\.[0-9]{1,3}){3}$'
ask() {  # ask VARIABLE PATTERN QUESTION [DEFAULT]
  local answer
  while true; do
    read -r -p "$3${4:+ [$4]}: " answer
    answer="$(tr -d '[:space:]' <<< "${answer:-${4:-}}")"
    answer="${answer#http://}"; answer="${answer#https://}"; answer="${answer%/}"
    if [[ "$answer" =~ $2 ]]; then printf -v "$1" '%s' "$answer"; return; fi
    echo "  That does not look right. Please try again."
  done
}
points_to() {  # points_to NAME ADDRESS
  local found
  found="$(getent ahostsv4 "$1" | awk '{print $1}' | sort -u | paste -sd ' ' || true)"
  if [[ " $found " == *" $2 "* ]]; then echo "  OK       $1 points to $2"; return; fi
  echo "  WARNING  $1 points to ${found:-nothing}, not to $2."
  echo "           Set an A record in your DNS first. The certificate cannot work without it."
  local go; read -r -p "  Continue anyway? (yes/no) [no]: " go
  [[ "$go" == yes ]] || die "Nothing was changed. Run this again when the DNS record works."
}
if [[ -z "${SERVER_HOST:-}${ADMIN_HOST:-}$(saved SERVER_HOST)" && "${LAB:-0}" != 1 && -t 0 ]]; then
  FULL_NAME='^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$'
  while true; do
    echo
    echo "A few questions before anything is changed."
    ask ADMIN_HOST "$FULL_NAME" "Name of your server, for example desk.example.com"
    ask PUBLIC_IP "$IPV4" "Public IP address of this server" \
      "$([[ -n "$LAN" || "$VM_IP" =~ ^100\. ]] || echo "$VM_IP")"
    echo "Who takes care of HTTPS?"
    echo "  1) This server, by itself, with a free certificate"
    echo "  2) My own reverse proxy, over the private network"
    ask WAY '^[12]$' "Choose 1 or 2" 1
    SERVER_HOST="$ADMIN_HOST"
    if [[ "$WAY" == 2 ]]; then
      ask PROXY_IP "$IPV4" "Private IP address of your proxy"
      echo "The remote sessions cannot go through a web proxy, so they need a name that"
      echo "points straight to this server. It can be the same name only if both have the same IP."
      ask SERVER_HOST "$FULL_NAME" "Name for the remote sessions" "id.${ADMIN_HOST#*.}"
    fi
    echo
    echo "  Panel and downloads:  https://$ADMIN_HOST"
    echo "  Remote sessions:      $SERVER_HOST ($PUBLIC_IP)"
    echo "  HTTPS:                $([[ "$WAY" == 1 ]] && echo "this server" || echo "your proxy at $PROXY_IP")"
    ask RIGHT '^(y|n|yes|no)$' "Is this right? (y/n)" y
    [[ "$RIGHT" == n* ]] || break
    PROXY_IP=""
  done
  points_to "$SERVER_HOST" "$PUBLIC_IP"
fi

SERVER_HOST="${SERVER_HOST:-$(saved SERVER_HOST)}"
SERVER_HOST="${SERVER_HOST:-$VM_IP}"
ADMIN_HOST="${ADMIN_HOST:-$(saved ADMIN_HOST)}"
PROXY_IP="${PROXY_IP:-$(saved PROXY_IP)}"
[[ "$SERVER_HOST" =~ $NAME ]] || die "SERVER_HOST must be a plain name, without https:// or a port."
[[ -z "$ADMIN_HOST" || "$ADMIN_HOST" =~ $NAME ]] || die "ADMIN_HOST must be a plain name, without https:// or a port."
[[ -z "$PROXY_IP" || "$PROXY_IP" =~ $IPV4 ]] || die "PROXY_IP must be one IPv4 address."
[[ -z "$PROXY_IP" || -n "$ADMIN_HOST" ]] || die "PROXY_IP needs ADMIN_HOST too."
CADDY=0; [[ -z "$ADMIN_HOST" || -n "$PROXY_IP" ]] || CADDY=1
# A public server's private network can have strangers on it too.
[[ -z "$ADMIN_HOST" ]] || LAN=""
if [[ $CADDY == 1 ]]; then API_URL="https://$ADMIN_HOST"; PROFILE=https
elif [[ -n "$ADMIN_HOST" ]]; then API_URL="https://$ADMIN_HOST"; PROFILE=""
else API_URL="http://$SERVER_HOST:21114"; PROFILE=""; fi
echo "VM IP: $VM_IP   Admin port allowed from: ${PROXY_IP:-${LAN:-nowhere}}   Server address: $SERVER_HOST"

# ---------------------------------------------------------------- docker
export DEBIAN_FRONTEND=noninteractive
step "Installing base packages"
apt_get update
apt_get install -y ca-certificates curl openssl ufw unattended-upgrades

step "Updating Ubuntu now"
apt_get -y -o Dpkg::Options::=--force-confdef -o Dpkg::Options::=--force-confold upgrade

step "Turning on automatic Ubuntu updates"
timedatectl set-timezone "$TIMEZONE"
cat > "$APT_CONF" <<EOF
// Written by sarvdesk-setup.sh
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
APT::Periodic::AutocleanInterval "7";
// Ubuntu's defaults already cover security fixes. This adds regular updates.
Unattended-Upgrade::Allowed-Origins { "\${distro_id}:\${distro_codename}-updates"; };
Unattended-Upgrade::Remove-Unused-Dependencies "true";
Unattended-Upgrade::Automatic-Reboot "true";
Unattended-Upgrade::Automatic-Reboot-WithUsers "true";
Unattended-Upgrade::Automatic-Reboot-Time "$REBOOT_TIME";
EOF
systemctl enable --now apt-daily.timer apt-daily-upgrade.timer

if docker compose version >/dev/null 2>&1; then
  step "Docker is already installed"
else
  step "Installing Docker from Ubuntu"
  apt_get install -y docker.io docker-compose-v2
fi
systemctl enable --now docker

# ---------------------------------------------------------------- files
step "Preparing $BASE"
install -d -m 0750 "$BASE" "$BASE/data"
install -d -m 0700 "$BASE/data/server" "$BASE/data/api"

# Pinned programs, from our own release. A server keeps the ones it has until UPDATE=1 is used.
SERVER_REF="$(saved SERVER_REF)"
API_REF="$(saved API_REF)"
CADDY_REF="$(saved CADDY_REF)"
if [[ "$UPDATE" == "1" || -z "$SERVER_REF" || -z "$API_REF" ]] || [[ $CADDY == 1 && -z "$CADDY_REF" ]]; then
  step "Downloading the programs ($IMAGES, about 100 MB)"
  images="$(mktemp)"
  curl -fL --retry 5 --retry-all-errors -C - --progress-bar "$SOURCE/$IMAGES/sarvdesk-images.tar.gz" -o "$images"
  echo "$IMAGES_SHA256  $images" | sha256sum -c --quiet - || { rm -f "$images"; die "The download does not match."; }
  docker load -q -i "$images"
  rm -f "$images"
  SERVER_REF="sarvdesk/server:$IMAGES"; API_REF="sarvdesk/api:$IMAGES"; CADDY_REF="sarvdesk/caddy:$IMAGES"
fi

write_env() {
  ( umask 077
    cat > "$ENV_FILE" <<EOF
SERVER_HOST=$SERVER_HOST
SERVER_REF=$SERVER_REF
API_REF=$API_REF
CADDY_REF=$CADDY_REF
ADMIN_HOST=$ADMIN_HOST
PROXY_IP=$PROXY_IP
API_URL=$API_URL
COMPOSE_PROFILES=$PROFILE
PUBLIC_KEY=$1
TIMEZONE=$TIMEZONE
EOF
  )
}
write_env "$(saved PUBLIC_KEY)"

cat > "$BASE/docker-compose.yml" <<'EOF'
name: sarvdesk

x-common: &common
  network_mode: host
  restart: unless-stopped
  logging:
    driver: json-file
    options: { max-size: "10m", max-file: "5" }

services:
  # ID server: finds devices and introduces them to each other
  hbbs:
    <<: *common
    container_name: sarvdesk-hbbs
    image: ${SERVER_REF}
    command: hbbs
    volumes: ["./data/server:/root"]
    depends_on: [hbbr]

  # Relay: carries sessions that cannot connect directly
  hbbr:
    <<: *common
    container_name: sarvdesk-hbbr
    image: ${SERVER_REF}
    command: hbbr
    volumes: ["./data/server:/root"]

  # Admin panel, logins, address book and logs
  api:
    <<: *common
    container_name: sarvdesk-api
    image: ${API_REF}
    environment:
      TZ: ${TIMEZONE}
      RUSTDESK_API_LANG: en
      RUSTDESK_API_APP_REGISTER: "false"
      RUSTDESK_API_APP_WEB_CLIENT: "0"
      RUSTDESK_API_APP_SHOW_SWAGGER: "0"
      RUSTDESK_API_APP_BAN_THRESHOLD: "10"
      RUSTDESK_API_RUSTDESK_ID_SERVER: ${SERVER_HOST}:21116
      RUSTDESK_API_RUSTDESK_RELAY_SERVER: ${SERVER_HOST}:21117
      RUSTDESK_API_RUSTDESK_API_SERVER: ${API_URL}
      RUSTDESK_API_GIN_TRUST_PROXY: ${PROXY_IP:-127.0.0.1}
      RUSTDESK_API_RUSTDESK_KEY: ${PUBLIC_KEY}
    volumes: ["./data/api:/app/data"]

  # HTTPS for the admin panel, with automatic certificates
  caddy:
    <<: *common
    container_name: sarvdesk-caddy
    image: ${CADDY_REF:-sarvdesk/caddy}
    profiles: [https]
    volumes:
      - ./Caddyfile:/etc/caddy/Caddyfile:ro
      - ./data/caddy:/data
EOF

if [[ $CADDY == 1 ]]; then
  TLS=""; [[ "$TLS_INTERNAL" != 1 ]] || TLS=$'\n\ttls internal'
  cat > "$BASE/Caddyfile" <<EOF
{
	admin off
}
$ADMIN_HOST {$TLS
	redir / /download
	reverse_proxy 127.0.0.1:21114
}
EOF
fi

# ---------------------------------------------------------------- firewall
step "Firewall: opening only what a public Sarvdesk server needs"
ufw default deny incoming >/dev/null
ufw default allow outgoing >/dev/null
ufw allow 22/tcp comment 'SSH' >/dev/null
ufw allow 21115:21117/tcp comment 'Sarvdesk' >/dev/null
ufw allow 21116/udp comment 'Sarvdesk' >/dev/null
# The unencrypted admin port is never public.
if [[ -n "$LAN" ]]; then
  ufw allow from "$LAN" to any port 21114 proto tcp comment 'Admin panel, local' >/dev/null
fi
if [[ -n "$PROXY_IP" ]]; then
  ufw allow from "$PROXY_IP" to any port 21114 proto tcp comment 'Admin panel, from the proxy' >/dev/null
fi
if [[ $CADDY == 1 ]]; then
  ufw allow 80,443/tcp comment 'Admin panel, HTTPS' >/dev/null
else
  ufw delete allow 80,443/tcp >/dev/null 2>&1 || true
  docker rm -f sarvdesk-caddy >/dev/null 2>&1 || true
fi
ufw --force enable >/dev/null

# ---------------------------------------------------------------- start
cd "$BASE"
step "Starting the ID and relay servers"
docker compose up -d hbbr hbbs

PUB="$BASE/data/server/id_ed25519.pub"
for _ in $(seq 1 30); do [[ -s "$PUB" ]] && break; sleep 1; done
[[ -s "$PUB" ]] || { docker compose logs --tail 40 hbbs; die "The server did not create its key."; }
PUBLIC_KEY="$(tr -d '\r\n' < "$PUB")"
write_env "$PUBLIC_KEY"

step "Starting the admin panel"
docker compose up -d --remove-orphans
if [[ $CADDY == 1 ]]; then docker compose restart caddy; fi
ready=0
for _ in $(seq 1 60); do
  if curl -fsS -o /dev/null "http://127.0.0.1:21114/_admin/" 2>/dev/null; then ready=1; break; fi
  sleep 1
done
[[ $ready -eq 1 ]] || { docker compose logs --tail 40 api; die "The admin panel did not start."; }

PASS_FILE="$BASE/admin-password.txt"
if [[ ! -s "$PASS_FILE" ]]; then
  step "Setting a random admin password"
  NEW_PASS="$(openssl rand -hex 12)"
  docker compose exec -T api ./apimain reset-admin-pwd "$NEW_PASS" >/dev/null
  ( umask 077; printf '%s\n' "$NEW_PASS" > "$PASS_FILE" )
fi

step "Installing Sarvdesk"
BASE="$BASE" bash "$INSTALLER"

# ---------------------------------------------------------------- report
step "Checking"
sleep 3
problems=0
check() {
  if [[ -n "$(ss -H -ln "$1" "sport = :$2")" ]]; then echo "  OK       $3"
  else echo "  MISSING  $3"; problems=1; fi
}
check -t 21114 "TCP 21114  admin panel"
check -t 21115 "TCP 21115  NAT test"
check -t 21116 "TCP 21116  ID server"
check -u 21116 "UDP 21116  ID server"
check -t 21117 "TCP 21117  relay"
if [[ $CADDY == 1 ]]; then
  check -t 443 "TCP 443    admin panel, HTTPS"
  trust=(); [[ "$TLS_INTERNAL" != 1 ]] || trust=(-k)
  secure=0
  for _ in $(seq 1 30); do
    if curl -fsS -m 5 "${trust[@]}" --resolve "$ADMIN_HOST:443:127.0.0.1" -o /dev/null "https://$ADMIN_HOST/api/version" 2>/dev/null; then secure=1; break; fi
    sleep 3
  done
  if [[ $secure == 1 ]]; then echo "  OK       HTTPS certificate"
  else
    echo "  MISSING  HTTPS certificate. Caddy keeps trying. Its last messages:"
    docker compose logs --no-log-prefix --tail 200 caddy | grep -E '"level":"(error|warn)"' | tail -6 | cut -c1-700 || true
    problems=1
  fi
fi
if ufw status | grep "Status: active" >/dev/null; then echo "  OK       firewall is on"
else echo "  MISSING  firewall"; problems=1; fi
if systemctl is-enabled --quiet apt-daily-upgrade.timer; then echo "  OK       automatic Ubuntu updates"
else echo "  MISSING  automatic Ubuntu updates"; problems=1; fi
echo
ufw status
docker compose ps --format 'table {{.Name}}\t{{.Status}}'

if [[ -n "$LAN" ]]; then
  LOCAL_NOTE="  Local network: http://$VM_IP:21114/_admin/"
else
  LOCAL_NOTE="  SSH tunnel:    ssh -L 21114:127.0.0.1:21114 ${SUDO_USER:-root}@$VM_IP
                 then open http://127.0.0.1:21114/_admin/"
fi
cat <<EOF

------------------------------------------------------------
Sarvdesk app settings (safe to share, the key is public)
  ID server:     $SERVER_HOST
  Relay server:  $SERVER_HOST
  API server:    $API_URL
  Key:           $PUBLIC_KEY

Admin panel:     $API_URL/_admin/
$LOCAL_NOTE
  Username:      admin
  Password:      sudo cat $PASS_FILE
                 (do not paste the password into a chat)

Never share or lose: $BASE/data/server/id_ed25519
------------------------------------------------------------
EOF
[[ $problems -eq 0 ]] || die "Something is missing. Send the output above."
if [[ -f /var/run/reboot-required ]]; then
  echo "Ubuntu needs a restart to finish updating. Run: sudo reboot"
fi
echo "All done."
