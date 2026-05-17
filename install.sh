#!/bin/sh
# picocrawl installer.
#   curl -fsSL https://raw.githubusercontent.com/andreahlert/picocrawl/master/install.sh | sh
#
# Env overrides:
#   PICOCRAWL_VERSION       release tag to install (default: latest)
#   PICOCRAWL_INSTALL_DIR   target directory (default: /usr/local/bin, else ~/.local/bin)
set -eu

REPO="andreahlert/picocrawl"

err() { echo "install: $*" >&2; exit 1; }

os=$(uname -s)
case "$os" in
	Linux)  os=linux ;;
	Darwin) os=darwin ;;
	*) err "unsupported OS '$os'; download a binary from https://github.com/$REPO/releases" ;;
esac

arch=$(uname -m)
case "$arch" in
	x86_64|amd64)  arch=amd64 ;;
	aarch64|arm64) arch=arm64 ;;
	*) err "unsupported architecture '$arch'" ;;
esac

version=${PICOCRAWL_VERSION:-latest}
archive="picocrawl_${os}_${arch}.tar.gz"
if [ "$version" = latest ]; then
	base="https://github.com/$REPO/releases/latest/download"
else
	base="https://github.com/$REPO/releases/download/$version"
fi

dl() {
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL "$1" -o "$2"
	elif command -v wget >/dev/null 2>&1; then
		wget -qO "$2" "$1"
	else
		err "need curl or wget"
	fi
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "install: downloading $archive ($version)"
dl "$base/$archive" "$tmp/$archive" || err "download failed; check that release '$version' exists"
dl "$base/checksums.txt" "$tmp/checksums.txt" || err "could not fetch checksums.txt"

echo "install: verifying checksum"
want=$(grep " $archive\$" "$tmp/checksums.txt" | awk '{print $1}')
[ -n "$want" ] || err "no checksum entry for $archive"
if command -v sha256sum >/dev/null 2>&1; then
	got=$(sha256sum "$tmp/$archive" | awk '{print $1}')
elif command -v shasum >/dev/null 2>&1; then
	got=$(shasum -a 256 "$tmp/$archive" | awk '{print $1}')
else
	err "need sha256sum or shasum"
fi
[ "$want" = "$got" ] || err "checksum mismatch (want $want, got $got)"

tar -xzf "$tmp/$archive" -C "$tmp" picocrawl || err "extract failed"

if [ -n "${PICOCRAWL_INSTALL_DIR:-}" ]; then
	dir=$PICOCRAWL_INSTALL_DIR
elif [ -w /usr/local/bin ]; then
	dir=/usr/local/bin
else
	dir="$HOME/.local/bin"
fi
mkdir -p "$dir"
install -m 0755 "$tmp/picocrawl" "$dir/picocrawl"

echo "install: picocrawl installed to $dir/picocrawl"
case ":$PATH:" in
	*":$dir:"*) ;;
	*) echo "install: note: $dir is not on your PATH; add it to use 'picocrawl' directly" ;;
esac
