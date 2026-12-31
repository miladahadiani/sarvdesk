#!/bin/bash
# Runs a complete Sarvdesk server in a throwaway system, for the test with the real Windows apps.
#   together.sh FOLDER OUT KEY    FOLDER holds the released programs. OUT gets the certificate, a sign-in and the logs.
set -Eeuo pipefail
export HOME=/root
work="$1" out="$2" name=desk.sarvsepid.ir
mkdir -p "$out" "$work"/{data,runtime,keys}
grep -q "$name" /etc/hosts || echo "127.0.0.1 $name" >> /etc/hosts
password="$(head -c 12 /dev/urandom | od -An -tx1 | tr -d ' \n')"

cd "$work"
export RUSTDESK_API_LANG=en RUSTDESK_API_GIN_TRUST_PROXY=127.0.0.1 RUSTDESK_API_APP_REQUIRE_2FA=false RUSTDESK_API_GORM_TYPE=sqlite
./apimain reset-admin-pwd "$password" >/dev/null
./apimain > "$out/api.log" 2>&1 &

cat > Caddyfile <<EOF
{
	admin off
	auto_https disable_redirects
}
$name {
	tls internal
	reverse_proxy /ws/id 127.0.0.1:21118 {
		header_up X-Real-IP {remote_host}
	}
	reverse_proxy /ws/relay 127.0.0.1:21119 {
		header_up X-Real-IP {remote_host}
	}
	reverse_proxy 127.0.0.1:21114
}
EOF
caddy run --adapter caddyfile --config Caddyfile > "$out/caddy.log" 2>&1 &

cd keys
# The apps hold the public key of the real server, whose private key stays there. So this one only
# compares it, and signs nothing.
key="$3"
export RUST_LOG=info SARVDESK_RELAY_PERMITS=127.0.0.1:21117 IP_HEADER=X-Real-IP TRUSTED_PROXY_CIDRS=127.0.0.1/32
../hbbr -k "$key" > "$out/hbbr.log" 2>&1 &
ALWAYS_USE_RELAY=Y SARVDESK_SIGN_IN_URL=http://127.0.0.1:21114/api/connect ../hbbs -k "$key" > "$out/hbbs.log" 2>&1 &

root=/root/.local/share/caddy/pki/authorities/local/root.crt
for _ in $(seq 60); do
  sleep 1
  [[ -s "$root" ]] && curl -fsS --noproxy "$name" --cacert "$root" -o /dev/null "https://$name/api/version" 2>/dev/null && break
done
curl -fsS --noproxy "$name" --cacert "$root" -H 'Content-Type: application/json' -o "$out/login.json" "https://$name/api/login" \
  -d "{\"username\":\"admin\",\"password\":\"$password\",\"id\":\"900000001\",\"uuid\":\"dXVpZA==\",\"type\":\"account\",\"deviceInfo\":{\"os\":\"Windows\",\"type\":\"client\",\"name\":\"test\"}}"
cp "$root" "$out/root.crt"
echo ready > "$out/ready"
wait
