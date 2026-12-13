#!/usr/bin/env bash
# Install the binaries described by .chainkit/package.sh from source or archive.
# Re-run under bash when started as `sh install.sh`; nothing above this line
# may use bash-only syntax.
if [ -z "${BASH_VERSION:-}" ]; then exec bash "$0" "$@"; fi
set -euo pipefail

fail() { echo "install.sh: $*" >&2; exit 2; }
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
root=$PWD
if [ -f "$here/.chainkit/package.sh" ]; then root=$here; fi
args=("$@")
# The package definition must be loaded before a package_install hook parses
# the remaining arguments, so find --root first.
for ((i = 0; i < ${#args[@]}; i++)); do
	if [ "${args[i]}" = --root ] && ((i + 1 < ${#args[@]})); then root=${args[i + 1]}; fi
done
root=$(cd "$root" && pwd -P)
config="$root/.chainkit/package.sh"
[ -f "$config" ] || fail "missing $config"
package_version_var=
package_strip_v=0
package_builds=()
# The package definition is trusted source code, just like the tool's build.
# shellcheck source=/dev/null
source "$config"
[[ $package_strip_v == 0 || $package_strip_v == 1 ]] || fail "invalid package_strip_v"
[[ -z $package_version_var || $package_version_var =~ ^[a-zA-Z0-9_./-]+$ ]] || fail "invalid package_version_var"
((${#package_builds[@]})) || fail "package_builds is empty"
# A package may replace the common binary selection and installation with its
# own supported interface. Its hook runs trusted repository code and sees the
# resolved root, this script's directory (here) and the original arguments.
if declare -F package_install >/dev/null; then
	package_install "${args[@]}"
	exit
fi
bindir=${PREFIX:-$HOME/.local}/bin
selected=()
while (($#)); do
	case $1 in
	--root) [ $# -ge 2 ] || fail "--root needs a directory"; root=$2; shift 2 ;;
	--bin-dir) [ $# -ge 2 ] || fail "--bin-dir needs a directory"; bindir=$2; shift 2 ;;
	--*) fail "unknown argument $1" ;;
	*) selected+=("$1"); shift ;;
	esac
done
relative_path() {
	[[ -n $1 && $1 != /* && "/$1/" != *"/../"* && "/$1/" != *"/./"* && $1 != *//* ]]
}
for item in "${package_builds[@]}"; do
	[[ $item == *=* ]] || fail "invalid build: $item"
	dest=${item%%=*}
	src=${item#*=}
	if ! relative_path "$dest" || [[ $src != ./* || $src == *".."* ]]; then fail "invalid build: $item"; fi
done
for wanted in "${selected[@]}"; do
	found=0
	for item in "${package_builds[@]}"; do
		dest=${item%%=*}
		if [ "${dest##*/}" = "$wanted" ]; then found=1; fi
	done
	((found)) || fail "unknown binary: $wanted"
done

work=$(mktemp -d "${TMPDIR:-/tmp}/chainkit-install.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
archive=1
if [ -f "$root/go.mod" ]; then archive=0; fi
if ((!archive)); then
	version=$(git -C "$root" describe --tags --always --dirty --match 'v*' 2>/dev/null || echo dev)
	if ((package_strip_v)); then version=${version#v}; fi
fi
for item in "${package_builds[@]}"; do
	dest=${item%%=*}
	src=${item#*=}
	name=${dest##*/}
	if ((${#selected[@]})); then
		found=0
		for wanted in "${selected[@]}"; do
			if [ "$name" = "$wanted" ]; then found=1; fi
		done
		((found)) || continue
	fi
	[ ! -e "$work/$name" ] || fail "duplicate binary name: $name"
	if ((archive)); then
		if [ ! -f "$root/$dest" ] || [ ! -x "$root/$dest" ]; then fail "missing executable: $dest"; fi
		cp "$root/$dest" "$work/$name"
	else
		ldflags="-s -w"
		if [ -n "$package_version_var" ]; then ldflags+=" -X $package_version_var=$version"; fi
		(cd "$root" && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "$ldflags" -o "$work/$name" "$src")
	fi
done
mkdir -p "$bindir"
for binary in "$work"/*; do
	[ -f "$binary" ] || fail "no binaries selected"
	install -m 755 "$binary" "$bindir/"
	printf 'installed %s to %s\n' "${binary##*/}" "$bindir"
done
