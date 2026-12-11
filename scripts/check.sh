#!/usr/bin/env bash
# Test shared code and the conformance runner. Sibling applications and the
# chain integration belong to scripts/check-dev.sh, so a consumer's check can
# run the shared runner without recursing here.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$root/.tmp"

echo "== shellcheck"
shellcheck "$root/scripts/check.sh" "$root/scripts/check-dev.sh" \
	"$root/scripts/release.sh" "$root/scripts/install.sh"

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

echo "shared checks passed; run scripts/check-dev.sh for the sibling pipelines"
