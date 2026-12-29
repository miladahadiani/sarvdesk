#!/usr/bin/env bash
# Builds Sarvdesk's ID server and relay: the official RustDesk server with our two patches.
# Needs Rust and Docker. Usage: build.sh NEW_FOLDER   The programs are in NEW_FOLDER/static/release
set -Eeuo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
COMMIT=27dc6db47ff64aa03e8cfafdefcae7bb5ecd2441
git clone -q --filter=blob:none https://github.com/rustdesk/rustdesk-server.git "$1"
cd "$1"
git checkout -q "$COMMIT"
git submodule update -q --init
git apply "$HERE/idserver.patch"
git -C libs/hbb_common apply "$HERE/protocol.patch"
cargo test --release --locked
# Alpine links everything into the program, so it runs in any image.
docker run --rm -v "$PWD:/src" -w /src -e OPENSSL_STATIC=1 -e CARGO_TARGET_DIR=/src/static rust:1-alpine \
  sh -c "apk add -q musl-dev openssl-dev openssl-libs-static pkgconf perl make git && cargo build --release --locked --bin hbbs --bin hbbr"
python3 "$HERE/test_idserver.py" static/release/hbbs static/release/hbbr libs/hbb_common/protos/rendezvous.proto
