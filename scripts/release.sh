#!/usr/bin/env bash
# Build reproducible Linux archives from a tool's .chainkit/package.sh.
set -euo pipefail

fail() { echo "release.sh: $*" >&2; exit 2; }
root=$PWD
output=
snapshot=0
images=0
while (($#)); do
	case $1 in
	--root) [ $# -ge 2 ] || fail "--root needs a directory"; root=$2; shift 2 ;;
	--output) [ $# -ge 2 ] || fail "--output needs a directory"; output=$2; shift 2 ;;
	--snapshot) snapshot=1; shift ;;
	--images) images=1; shift ;;
	*) fail "unknown argument $1" ;;
	esac
done
# Archive bytes must not depend on the caller's umask.
umask 022
root=$(cd "$root" && pwd -P)
script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
config="$root/.chainkit/package.sh"
[ -f "$config" ] || fail "missing $config"
cd "$root"

package_name=
package_version_var=
package_strip_v=0
package_builds=()
package_files=()
# The package definition is trusted source code, just like the tool's build.
# shellcheck source=/dev/null
source "$config"
[[ $package_name =~ ^[a-z0-9][a-z0-9-]*$ ]] || fail "invalid package_name"
[[ $package_strip_v == 0 || $package_strip_v == 1 ]] || fail "invalid package_strip_v"
[[ -z $package_version_var || $package_version_var =~ ^[a-zA-Z0-9_./-]+$ ]] || fail "invalid package_version_var"
((${#package_builds[@]})) || fail "package_builds is empty"

relative_path() {
	[[ -n $1 && $1 != /* && "/$1/" != *"/../"* && "/$1/" != *"/./"* && $1 != *//* ]]
}
for item in "${package_builds[@]}"; do
	[[ $item == *=* ]] || fail "invalid build: $item"
	dest=${item%%=*}
	src=${item#*=}
	if ! relative_path "$dest" || [[ $src != ./* || $src == *".."* ]]; then fail "invalid build: $item"; fi
	[[ $dest != install.sh && $dest != .chainkit && $dest != .chainkit/* ]] || fail "reserved archive path: $dest"
done
for item in "${package_files[@]}"; do
	[[ $item == *=* ]] || fail "invalid file: $item"
	src=${item%%=*}
	dest=${item#*=}
	if ! relative_path "$src" || ! relative_path "$dest"; then fail "invalid file: $item"; fi
	[[ $dest != install.sh && $dest != .chainkit && $dest != .chainkit/* ]] || fail "reserved archive path: $dest"
done

if ((snapshot)); then
	tag=snapshot
else
	[ -z "$(git status --porcelain)" ] || fail "working tree has changes"
	tag=$(git describe --tags --exact-match --match 'v*' HEAD 2>/dev/null) || fail "HEAD is not on a v* tag"
	[[ $tag =~ ^v[0-9][a-zA-Z0-9.+-]*$ ]] || fail "invalid release tag: $tag"
fi
version=$tag
if ((package_strip_v)); then version=${version#v}; fi
if declare -F package_validate >/dev/null; then package_validate "$tag" "$version" "$snapshot"; fi
epoch=$(git log -1 --format=%ct HEAD)
output=${output:-"$root/dist"}
mkdir -p "$output"
output=$(cd "$output" && pwd -P)
names=()
for arch in amd64 arm64; do names+=("${package_name}_${version}_linux_${arch}.tar.gz"); done
for name in "${names[@]}" SHA256SUMS; do
	if [ -e "$output/$name" ] || [ -L "$output/$name" ]; then fail "output already exists: $output/$name"; fi
done

# Stage on the output filesystem, so the no-clobber hard links below work.
work=$(mktemp -d "$output/.chainkit-release.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/out"
for arch in amd64 arm64; do
	name="${package_name}_${version}_linux_${arch}"
	stage="$work/$name"
	mkdir -p "$stage/.chainkit"
	for item in "${package_builds[@]}"; do
		dest=${item%%=*}
		src=${item#*=}
		[ ! -e "$stage/$dest" ] || fail "duplicate archive path: $dest"
		mkdir -p "$(dirname "$stage/$dest")"
		ldflags="-s -w -buildid="
		if [ -n "$package_version_var" ]; then ldflags+=" -X $package_version_var=$version"; fi
		CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath -ldflags "$ldflags" -o "$stage/$dest" "$src"
		chmod 755 "$stage/$dest"
	done
	for item in "${package_files[@]}"; do
		src=${item%%=*}
		dest=${item#*=}
		[ -e "$root/$src" ] || fail "missing package file: $src"
		[ ! -e "$stage/$dest" ] || fail "duplicate archive path: $dest"
		mkdir -p "$(dirname "$stage/$dest")"
		cp -a "$root/$src" "$stage/$dest"
	done
	install -m 644 "$config" "$stage/.chainkit/package.sh"
	# Not executable: archive installers must not be mistaken for tool binaries.
	install -m 644 "$script_dir/install.sh" "$stage/install.sh"
	if declare -F package_stage >/dev/null; then package_stage "$stage" "$tag" "$version" "$arch"; fi
	tar -C "$work" --sort=name --mtime="@$epoch" --owner=0 --group=0 --numeric-owner \
		--format=gnu -cf - "$name" | gzip -n -9 >"$work/out/$name.tar.gz"
done
(
	cd "$work/out"
	sha256sum "${names[@]}" >SHA256SUMS
)
for name in "${names[@]}" SHA256SUMS; do
	# Refuse to replace a file created while the build was running.
	ln "$work/out/$name" "$output/$name" || fail "could not create $output/$name"
done
if ((images)); then
	declare -F package_images >/dev/null || fail "$package_name does not support --images"
	package_images "$tag" "$version"
fi
printf 'release.sh: built %s in %s\n' "$version" "$output"
