#!/usr/bin/env bash
# The developer/integration gate: the shared check, then the sibling builds
# and chains. Consumers call conformance/conformance.py directly and never this
# script, so a consumer's check cannot recurse into chainkit's check.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
tools=$(cd "$root/.." && pwd)
mkdir -p "$tools/bin" "$tools/.tmp"
export PATH="$tools/bin:$PATH"

"$root/scripts/check.sh"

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
