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
if [ "$VERSION" = "latest" ]; then BASE="https://github.com/$REPO/releases/latest/download"; else BASE="https://github.com/$REPO/releases/download/$VERSION"; fi
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$INSTALL_DIR"

download() {
 if command -v curl >/dev/null 2>&1; then
  curl -fsSL "$1" -o "$2"
 elif command -v wget >/dev/null 2>&1; then
  wget -q "$1" -O "$2"
 else
  echo "Install curl or wget first." >&2
  return 1
 fi
}

if download "$BASE/$ASSET" "$TMP/$ASSET"; then
 download "$BASE/checksums.txt" "$TMP/checksums.txt"
 EXPECTED="$(awk -v f="$ASSET" '$2==f || $2=="*"f {print $1}' "$TMP/checksums.txt")"
 if [ -z "$EXPECTED" ]; then echo "Checksum entry not found for $ASSET" >&2; exit 1; fi
 if command -v sha256sum >/dev/null 2>&1; then ACTUAL="$(sha256sum "$TMP/$ASSET" | awk '{print $1}')"; else ACTUAL="$(shasum -a 256 "$TMP/$ASSET" | awk '{print $1}')"; fi
 [ "$EXPECTED" = "$ACTUAL" ] || { echo "Checksum verification failed." >&2; exit 1; }
 tar -xzf "$TMP/$ASSET" -C "$TMP"
 install -m 0755 "$TMP/wazzup" "$INSTALL_DIR/wazzup"
 echo "Installed release $VERSION to $INSTALL_DIR/wazzup"
elif [ "$VERSION" = "latest" ] && command -v go >/dev/null 2>&1; then
 echo "No binary release is published yet; installing the latest source with Go."
 GOBIN="$INSTALL_DIR" go install "github.com/$REPO/cmd/wazzup@latest"
else
 echo "Could not download $ASSET. Check the release tag and your platform." >&2
 exit 1
fi
case ":$PATH:" in *":$INSTALL_DIR:"*) ;; *) echo "Add this to your shell profile: export PATH=\"$INSTALL_DIR:\$PATH\"";; esac
echo "Run: wazzup"
