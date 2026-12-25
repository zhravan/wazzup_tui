#!/usr/bin/env bash
set -euo pipefail

REPO="zhravan/wazzup_tui"
VERSION="${WAZZUP_VERSION:-latest}"
INSTALL_DIR="${WAZZUP_INSTALL_DIR:-$HOME/.local/bin}"
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$OS" in darwin) GOOS=darwin;; linux) GOOS=linux;; *) echo "Unsupported OS: $OS" >&2; exit 1;; esac
case "$ARCH" in x86_64|amd64) GOARCH=amd64;; arm64|aarch64) GOARCH=arm64;; *) echo "Unsupported architecture: $ARCH" >&2; exit 1;; esac
ASSET="wazzup_${GOOS}_${GOARCH}.tar.gz"
if [ "$VERSION" = "latest" ]; then
  BASE="https://github.com/$REPO/releases/latest/download"
else
  BASE="https://github.com/$REPO/releases/download/$VERSION"
fi
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
if command -v curl >/dev/null 2>&1; then curl -fsSL "$BASE/$ASSET" -o "$TMP/$ASSET"; curl -fsSL "$BASE/checksums.txt" -o "$TMP/checksums.txt"
elif command -v wget >/dev/null 2>&1; then wget -q "$BASE/$ASSET" -O "$TMP/$ASSET"; wget -q "$BASE/checksums.txt" -O "$TMP/checksums.txt"
else echo "Install curl or wget first." >&2; exit 1; fi
EXPECTED="$(awk -v f="$ASSET" '$2==f || $2=="*"f {print $1}' "$TMP/checksums.txt")"
if [ -z "$EXPECTED" ]; then echo "Checksum entry not found for $ASSET" >&2; exit 1; fi
if command -v sha256sum >/dev/null 2>&1; then ACTUAL="$(sha256sum "$TMP/$ASSET" | awk '{print $1}')"; else ACTUAL="$(shasum -a 256 "$TMP/$ASSET" | awk '{print $1}')"; fi
[ "$EXPECTED" = "$ACTUAL" ] || { echo "Checksum verification failed." >&2; exit 1; }
mkdir -p "$INSTALL_DIR"
tar -xzf "$TMP/$ASSET" -C "$TMP"
install -m 0755 "$TMP/wazzup" "$INSTALL_DIR/wazzup"
echo "Installed wazzup to $INSTALL_DIR/wazzup"
case ":$PATH:" in *":$INSTALL_DIR:"*) ;; *) echo "Add this to your shell profile: export PATH=\"$INSTALL_DIR:\$PATH\"";; esac
echo "Run: wazzup"
