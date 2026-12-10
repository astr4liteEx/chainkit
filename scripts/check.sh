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

echo "== build report"
(cd "$tools/report" && go build -o "$tools/bin/report" ./cmd/report)
echo "== build knowledgebase"
(cd "$tools/knowledgebase" && go build -o "$tools/bin/knowledgebase" ./cmd/knowledgebase)
echo "== build scanparse"
(cd "$tools/scanparse" && go build -o "$tools/bin/scanparse" ./cmd/scanparse)
echo "== build assetlist"
(cd "$tools/assetlist" && go build -o "$tools/bin/assetlist" ./cmd/assetlist)
echo "== build assetcheck"
(cd "$tools/assetcheck" && go build -o "$tools/bin/assetcheck" ./cmd/assetcheck)

echo "== chain tests"
cd "$root"
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s chains -v
