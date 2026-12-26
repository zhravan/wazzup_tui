#!/usr/bin/env bash
set -euo pipefail

REPO="zhravan/wazzup_tui"
VERSION="${WAZZUP_VERSION:-latest}"
INSTALL_DIR="${WAZZUP_INSTALL_DIR:-$HOME/.local/bin}"
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$OS" in
  darwin) GOOS=darwin ;;
  linux) GOOS=linux ;;
  *) echo "Unsupported OS: $OS" >&2; exit 1 ;;
esac
case "$ARCH" in
  x86_64|amd64) GOARCH=amd64 ;;
  arm64|aarch64) GOARCH=arm64 ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

ASSET="wazzup_${GOOS}_${GOARCH}.tar.gz"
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

install_from_source() {
  if ! command -v go >/dev/null 2>&1; then
    echo "No published binary release is available and Go is not installed." >&2
    echo "Install Go 1.26+ and rerun, or see https://github.com/$REPO/releases." >&2
    exit 1
  fi
  echo "No published binary release found. Installing from source with Go..."
  GOBIN="$INSTALL_DIR" go install "github.com/$REPO/cmd/wazzup@latest"
}

if [ "$VERSION" = "latest" ]; then
  BASE="https://github.com/$REPO/releases/latest/download"
  RELEASE_API="https://api.github.com/repos/$REPO/releases/latest"
  # Avoid a noisy 404 when the repository has not published its first release.
  if ! download "$RELEASE_API" "$TMP/release.json" 2>/dev/null; then
    install_from_source
    case ":$PATH:" in
      *":$INSTALL_DIR:"*) ;;
      *) echo "Add this to your shell profile: export PATH=\"$INSTALL_DIR:\$PATH\"" ;;
    esac
    echo "Run: wazzup"
    exit 0
  fi
else
  BASE="https://github.com/$REPO/releases/download/$VERSION"
fi

if ! download "$BASE/$ASSET" "$TMP/$ASSET"; then
  echo "Release $VERSION exists, but its $ASSET asset could not be downloaded." >&2
  echo "Check supported platforms and assets at https://github.com/$REPO/releases." >&2
  exit 1
fi
if ! download "$BASE/checksums.txt" "$TMP/checksums.txt"; then
  echo "Release checksum file is missing; refusing to install an unverified binary." >&2
  exit 1
fi

# Normalize CRLF and accept both sha256sum's text and binary filename markers.
EXPECTED="$(tr -d '\r' < "$TMP/checksums.txt" | awk -v f="$ASSET" '$2==f || $2=="*"f {print tolower($1); exit}')"
if [ -z "$EXPECTED" ]; then
  echo "Checksum entry not found for $ASSET in the release checksum file." >&2
  echo "Available entries:" >&2
  cat "$TMP/checksums.txt" >&2
  exit 1
fi
if ! printf '%s' "$EXPECTED" | grep -Eq '^[a-f0-9]{64}
tar -xzf "$TMP/$ASSET" -C "$TMP"
install -m 0755 "$TMP/wazzup" "$INSTALL_DIR/wazzup"
echo "Installed release $VERSION to $INSTALL_DIR/wazzup"

case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) echo "Add this to your shell profile: export PATH=\"$INSTALL_DIR:\$PATH\"" ;;
esac
echo "Run: wazzup"
; then
  echo "Invalid SHA-256 checksum entry for $ASSET: $EXPECTED" >&2
  exit 1
fi
if command -v sha256sum >/dev/null 2>&1; then
  ACTUAL="$(sha256sum "$TMP/$ASSET" | awk '{print tolower($1)}')"
else
  ACTUAL="$(shasum -a 256 "$TMP/$ASSET" | awk '{print tolower($1)}')"
fi
if [ "$EXPECTED" != "$ACTUAL" ]; then
  echo "Checksum verification failed for $ASSET ($GOOS/$GOARCH)." >&2
  echo "Expected: $EXPECTED" >&2
  echo "Actual:   $ACTUAL" >&2
  echo "The release asset and checksum file may be out of sync. Please retry shortly or report these values." >&2
  exit 1
fi

tar -xzf "$TMP/$ASSET" -C "$TMP"
install -m 0755 "$TMP/wazzup" "$INSTALL_DIR/wazzup"
echo "Installed release $VERSION to $INSTALL_DIR/wazzup"

case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *) echo "Add this to your shell profile: export PATH=\"$INSTALL_DIR:\$PATH\"" ;;
esac
echo "Run: wazzup"
