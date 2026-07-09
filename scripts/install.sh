#!/bin/bash
set -euo pipefail

REPO="DmitriyKurilenko/rapuncell"
VERSION="${1:-latest}"

OS="$(uname -s)"
ARCH="$(uname -m)"

if [ "$OS" != "Darwin" ]; then
    echo "rapuncell requires macOS"
    exit 1
fi

case "$ARCH" in
    arm64)   GOARCH="arm64" ;;
    x86_64)  GOARCH="amd64" ;;
    *)
        echo "Unsupported architecture: $ARCH"
        exit 1
        ;;
esac

if [ "$VERSION" = "latest" ]; then
    echo "Fetching latest version..."
    VERSION=$(curl -s "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
    if [ -z "$VERSION" ]; then
        echo "Could not determine latest version"
        exit 1
    fi
fi

TAG="$VERSION"
RELEASE_VERSION="${VERSION#v}"
OS_LOWER=$(printf "%s" "$OS" | tr '[:upper:]' '[:lower:]')
FILENAME="rapuncell_${RELEASE_VERSION}_${OS_LOWER}_${GOARCH}.tar.gz"
URL="https://github.com/${REPO}/releases/download/${TAG}/${FILENAME}"

echo "Downloading rapuncell ${VERSION} for ${GOARCH}..."
TMPDIR="$(mktemp -d)"
trap 'rm -rf "$TMPDIR"' EXIT
curl -fsSL "$URL" -o "$TMPDIR/$FILENAME"

tar xzf "$TMPDIR/$FILENAME" -C "$TMPDIR"

INSTALL_DIR="/usr/local/bin"
if [ ! -w "$INSTALL_DIR" ]; then
    echo "Installing to $INSTALL_DIR requires sudo."
    sudo mv "$TMPDIR/rapuncell" "$INSTALL_DIR/rapuncell"
    sudo chmod +x "$INSTALL_DIR/rapuncell"
else
    mv "$TMPDIR/rapuncell" "$INSTALL_DIR/rapuncell"
    chmod +x "$INSTALL_DIR/rapuncell"
fi

echo "rapuncell ${VERSION} installed to ${INSTALL_DIR}/rapuncell"
echo "Run: rapuncell"
