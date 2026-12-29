#!/bin/sh
# Installs the latest cc-statusline release on Linux and macOS.
# Set INSTALL_DIR to change the location, default is ~/.local/bin
set -eu

name=cc-statusline
url="https://github.com/MuhamedUsman/$name/releases/latest/download"
dir="${INSTALL_DIR:-$HOME/.local/bin}"

fail() {
	echo "error: $1" >&2
	exit 1
}

sha256() {
	if command -v sha256sum >/dev/null; then
		sha256sum "$1"
	else
		shasum -a 256 "$1"
	fi | cut -d ' ' -f 1
}

# wrapped in a function so a partial download of this script never runs
main() {
	os=$(uname -s)
	arch=$(uname -m)
	case "$arch" in
	x86_64 | amd64) arch=x86_64 ;;
	arm64 | aarch64) arch=arm64 ;;
	i?86) arch=i386 ;;
	*) fail "unsupported architecture: $arch" ;;
	esac
	case "$os" in
	Linux) ;;
	Darwin) arch=all ;; # universal binary
	*) fail "unsupported system: $os" ;;
	esac

	archive="${name}_${os}_${arch}.tar.gz"
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT

	echo "Downloading $archive"
	curl -fsSL -o "$tmp/$archive" "$url/$archive" || fail "could not download $url/$archive"
	curl -fsSL -o "$tmp/checksums.txt" "$url/checksums.txt" || fail "could not download the checksums"

	want=$(awk -v f="$archive" '$2 == f { print $1 }' "$tmp/checksums.txt")
	[ -n "$want" ] || fail "no checksum found for $archive"
	[ "$want" = "$(sha256 "$tmp/$archive")" ] || fail "checksum mismatch for $archive"

	tar -xzf "$tmp/$archive" -C "$tmp" "$name"
	mkdir -p "$dir"
	# move into place, so replacing a running binary works
	cp "$tmp/$name" "$dir/.$name.new"
	chmod 755 "$dir/.$name.new"
	mv -f "$dir/.$name.new" "$dir/$name"

	cat <<EOF
Installed to $dir/$name

Add this to ~/.claude/settings.json:

  "statusLine": {
    "type": "command",
    "command": "$dir/$name",
    "refreshInterval": 10
  }
EOF
}

main
