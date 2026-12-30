#!/usr/bin/env sh
# SPDX-License-Identifier: MPL-2.0
set -eu

INSTALL_DIR="${FIRESYMBIO_INSTALL_DIR:-$HOME/.local/bin}"
TARGET="$INSTALL_DIR/firesymbio"
MARKER="$INSTALL_DIR/.firesymbio-managed"

hash_file() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  else
    echo "Error: sha256sum or shasum is required." >&2
    exit 1
  fi
}

if [ -e "$TARGET" ] || [ -L "$TARGET" ]; then
  if [ ! -f "$MARKER" ]; then
    echo "Refusing to remove unknown executable at '$TARGET' (missing .firesymbio-managed marker)." >&2
    exit 1
  fi
  EXPECTED="$(tr -d '\r\n' < "$MARKER")"
  ACTUAL="sha256=$(hash_file "$TARGET")"
  if [ "$EXPECTED" != "$ACTUAL" ]; then
    echo "Refusing to remove modified or unknown executable at '$TARGET' (hash mismatch)." >&2
    exit 1
  fi
  rm -f "$TARGET"
fi

rm -f "$MARKER"
echo "FireSymbio uninstalled from: $INSTALL_DIR"
echo "User data in FIRESYMBIO_HOME was preserved."
