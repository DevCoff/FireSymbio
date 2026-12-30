# FireSymbio · Safe Manual Testing Guide

[Português (Brasil)](manual-testing.pt-BR.md) | [README](../README.md)

Use this procedure to test FireSymbio manually without risking stale binaries, mutating real projects, altering your `FIRESYMBIO_HOME`, or deleting pre-existing folders.

## Safety Guarantees

1. **Fresh build first:** Compiles `./cmd/firesymbio` into a fresh unique temporary directory before executing any command.
2. **Preserve `FIRESYMBIO_HOME`:** Saves the original value (including whether it was unset) and always restores it in `finally` / `trap`.
3. **Unique temporary directory:** Generates a unique folder (`[guid]::NewGuid()` on Windows, `mktemp -d` on Linux) and deletes only that folder.
4. **Always restore working directory:** Returns to the original directory even if a command fails, before cleaning up the temporary directory.

## Windows (PowerShell 5.1 / 7)

Run from the root of your local `FireSymbio` repository:

```powershell
$origDir  = (Get-Location).Path
$hadHome  = Test-Path Env:FIRESYMBIO_HOME
$origHome = if ($hadHome) { $env:FIRESYMBIO_HOME } else { $null }
$tmp      = Join-Path ([System.IO.Path]::GetTempPath()) ("firesymbio-manual-" + [guid]::NewGuid().ToString("N"))

try {
  $ErrorActionPreference = "Stop"
  $storeDir = Join-Path $tmp "store"
  $projDir  = Join-Path $tmp "demo-app"
  $subDir   = Join-Path $projDir "src\api"
  $bin      = Join-Path $tmp "firesymbio.exe"
  New-Item -ItemType Directory -Force -Path $storeDir, $subDir | Out-Null
  "package api" | Set-Content -LiteralPath (Join-Path $subDir "auth.go") -Encoding UTF8

  # 1) Rebuild fresh binary from current HEAD
  & go build -o $bin ./cmd/firesymbio
  if ($LASTEXITCODE -ne 0) { throw "go build failed" }

  # 2) Isolated storage
  $env:FIRESYMBIO_HOME = $storeDir

  & $bin init demo $projDir
  if ($LASTEXITCODE -ne 0) { throw "init failed" }

  # 3) Test auto-detection, list, show, context, and check from a subdirectory
  Set-Location -LiteralPath $subDir
  & $bin decide "Use HS256 cookies" --why "Legacy" --tags "security" --ref "src/api/auth.go"
  & $bin decide "Enforce EdDSA JWT" --why "Hardened auth" --tags "security,jwt" --ref "src/api/auth.go" --replaces DEC-001
  & $bin list
  & $bin list --all
  & $bin list --superseded
  & $bin list --tag security --format json
  & $bin show DEC-001
  & $bin show DEC-002 --format json
  & $bin context "Review JWT security"
  & $bin check

  # 4) Optional isolated install/uninstall check (does not touch User PATH or %LOCALAPPDATA%)
  $instDir = Join-Path $tmp "install\bin"
  Set-Location -LiteralPath $origDir
  powershell -NoProfile -ExecutionPolicy Bypass -File scripts/install.ps1 -InstallDir $instDir -BinaryPath $bin -SkipPathUpdate
  & (Join-Path $instDir "firesymbio.exe") --help | Select-Object -First 8
  powershell -NoProfile -ExecutionPolicy Bypass -File scripts/uninstall.ps1 -InstallDir $instDir -SkipPathUpdate
} finally {
  Set-Location -LiteralPath $origDir
  if ($hadHome) {
    $env:FIRESYMBIO_HOME = $origHome
  } else {
    Remove-Item Env:FIRESYMBIO_HOME -ErrorAction SilentlyContinue
  }
  if (Test-Path -LiteralPath $tmp) {
    Remove-Item -LiteralPath $tmp -Recurse -Force
  }
}
```

## Linux (POSIX `sh` / `bash`)

Run from the root of your local `FireSymbio` repository:

```sh
#!/usr/bin/env sh
set -eu

ORIG_DIR="$(pwd)"
HAD_HOME=0
ORIG_HOME=""
if [ "${FIRESYMBIO_HOME+set}" = "set" ]; then
  HAD_HOME=1
  ORIG_HOME="$FIRESYMBIO_HOME"
fi
TMP_DIR="$(mktemp -d "${TMPDIR:-/tmp}/firesymbio-manual-XXXXXX")"

cleanup() {
  cd "$ORIG_DIR" || true
  if [ "$HAD_HOME" -eq 1 ]; then
    export FIRESYMBIO_HOME="$ORIG_HOME"
  else
    unset FIRESYMBIO_HOME || true
  fi
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT INT TERM

mkdir -p "$TMP_DIR/store" "$TMP_DIR/demo-app/src/api"
printf 'package api\n' > "$TMP_DIR/demo-app/src/api/auth.go"

# 1) Rebuild fresh binary from current HEAD
BIN="$TMP_DIR/firesymbio"
go build -o "$BIN" ./cmd/firesymbio

# 2) Isolated storage
export FIRESYMBIO_HOME="$TMP_DIR/store"
"$BIN" init demo "$TMP_DIR/demo-app"

# 3) Test auto-detection, list, show, context, and check from a subdirectory
cd "$TMP_DIR/demo-app/src/api"
"$BIN" decide "Use HS256 cookies" --why "Legacy" --tags "security" --ref "src/api/auth.go"
"$BIN" decide "Enforce EdDSA JWT" --why "Hardened auth" --tags "security,jwt" --ref "src/api/auth.go" --replaces DEC-001
"$BIN" list
"$BIN" list --all
"$BIN" list --superseded
"$BIN" list --tag security --format json
"$BIN" show DEC-001
"$BIN" show DEC-002 --format json
"$BIN" context "Review JWT security"
"$BIN" check

# 4) Optional isolated install/uninstall check (does not touch ~/.local/bin or shell profiles)
cd "$ORIG_DIR"
FIRESYMBIO_INSTALL_DIR="$TMP_DIR/install/bin" FIRESYMBIO_BIN_SRC="$BIN" sh scripts/install.sh
"$TMP_DIR/install/bin/firesymbio" --help | head -n 8
FIRESYMBIO_INSTALL_DIR="$TMP_DIR/install/bin" sh scripts/uninstall.sh
```
