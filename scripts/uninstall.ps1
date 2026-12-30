# SPDX-License-Identifier: MPL-2.0
[CmdletBinding()]
param(
  [string]$InstallDir = (Join-Path $env:LOCALAPPDATA "FireSymbio\bin"),
  [switch]$SkipPathUpdate,
  [string]$PathFile = ""
)

$ErrorActionPreference = "Stop"

function Normalize-PathEntry([string]$Entry) {
  return $Entry.Trim().TrimEnd('\', '/').ToLowerInvariant()
}

function Remove-PathEntry([string]$CurrentPath, [string]$Dir) {
  $targetNorm = Normalize-PathEntry $Dir
  $entries = @()
  if ($CurrentPath) {
    $entries = $CurrentPath.Split(';') | Where-Object { $_.Trim() -ne "" }
  }
  $kept = @($entries | Where-Object { (Normalize-PathEntry $_) -ne $targetNorm })
  $removed = ($kept.Count -lt $entries.Count)
  return ($kept -join ';'), $removed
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

$exeTarget = Join-Path $InstallDir "firesymbio.exe"
$markerPath = Join-Path $InstallDir ".firesymbio-managed"

if (Test-Path -LiteralPath $exeTarget) {
  if (-not (Test-Path -LiteralPath $markerPath)) {
    throw "Refusing to remove unknown executable at '$exeTarget' (missing .firesymbio-managed marker)."
  }
  $expected = [System.IO.File]::ReadAllText($markerPath, [System.Text.Encoding]::UTF8).Trim()
  $actual = "sha256=" + (Get-Sha256Hex -Path $exeTarget)
  if ($expected -ne $actual) {
    throw "Refusing to remove modified or unknown executable at '$exeTarget' (hash mismatch)."
  }
  Remove-Item -LiteralPath $exeTarget -Force
}

if (Test-Path -LiteralPath $markerPath) {
  Remove-Item -LiteralPath $markerPath -Force
}

if ((Test-Path -LiteralPath $InstallDir) -and (@(Get-ChildItem -LiteralPath $InstallDir -Force).Count -eq 0)) {
  Remove-Item -LiteralPath $InstallDir -Force
  $parentDir = Split-Path -Parent $InstallDir
  if ((Split-Path -Leaf $parentDir) -eq "FireSymbio" -and (@(Get-ChildItem -LiteralPath $parentDir -Force).Count -eq 0)) {
    Remove-Item -LiteralPath $parentDir -Force
  }
}

$pathStatus = "skipped"
if (-not $SkipPathUpdate) {
  if ($PathFile -ne "") {
    $cur = if (Test-Path -LiteralPath $PathFile) { [System.IO.File]::ReadAllText($PathFile, [System.Text.Encoding]::UTF8) } else { "" }
    $next, $removed = Remove-PathEntry -CurrentPath $cur.Trim() -Dir $InstallDir
    [System.IO.File]::WriteAllText($PathFile, $next, (New-Object System.Text.UTF8Encoding($false)))
    $pathStatus = if ($removed) { "removed (path-file)" } else { "not present (path-file)" }
  } else {
    $cur = [Environment]::GetEnvironmentVariable("Path", "User")
    $next, $removed = Remove-PathEntry -CurrentPath $cur -Dir $InstallDir
    if ($removed) {
      [Environment]::SetEnvironmentVariable("Path", $next, "User")
      $pathStatus = "removed from User PATH"
    } else {
      $pathStatus = "not present in User PATH"
    }
  }
}

Write-Host "FireSymbio uninstalled from: $InstallDir"
Write-Host "PATH status: $pathStatus"
Write-Host "User data in FIRESYMBIO_HOME was preserved."
