#!/usr/bin/env bash
set -euo pipefail

REPO="arturcarvalho/roost"
BIN="$HOME/.local/bin/roost"

# Detect OS
case "$(uname -s)" in
  Linux)  os="linux" ;;
  Darwin) os="darwin" ;;
  *) echo "Unsupported OS: $(uname -s)"; exit 1 ;;
esac

# Detect arch
case "$(uname -m)" in
  x86_64)          arch="amd64" ;;
  arm64|aarch64)   arch="arm64" ;;
  *) echo "Unsupported arch: $(uname -m)"; exit 1 ;;
esac

# Fetch latest release tag
tag=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" \
  | grep '"tag_name"' | cut -d'"' -f4)

if [ -z "$tag" ]; then
  echo "Could not fetch latest release tag."
  exit 1
fi

url="https://github.com/${REPO}/releases/download/${tag}/roost-${os}-${arch}.tar.gz"

echo "Installing roost ${tag} (${os}/${arch})..."

mkdir -p "$HOME/.local/bin"
curl -fsSL "$url" | tar xz -C "$HOME/.local/bin" roost
chmod +x "$BIN"

echo "✓ roost installed to $BIN"

# Remind user to add ~/.local/bin to PATH if needed
if ! echo "$PATH" | grep -q "$HOME/.local/bin"; then
  echo ""
  echo "Add this to your shell config:"
  echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
fi
