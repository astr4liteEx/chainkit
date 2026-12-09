#!/usr/bin/env bash
# Test shared code and conformance, then exercise the sibling pipelines.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tools=$(cd "$root/.." && pwd)
mkdir -p "$tools/bin" "$tools/.tmp"
export PATH="$tools/bin:$PATH"

echo "== shellcheck"
shellcheck "$root/scripts/check.sh" "$root/scripts/release.sh" "$root/scripts/install.sh"

echo "== packaging tests"
PYTHONDONTWRITEBYTECODE=1 python3 "$root/scripts/test_release.py"
PYTHONDONTWRITEBYTECODE=1 python3 "$root/scripts/test_release_umask.py"

echo "== conformance tests"
cd "$root"
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s conformance -v

echo "== shared schema tests"
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s schema -v

echo "== Go tests"
go test -race -count=1 ./...

echo "== TUI tests"
(cd "$root/tui" && go test -race -count=1 ./...)

echo "== build rpt"
(cd "$tools/rpt" && go build -o "$tools/bin/rpt" ./cmd/rpt)
echo "== build kb"
(cd "$tools/knowledge-base" && go build -o "$tools/bin/kb" ./cmd/kb)
echo "== build nessie"
(cd "$tools/nessie" && go build -o "$tools/bin/nessie" ./cmd/nessie)
echo "== build inventory"
(cd "$tools/inventory" && go build -o "$tools/bin/inventory" ./cmd/inventory)
echo "== build assetcycle"
(cd "$tools/assetcycle" && go build -o "$tools/bin/assetcycle" ./cmd/assetcycle)

echo "== chain tests"
cd "$root"
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s chains -v
