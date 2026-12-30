# SPDX-License-Identifier: MPL-2.0
[CmdletBinding()]
param(
  [string]$InstallDir = (Join-Path $env:LOCALAPPDATA "FireSymbio\bin"),
  [string]$BinaryPath = "",
  [switch]$SkipPathUpdate,
  [string]$PathFile = ""
)

$ErrorActionPreference = "Stop"

function Normalize-PathEntry([string]$Entry) {
  return $Entry.Trim().TrimEnd('\', '/').ToLowerInvariant()
}

function Add-PathEntry([string]$CurrentPath, [string]$Dir) {
  $targetNorm = Normalize-PathEntry $Dir
  $entries = @()
  if ($CurrentPath) {
    $entries = $CurrentPath.Split(';') | Where-Object { $_.Trim() -ne "" }
  }
  foreach ($e in $entries) {
    if ((Normalize-PathEntry $e) -eq $targetNorm) {
      return ($entries -join ';'), $false
    }
  }
  $updated = @($entries + $Dir)
  return ($updated -join ';'), $true
}

function Get-Sha256Hex([string]$Path) {
  $sha = [System.Security.Cryptography.SHA256]::Create()
  try {
    $stream = [System.IO.File]::OpenRead($Path)
    try {
      $bytes = $sha.ComputeHash($stream)
    } finally {
      $stream.Dispose()
    }
    return ([System.BitConverter]::ToString($bytes) -replace '-', '').ToLowerInvariant()
  } finally {
    $sha.Dispose()
  }
}

function Assert-SafeTarget([string]$ExePath, [string]$MarkerPath) {
  if (-not (Test-Path -LiteralPath $ExePath)) { return }
  if (-not (Test-Path -LiteralPath $MarkerPath)) {
    throw "Refusing to overwrite unknown executable at '$ExePath' (missing .firesymbio-managed marker)."
  }
  $expected = [System.IO.File]::ReadAllText($MarkerPath, [System.Text.Encoding]::UTF8).Trim()
  $actual = "sha256=" + (Get-Sha256Hex -Path $ExePath)
  if ($expected -ne $actual) {
    throw "Refusing to overwrite modified or unknown executable at '$ExePath' (hash mismatch)."
  }
}

$repoRoot = Split-Path -Parent $PSScriptRoot
$exeTarget = Join-Path $InstallDir "firesymbio.exe"
$markerPath = Join-Path $InstallDir ".firesymbio-managed"

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Assert-SafeTarget -ExePath $exeTarget -MarkerPath $markerPath

$tempExe = Join-Path $InstallDir ("firesymbio." + [guid]::NewGuid().ToString("N") + ".tmp.exe")
try {
  if ($BinaryPath -ne "") {
    if (-not (Test-Path -LiteralPath $BinaryPath)) {
      throw "Provided BinaryPath does not exist: $BinaryPath"
    }
    Copy-Item -LiteralPath $BinaryPath -Destination $tempExe -Force
  } else {
    Push-Location $repoRoot
    try {
      & go build -o $tempExe ./cmd/firesymbio
      if ($LASTEXITCODE -ne 0) { throw "go build failed with exit code $LASTEXITCODE" }
    } finally {
      Pop-Location
    }
  }
  Move-Item -LiteralPath $tempExe -Destination $exeTarget -Force
} finally {
  if (Test-Path -LiteralPath $tempExe) { Remove-Item -LiteralPath $tempExe -Force -ErrorAction SilentlyContinue }
}

$hash = Get-Sha256Hex -Path $exeTarget
[System.IO.File]::WriteAllText($markerPath, "sha256=$hash`n", (New-Object System.Text.UTF8Encoding($false)))

$pathStatus = "skipped"
if (-not $SkipPathUpdate) {
  if ($PathFile -ne "") {
    $cur = if (Test-Path -LiteralPath $PathFile) { [System.IO.File]::ReadAllText($PathFile, [System.Text.Encoding]::UTF8) } else { "" }
    $next, $changed = Add-PathEntry -CurrentPath $cur.Trim() -Dir $InstallDir
    [System.IO.File]::WriteAllText($PathFile, $next, (New-Object System.Text.UTF8Encoding($false)))
    $pathStatus = if ($changed) { "added (path-file)" } else { "already present (path-file)" }
  } else {
    $cur = [Environment]::GetEnvironmentVariable("Path", "User")
    $next, $changed = Add-PathEntry -CurrentPath $cur -Dir $InstallDir
    if ($changed) {
      [Environment]::SetEnvironmentVariable("Path", $next, "User")
      $pathStatus = "added to User PATH (open a new terminal to use 'firesymbio')"
    } else {
      $pathStatus = "already present in User PATH"
    }
  }
}

Write-Host "FireSymbio installed: $exeTarget"
Write-Host "PATH status: $pathStatus"
Write-Host "Data store preserved outside install dir (FIRESYMBIO_HOME)."
