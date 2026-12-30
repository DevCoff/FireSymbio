# FireSymbio · Guia Seguro de Testes Manuais

[English](manual-testing.md) | [README](../README.pt-BR.md)

Use este procedimento para testar o FireSymbio manualmente sem risco de executar binários desatualizados, alterar projetos reais, sobrescrever seu `FIRESYMBIO_HOME` ou apagar pastas preexistentes.

## Garantias de Segurança

1. **Recompilação obrigatória antes dos testes:** Compila `./cmd/firesymbio` em uma pasta temporária exclusiva antes de executar qualquer comando.
2. **Preservação de `FIRESYMBIO_HOME`:** Salva o valor original (incluindo se a variável não estava definida) e restaura sempre via `try/finally` ou `trap`.
3. **Diretório temporário exclusivo:** Cria uma pasta única (`[guid]::NewGuid()` no Windows, `mktemp -d` no Linux) e remove exclusivamente essa pasta.
4. **Restauração do diretório de trabalho:** Retorna ao diretório original mesmo em caso de erro, antes de limpar a pasta temporária.

## Windows (PowerShell 5.1 / 7)

Execute na raiz do seu clone local do `FireSymbio`:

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

  # 1) Recompilar binário atualizado a partir do HEAD atual
  & go build -o $bin ./cmd/firesymbio
  if ($LASTEXITCODE -ne 0) { throw "go build falhou" }

  # 2) Armazenamento isolado
  $env:FIRESYMBIO_HOME = $storeDir

  & $bin init demo $projDir
  if ($LASTEXITCODE -ne 0) { throw "init falhou" }

  # 3) Testar reconhecimento automático, list, show, context e check em subdiretório
  Set-Location -LiteralPath $subDir
  & $bin decide "Usar cookies HS256" --why "Legado" --tags "security" --ref "src/api/auth.go"
  & $bin decide "Exigir JWT EdDSA" --why "Endurecimento" --tags "security,jwt" --ref "src/api/auth.go" --replaces DEC-001
  & $bin list
  & $bin list --all
  & $bin list --superseded
  & $bin list --tag security --format json
  & $bin show DEC-001
  & $bin show DEC-002 --format json
  & $bin context "Review JWT security"
  & $bin check

  # 4) Verificação isolada de instalação/desinstalação (sem tocar no PATH do usuário ou %LOCALAPPDATA%)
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

Execute na raiz do seu clone local do `FireSymbio`:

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

# 1) Recompilar binário atualizado a partir do HEAD atual
BIN="$TMP_DIR/firesymbio"
go build -o "$BIN" ./cmd/firesymbio

# 2) Armazenamento isolado
export FIRESYMBIO_HOME="$TMP_DIR/store"
"$BIN" init demo "$TMP_DIR/demo-app"

# 3) Testar reconhecimento automático, list, show, context e check em subdiretório
cd "$TMP_DIR/demo-app/src/api"
"$BIN" decide "Usar cookies HS256" --why "Legado" --tags "security" --ref "src/api/auth.go"
"$BIN" decide "Exigir JWT EdDSA" --why "Endurecimento" --tags "security,jwt" --ref "src/api/auth.go" --replaces DEC-001
"$BIN" list
"$BIN" list --all
"$BIN" list --superseded
"$BIN" list --tag security --format json
"$BIN" show DEC-001
"$BIN" show DEC-002 --format json
"$BIN" context "Review JWT security"
"$BIN" check

# 4) Verificação isolada de instalação/desinstalação (sem tocar em ~/.local/bin ou perfis de shell)
cd "$ORIG_DIR"
FIRESYMBIO_INSTALL_DIR="$TMP_DIR/install/bin" FIRESYMBIO_BIN_SRC="$BIN" sh scripts/install.sh
"$TMP_DIR/install/bin/firesymbio" --help | head -n 8
FIRESYMBIO_INSTALL_DIR="$TMP_DIR/install/bin" sh scripts/uninstall.sh
```
