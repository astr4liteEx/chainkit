#!/usr/bin/env bash
# Format, vet and test the tool, then run chainkit's conformance runner.
set -euo pipefail
cd "$(dirname "$0")/.."

unformatted=$(gofmt -l .)
if [[ -n $unformatted ]]; then
	printf 'gofmt needed:\n%s\n' "$unformatted" >&2
	exit 1
fi

go vet ./...
go test -race -count=1 ./...

runner=${CHAINKIT_CONFORMANCE:-}
if [[ -z $runner && -f ../chainkit/conformance/conformance.py ]]; then
	runner=../chainkit/conformance/conformance.py
fi
if [[ -z $runner || ! -f $runner ]]; then
	printf 'chainkit conformance runner not found; set CHAINKIT_CONFORMANCE\n' >&2
	exit 2
fi

mkdir -p .tmp
go build -o ".tmp/__TOOL__" "./cmd/__TOOL__"
python3 "$runner" ".tmp/__TOOL__" --spec conformance/spec.json
