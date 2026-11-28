#!/bin/sh
# Install jet from a GitHub release.
#
#   curl -fsSL https://raw.githubusercontent.com/twanvanparidon/jet/main/install.sh | sh
#
# Environment:
#   JET_VERSION      version to install, like v0.1.0 (default: latest release)
#   JET_INSTALL_DIR  where to put the binary (default: ~/.local/bin)
#   JET_RELEASE_URL  base URL of the releases (default: GitHub; used by tests)
#
# See docs/reference/install.md.
set -eu

repo="twanvanparidon/jet"
release_url="${JET_RELEASE_URL:-https://github.com/$repo/releases}"
install_dir="${JET_INSTALL_DIR:-$HOME/.local/bin}"

say() { printf 'jet: %s\n' "$*" >&2; }
fail() { say "$*"; exit 1; }

fetch() { # fetch URL [FILE]
  if command -v curl >/dev/null 2>&1; then
    if [ $# -eq 2 ]; then curl -fsSL -o "$2" "$1"; else curl -fsSL "$1"; fi
  elif command -v wget >/dev/null 2>&1; then
    if [ $# -eq 2 ]; then wget -qO "$2" "$1"; else wget -qO- "$1"; fi
  else
    fail "needs curl or wget"
  fi
}

# The tag GitHub's /latest URL redirects to, without the API's rate limit.
latest_version() {
  if command -v curl >/dev/null 2>&1; then
    url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$release_url/latest")
  else
    url=$(wget -S --spider "$release_url/latest" 2>&1 | sed -n 's/^ *Location: //p' | tail -n 1)
  fi
  tag=${url##*/}
  case "$tag" in
    v*) printf '%s\n' "$tag" ;;
    *) fail "could not find the latest release at $release_url/latest" ;;
  esac
}

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) fail "unsupported system $(uname -s); jet runs on macOS and Linux" ;;
esac
case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) fail "unsupported architecture $(uname -m)" ;;
esac

version="${JET_VERSION:-$(latest_version)}"
case "$version" in v*) ;; *) version="v$version" ;; esac
# Must match name_template in .goreleaser.yaml.
archive="jet_${version#v}_${os}_${arch}.tar.gz"
base="$release_url/download/$version"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

say "downloading jet $version for $os/$arch"
fetch "$base/$archive" "$tmp/$archive" || fail "could not download $base/$archive"
fetch "$base/checksums.txt" "$tmp/checksums.txt" || fail "could not download $base/checksums.txt"

want=$(awk -v f="$archive" '$2 == f { print $1 }' "$tmp/checksums.txt")
[ -n "$want" ] || fail "$archive is not in checksums.txt"
if command -v sha256sum >/dev/null 2>&1; then
  got=$(sha256sum "$tmp/$archive" | awk '{ print $1 }')
else
  got=$(shasum -a 256 "$tmp/$archive" | awk '{ print $1 }')
fi
[ "$got" = "$want" ] || fail "checksum mismatch for $archive: got $got, want $want"

tar -xzf "$tmp/$archive" -C "$tmp" jet
mkdir -p "$install_dir"
install -m 0755 "$tmp/jet" "$install_dir/jet"
say "installed $("$install_dir/jet" --version) to $install_dir/jet"

case ":$PATH:" in
  *":$install_dir:"*) ;;
  *) say "$install_dir is not on your PATH; add it, for example: export PATH=\"$install_dir:\$PATH\"" ;;
esac
if ! command -v task >/dev/null 2>&1; then
  say "jet runs go-task, which is not installed: https://taskfile.dev/installation"
fi
