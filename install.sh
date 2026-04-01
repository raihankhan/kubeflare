#!/bin/sh

set -e

# Configuration
REPO="raihankhan/kubeflare"
INSTALL_DIR="/usr/local/bin"
BINARY_NAME="kubeflare"

# --- Helper Functions ---
get_latest_release() {
    curl --silent "https://api.github.com/repos/$REPO/releases/latest" | # Get latest release from GitHub api
    grep '"tag_name":' |                                            # Get tag line
    sed -E 's/.*"([^"]+)".*/\1/'                                    # Pluck JSON value
}

detect_os() {
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    case "$OS" in
        darwin) OS="darwin" ;;
        linux) OS="linux" ;;
        *) echo "Unsupported operating system: $OS"; exit 1 ;;
    esac
    echo "$OS"
}

detect_arch() {
    ARCH=$(uname -m)
    case "$ARCH" in
        x86_64) ARCH="amd64" ;;
        arm64) ARCH="arm64" ;;
        *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
    esac
    echo "$ARCH"
}

# --- Main Installation Logic ---
main() {
    echo "Starting KubeFlare installation..."

    # Detect OS and Architecture
    OS=$(detect_os)
    ARCH=$(detect_arch)
    echo "Detected OS: $OS, Architecture: $ARCH"

    # Get latest release version
    RELEASE_TAG=$(get_latest_release)
    if [ -z "$RELEASE_TAG" ]; then
        echo "Could not find the latest release tag for $REPO."
        echo "Please ensure there is at least one 'release-vX.Y.Z' tag on the repository."
        exit 1
    fi
    echo "Latest release: $RELEASE_TAG"

    # Construct download URL
    VERSION=$(echo "$RELEASE_TAG" | sed 's/release-v//') # Extract version number
    DOWNLOAD_URL="https://github.com/$REPO/releases/download/$RELEASE_TAG/${BINARY_NAME}_${VERSION}_${OS}_${ARCH}.tar.gz"
    echo "Downloading from: $DOWNLOAD_URL"

    # Create a temporary directory
    TMP_DIR=$(mktemp -d)
    echo "Using temporary directory: $TMP_DIR"

    # Download and extract
    echo "Downloading KubeFlare binary..."
    curl -L "$DOWNLOAD_URL" | tar -xz -C "$TMP_DIR"

    # Find the binary inside the extracted folder (it might be in a subdir)
    EXTRACTED_BINARY=""
    if [ -f "$TMP_DIR/$BINARY_NAME" ]; then
        EXTRACTED_BINARY="$TMP_DIR/$BINARY_NAME"
    else
        # Search for the binary within the extracted contents
        SEARCH_PATH=$(find "$TMP_DIR" -type f -name "$BINARY_NAME" | head -n 1)
        if [ -f "$SEARCH_PATH" ]; then
            EXTRACTED_BINARY="$SEARCH_PATH"
        fi
    fi

    if [ -z "$EXTRACTED_BINARY" ]; then
        echo "Error: Could not find '$BINARY_NAME' executable in the downloaded archive."
        rm -rf "$TMP_DIR"
        exit 1
    fi

    echo "Moving '$BINARY_NAME' to $INSTALL_DIR (requires sudo)..."
    sudo mv "$EXTRACTED_BINARY" "$INSTALL_DIR/$BINARY_NAME"
    sudo chmod +x "$INSTALL_DIR/$BINARY_NAME"

    # Clean up
    rm -rf "$TMP_DIR"
    echo "Cleaned up temporary files."

    echo "KubeFlare $VERSION installed successfully to $INSTALL_DIR/$BINARY_NAME!"
    echo "You can now run 'kubeflare' from your terminal."
}

main "$@"