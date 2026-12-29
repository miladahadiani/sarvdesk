#!/usr/bin/env bash
# Builds Sarvdesk's ID server and relay: the official RustDesk server with our two patches.
# Usage: build.sh FOLDER [TARGET]
set -Eeuo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
COMMIT=27dc6db47ff64aa03e8cfafdefcae7bb5ecd2441
TARGET="${2:-x86_64-unknown-linux-musl}"
git clone -q --filter=blob:none https://github.com/rustdesk/rustdesk-server.git "$1"
cd "$1"
git checkout -q "$COMMIT"
git submodule update -q --init
git apply "$HERE/idserver.patch"
git -C libs/hbb_common apply "$HERE/protocol.patch"
cargo test --release --locked
cargo build --release --locked --target "$TARGET" --bin hbbs --bin hbbr
python3 "$HERE/test_idserver.py" "target/$TARGET/release/hbbs" "target/$TARGET/release/hbbr" libs/hbb_common/protos/rendezvous.proto
