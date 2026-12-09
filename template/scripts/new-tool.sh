#!/usr/bin/env bash
# Instantiate chainkit/template as a new tool repository.
set -euo pipefail

usage() {
	cat >&2 <<'EOF'
usage: new-tool.sh <target-dir> <module-path> [tool-name]

Creates <target-dir> from chainkit/template, fills in the placeholders and
points the new module's chainkit replace at this checkout. The tool name
defaults to the target folder's name.
EOF
}

die() {
	printf 'new-tool: %s\n' "$*" >&2
	exit 1
}

target=${1:-}
module=${2:-}
tool=${3:-}
if [[ -z $target || -z $module ]]; then
	usage
	exit 2
fi
if [[ -z $tool ]]; then
	tool=$(basename "$target")
fi
if [[ ! $tool =~ ^[a-z][a-z0-9-]*$ ]]; then
	die "tool name must be lowercase letters, digits and hyphens: $tool"
fi
if [[ $module =~ [[:space:]] ]]; then
	die "module path must not contain whitespace"
fi
if [[ -e $target && -n $(ls -A "$target") ]]; then
	die "target exists and is not empty: $target"
fi

chainkit=$(cd "$(dirname "$0")/../.." && pwd)
template=$chainkit/template
[[ -f $template/README.md ]] || die "template not found under $chainkit"

mkdir -p "$target"
target=$(cd "$target" && pwd)
relative=$(realpath --relative-to="$target" "$chainkit")
cp -a "$template/." "$target/"
rm -f "$target/scripts/new-tool.sh"
mv "$target/cmd/__TOOL__" "$target/cmd/$tool"

while IFS= read -r file; do
	sed -i \
		-e "s|__TOOL__|$tool|g" \
		-e "s|__MODULE__|$module|g" \
		-e "s|__CHAINKIT__|$relative|g" \
		"$file"
done < <(grep -rlI -e '__TOOL__' -e '__MODULE__' -e '__CHAINKIT__' "$target")

if grep -rqI -e '__TOOL__' -e '__MODULE__' -e '__CHAINKIT__' "$target"; then
	die "placeholders remain in $target"
fi

printf 'Created %s in %s\n' "$tool" "$target"
printf 'Next: cd %s && go mod tidy && scripts/check.sh\n' "$target"
