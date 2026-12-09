#!/usr/bin/env bash
# Test shared code and conformance, then exercise the sibling pipelines.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tools=$(cd "$root/.." && pwd)
mkdir -p "$tools/bin" "$tools/.tmp"
export PATH="$tools/bin:$PATH"

echo "== shellcheck"
shellcheck "$root/scripts/check.sh"

echo "== conformance tests"
cd "$root"
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s conformance -v

echo "== shared schema tests"
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s schema -v

echo "== Go tests"
go test -race -count=1 ./...

echo "== build rpt"
(cd "$tools/rpt" && go build -o "$tools/bin/rpt" ./cmd/rpt)
echo "== build kb"
(cd "$tools/knowledge-base" && go build -o "$tools/bin/kb" ./cmd/kb)
echo "== build nessie"
cargo build --locked --manifest-path "$tools/nessie/Cargo.toml"
install -m 0755 "$tools/nessie/target/debug/nessie" "$tools/bin/nessie"

echo "== chain tests"
cd "$root"
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s chains -v
