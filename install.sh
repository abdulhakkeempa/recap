#!/bin/sh
set -e

REPO="abdulhakkeempa/recap"
BIN_DIR="${RECAP_INSTALL_DIR:-/usr/local/bin}"

# ── detect OS and arch ────────────────────────────────────────────────────────
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
case "$ARCH" in
  x86_64)        ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *)
    echo "error: unsupported architecture: $ARCH" >&2
    exit 1
    ;;
esac

case "$OS" in
  linux|darwin) ;;
  *)
    echo "error: unsupported OS: $OS" >&2
    echo "On Windows, use: go install github.com/abdulhakkeempa/recap/cmd/recap@latest" >&2
    exit 1
    ;;
esac

# ── fetch latest release tag ──────────────────────────────────────────────────
echo "==> Fetching latest release..."
LATEST=$(curl -sf "https://api.github.com/repos/${REPO}/releases/latest" \
  | grep '"tag_name"' \
  | sed 's/.*"tag_name": *"v\([^"]*\)".*/\1/')

if [ -z "$LATEST" ]; then
  echo "error: could not determine latest release. Check your internet connection." >&2
  exit 1
fi

echo "==> Installing recap v${LATEST} (${OS}/${ARCH})"

# ── download and install binary ───────────────────────────────────────────────
URL="https://github.com/${REPO}/releases/download/v${LATEST}/recap_${LATEST}_${OS}_${ARCH}.tar.gz"

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

curl -fsSL "$URL" | tar -xz -C "$TMP"

if install -m 755 "$TMP/recap" "$BIN_DIR/recap" 2>/dev/null; then
  : # success
elif command -v sudo >/dev/null 2>&1; then
  echo "==> Permission denied — retrying with sudo..."
  sudo install -m 755 "$TMP/recap" "$BIN_DIR/recap"
else
  echo "error: cannot write to ${BIN_DIR}. Re-run with sufficient privileges or set RECAP_INSTALL_DIR to a writable path." >&2
  exit 1
fi

echo "==> Binary installed to ${BIN_DIR}/recap"

# ── detect shell and config file ──────────────────────────────────────────────
INIT_LINE=""
RC_FILE=""

if [ -n "$ZSH_VERSION" ] || [ "$(basename "$SHELL")" = "zsh" ]; then
  INIT_LINE='eval "$(recap init zsh)"'
  RC_FILE="$HOME/.zshrc"
elif [ -n "$BASH_VERSION" ] || [ "$(basename "$SHELL")" = "bash" ]; then
  INIT_LINE='source <(recap init bash)'
  RC_FILE="$HOME/.bashrc"
  # prefer .bash_profile on macOS
  if [ "$OS" = "darwin" ] && [ -f "$HOME/.bash_profile" ]; then
    RC_FILE="$HOME/.bash_profile"
  fi
fi

# ── add shell integration ─────────────────────────────────────────────────────
if [ -z "$RC_FILE" ]; then
  echo ""
  echo "==> Could not detect your shell. Add this line manually to your shell config:"
  echo ""
  echo '    eval "$(recap init zsh)"   # zsh'
  echo '    source <(recap init bash)  # bash'
  echo ""
else
  # check if already present to avoid duplicates
  if grep -qF "recap init" "$RC_FILE" 2>/dev/null; then
    echo "==> Shell integration already present in ${RC_FILE} — skipping."
  else
    printf '\n# recap shell integration\n%s\n' "$INIT_LINE" >> "$RC_FILE"
    echo "==> Shell integration added to ${RC_FILE}"
  fi
fi

# ── done ──────────────────────────────────────────────────────────────────────
echo ""
echo "recap v${LATEST} is ready."
echo ""
echo "  Next steps:"
echo "    1. Reload your shell:  source ${RC_FILE:-~/.zshrc}"
echo "    2. Start recording:    recap start <project>"
echo "    3. Stop recording:     recap stop"
echo "    4. Export session:     recap export <project>"
echo ""
