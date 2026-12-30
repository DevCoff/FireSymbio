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
    $entries = @($CurrentPath.Split(';') | Where-Object { $_.Trim() -ne "" })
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

function Read-ManagedMarker([string]$MarkerPath) {
  $meta = @{ Exists = $false; Sha256 = ""; PathAdded = $false; HasPathMeta = $false; Valid = $false }
  if (-not (Test-Path -LiteralPath $MarkerPath)) { return $meta }
  $meta.Exists = $true
  $raw = [System.IO.File]::ReadAllText($MarkerPath, [System.Text.Encoding]::UTF8)
  $lines = @($raw -split "`r?`n" | Where-Object { $_.Trim() -ne "" })
  foreach ($line in $lines) {
    $trimmed = $line.Trim()
    if ($trimmed -match '^sha256=([0-9a-fA-F]{64})$') {
      if ($meta.Sha256 -ne "") { $meta.Valid = $false; return $meta }
      $meta.Sha256 = $Matches[1].ToLowerInvariant()
    } elseif ($trimmed -match '^path_added=(true|false)$') {
      if ($meta.HasPathMeta) { $meta.Valid = $false; return $meta }
      $meta.HasPathMeta = $true
      $meta.PathAdded = ($Matches[1] -eq "true")
    } else {
      $meta.Valid = $false
      return $meta
    }
  }
  $meta.Valid = ($meta.Sha256 -ne "")
  return $meta
}

$exeTarget = Join-Path $InstallDir "firesymbio.exe"
$markerPath = Join-Path $InstallDir ".firesymbio-managed"
$meta = Read-ManagedMarker -MarkerPath $markerPath

if (Test-Path -LiteralPath $exeTarget) {
  if (-not $meta.Exists) {
    throw "Refusing to remove unknown executable at '$exeTarget' (missing .firesymbio-managed marker)."
  }
  if (-not $meta.Valid) {
    throw "Refusing to remove executable at '$exeTarget' (invalid .firesymbio-managed marker)."
  }
  $actual = Get-Sha256Hex -Path $exeTarget
  if ($meta.Sha256 -ne $actual) {
    throw "Refusing to remove modified or unknown executable at '$exeTarget' (hash mismatch)."
  }
  Remove-Item -LiteralPath $exeTarget -Force
}

if ($meta.Exists -and $meta.Valid) {
  Remove-Item -LiteralPath $markerPath -Force
}

if ((Test-Path -LiteralPath $InstallDir) -and (@(Get-ChildItem -LiteralPath $InstallDir -Force).Count -eq 0)) {
  Remove-Item -LiteralPath $InstallDir -Force
  $parentDir = Split-Path -Parent $InstallDir
  if ((Split-Path -Leaf $parentDir) -eq "FireSymbio" -and (@(Get-ChildItem -LiteralPath $parentDir -Force).Count -eq 0)) {
    Remove-Item -LiteralPath $parentDir -Force
  }
}

$shouldRemovePath = ($meta.Valid -and $meta.HasPathMeta -and $meta.PathAdded)
$pathStatus = "skipped"
if (-not $SkipPathUpdate) {
  if (-not $shouldRemovePath) {
    $pathStatus = if (-not $meta.Exists) {
      "preserved (no managed installation metadata)"
    } elseif (-not $meta.Valid -or -not $meta.HasPathMeta) {
      "preserved (unreliable or legacy marker metadata)"
    } else {
      "preserved (pre-existing PATH entry)"
    }
  } elseif ($PathFile -ne "") {
    $cur = if (Test-Path -LiteralPath $PathFile) { [System.IO.File]::ReadAllText($PathFile, [System.Text.Encoding]::UTF8) } else { "" }
    $next, $removed = Remove-PathEntry -CurrentPath $cur.Trim() -Dir $InstallDir
    if ($removed) {
      [System.IO.File]::WriteAllText($PathFile, $next, (New-Object System.Text.UTF8Encoding($false)))
      $pathStatus = "removed (path-file)"
    } else {
      $pathStatus = "not present (path-file)"
    }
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
