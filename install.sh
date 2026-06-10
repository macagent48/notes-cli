#!/bin/sh
# Install the latest notes release binary.
# Usage: curl -fsSL https://raw.githubusercontent.com/yashvardhanarora/notes-cli/main/install.sh | sh
set -eu

REPO="yashvardhanarora/notes-cli"
INSTALL_DIR="${NOTES_INSTALL_DIR:-/usr/local/bin}"

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
  darwin|linux) ;;
  *) echo "error: unsupported OS '$os' (use the Windows zip from GitHub Releases)" >&2; exit 1 ;;
esac

arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "error: unsupported architecture '$arch'" >&2; exit 1 ;;
esac

tag=$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" |
  grep '"tag_name"' | head -1 | cut -d'"' -f4)
[ -n "$tag" ] || { echo "error: could not determine latest release" >&2; exit 1; }

url="https://github.com/$REPO/releases/download/$tag/notes_${os}_${arch}.tar.gz"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "Downloading notes $tag ($os/$arch)..."
curl -fsSL "$url" | tar -xz -C "$tmp" notes

if [ -w "$INSTALL_DIR" ]; then
  mv "$tmp/notes" "$INSTALL_DIR/notes"
else
  echo "Installing to $INSTALL_DIR (needs sudo)..."
  sudo mv "$tmp/notes" "$INSTALL_DIR/notes"
fi

echo "Installed: $("$INSTALL_DIR/notes" version)"
