#!/bin/sh
# KubeFlare installer.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/raihankhan/kubeflare/main/install.sh | sh
#
# Options:
#   --version=vX.Y.Z   Install a specific version instead of "latest"
#   --no-sudo          Install to ~/.local/bin instead of /usr/local/bin
#   --dest=PATH        Override the install directory (implies --no-sudo)
#   --help             Show this message
#
# The script verifies the SHA-256 checksum of the downloaded artifact
# against the checksums.txt file published with each release.

set -e

REPO="raihankhan/kubeflare"
BINARY_NAME="kubeflare"
USE_SUDO=""
VERSION=""
DEST=""

print_help() {
    sed -n '2,15p' "$0" | sed 's/^# \{0,1\}//'
}

# --- argument parsing ---
while [ $# -gt 0 ]; do
    case "$1" in
        --version=*)
            VERSION="${1#*=}"
            shift
            ;;
        --no-sudo)
            USE_SUDO="no"
            shift
            ;;
        --dest=*)
            DEST="${1#*=}"
            USE_SUDO="no"
            shift
            ;;
        --help|-h)
            print_help
            exit 0
            ;;
        *)
            echo "Unknown argument: $1" >&2
            print_help >&2
            exit 1
            ;;
    esac
done

# --- helper functions ---
get_latest_release() {
    curl --silent --fail "https://api.github.com/repos/$REPO/releases/latest" |
        grep '"tag_name":' |
        sed -E 's/.*"([^"]+)".*/\1/'
}

detect_os() {
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    case "$OS" in
        darwin) OS="darwin" ;;
        linux) OS="linux" ;;
        *) echo "Unsupported operating system: $OS" >&2; exit 1 ;;
    esac
    echo "$OS"
}

detect_arch() {
    ARCH=$(uname -m)
    case "$ARCH" in
        x86_64) ARCH="amd64" ;;
        arm64|aarch64) ARCH="arm64" ;;
        *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
    esac
    echo "$ARCH"
}

have() { command -v "$1" >/dev/null 2>&1; }

# --- main ---
main() {
    echo "Installing KubeFlare..."

    if ! have curl; then
        echo "Error: 'curl' is required to download the binary." >&2
        exit 1
    fi
    if ! have tar; then
        echo "Error: 'tar' is required to extract the archive." >&2
        exit 1
    fi

    OS=$(detect_os)
    ARCH=$(detect_arch)
    echo "Detected OS: $OS, Architecture: $ARCH"

    if [ -z "$VERSION" ]; then
        RELEASE_TAG=$(get_latest_release)
        if [ -z "$RELEASE_TAG" ]; then
            echo "Could not find the latest release tag for $REPO." >&2
            echo "Use --version=vX.Y.Z to install a specific release." >&2
            exit 1
        fi
        VERSION=$(echo "$RELEASE_TAG" | sed 's/^release-v//')
        RELEASE_TAG="release-v$VERSION"
    else
        RELEASE_TAG="release-v$VERSION"
    fi
    echo "Installing version: $VERSION"

    if [ -z "$DEST" ]; then
        if [ -n "$USE_SUDO" ]; then
            DEST="$HOME/.local/bin"
        else
            DEST="/usr/local/bin"
        fi
    fi

    ASSET="${BINARY_NAME}_${VERSION}_${OS}_${ARCH}.tar.gz"
    DOWNLOAD_URL="https://github.com/$REPO/releases/download/$RELEASE_TAG/$ASSET"
    CHECKSUMS_URL="https://github.com/$REPO/releases/download/$RELEASE_TAG/checksums.txt"
    echo "Downloading from: $DOWNLOAD_URL"

    TMP_DIR=$(mktemp -d)
    trap 'rm -rf "$TMP_DIR"' EXIT
    cd "$TMP_DIR"

    if ! curl -L --fail --silent --show-error -o "$ASSET" "$DOWNLOAD_URL"; then
        echo "Error: download failed. Check the version and try again." >&2
        exit 1
    fi

    # Verify checksum when available (best-effort).
    if curl -L --fail --silent --show-error -o checksums.txt "$CHECKSUMS_URL"; then
        if have sha256sum; then
            EXPECTED=$(grep " $ASSET\$" checksums.txt | awk '{print $1}')
            if [ -n "$EXPECTED" ]; then
                ACTUAL=$(sha256sum "$ASSET" | awk '{print $1}')
                if [ "$EXPECTED" != "$ACTUAL" ]; then
                    echo "Error: checksum mismatch!" >&2
                    echo "  expected: $EXPECTED" >&2
                    echo "  actual:   $ACTUAL" >&2
                    exit 1
                fi
                echo "Checksum verified."
            else
                echo "Warning: no checksum entry for $ASSET, skipping verification." >&2
            fi
        else
            echo "Warning: 'sha256sum' not available, skipping verification." >&2
        fi
    else
        echo "Warning: no checksums.txt published, skipping verification." >&2
    fi

    tar -xzf "$ASSET"

    # The archive may or may not include a top-level directory.
    EXTRACTED_BINARY=""
    if [ -f "$BINARY_NAME" ]; then
        EXTRACTED_BINARY="$BINARY_NAME"
    else
        SEARCH_PATH=$(find . -type f -name "$BINARY_NAME" -print -quit)
        if [ -n "$SEARCH_PATH" ]; then
            EXTRACTED_BINARY="$SEARCH_PATH"
        fi
    fi

    if [ -z "$EXTRACTED_BINARY" ]; then
        echo "Error: '$BINARY_NAME' binary not found in archive." >&2
        exit 1
    fi

    mkdir -p "$DEST"
    if [ -n "$USE_SUDO" ] || [ ! -w "$DEST" ]; then
        if ! have sudo; then
            echo "Error: $DEST is not writable and 'sudo' is unavailable." >&2
            echo "Re-run with --no-sudo to install to ~/.local/bin." >&2
            exit 1
        fi
        echo "Installing to $DEST (sudo)..."
        sudo install -m 0755 "$EXTRACTED_BINARY" "$DEST/$BINARY_NAME"
    else
        echo "Installing to $DEST..."
        install -m 0755 "$EXTRACTED_BINARY" "$DEST/$BINARY_NAME"
    fi

    echo
    echo "KubeFlare $VERSION installed to $DEST/$BINARY_NAME"
    case ":$PATH:" in
        *":$DEST:"*) echo "Run 'kubeflare' to start." ;;
        *) echo "Add $DEST to your PATH to run 'kubeflare' from anywhere." ;;
    esac
}

main "$@"
