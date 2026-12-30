#!/usr/bin/env sh
# SPDX-License-Identifier: MPL-2.0
set -eu

SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
REPO_ROOT="$(dirname -- "$SCRIPT_DIR")"
INSTALL_DIR="${FIRESYMBIO_INSTALL_DIR:-$HOME/.local/bin}"
BIN_SRC="${FIRESYMBIO_BIN_SRC:-}"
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

mkdir -p "$INSTALL_DIR"

if [ -e "$TARGET" ] || [ -L "$TARGET" ]; then
  if [ ! -f "$MARKER" ]; then
    echo "Refusing to overwrite unknown executable at '$TARGET' (missing .firesymbio-managed marker)." >&2
    exit 1
  fi
  EXPECTED="$(tr -d '\r\n' < "$MARKER")"
  ACTUAL="sha256=$(hash_file "$TARGET")"
  if [ "$EXPECTED" != "$ACTUAL" ]; then
    echo "Refusing to overwrite modified or unknown executable at '$TARGET' (hash mismatch)." >&2
    exit 1
  fi
fi

TMP_BIN="$INSTALL_DIR/.firesymbio.tmp.$$"
trap 'rm -f "$TMP_BIN"' EXIT

if [ -n "$BIN_SRC" ]; then
  if [ ! -f "$BIN_SRC" ]; then
    echo "Provided FIRESYMBIO_BIN_SRC does not exist: $BIN_SRC" >&2
    exit 1
  fi
  cp "$BIN_SRC" "$TMP_BIN"
else
  (cd "$REPO_ROOT" && go build -o "$TMP_BIN" ./cmd/firesymbio)
fi

chmod 0755 "$TMP_BIN"
mv -f "$TMP_BIN" "$TARGET"
NEW_HASH="$(hash_file "$TARGET")"
printf 'sha256=%s\n' "$NEW_HASH" > "$MARKER"

echo "FireSymbio installed: $TARGET"
case ":${PATH:-}:" in
  *":$INSTALL_DIR:"*)
    echo "PATH status: $INSTALL_DIR is already in PATH."
    ;;
  *)
    echo "PATH note: '$INSTALL_DIR' is not in your current PATH."
    echo "Shell profiles were NOT modified automatically. Add manually if desired:"
    echo "  export PATH=\"$INSTALL_DIR:\$PATH\""
    ;;
esac
echo "Data store preserved outside install dir (FIRESYMBIO_HOME)."
