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
    $entries = @($CurrentPath.Split(';') | Where-Object { $_.Trim() -ne "" })
  }
  foreach ($e in $entries) {
    if ((Normalize-PathEntry $e) -eq $targetNorm) {
      return ($entries -join ';'), $false
    }
  }
  $updated = @($entries) + @($Dir)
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

function Write-ManagedMarker([string]$MarkerPath, [string]$Sha256, [bool]$PathAdded) {
  $flag = if ($PathAdded) { "true" } else { "false" }
  $content = "sha256=$Sha256`npath_added=$flag`n"
  [System.IO.File]::WriteAllText($MarkerPath, $content, (New-Object System.Text.UTF8Encoding($false)))
}

function Assert-SafeTarget([string]$ExePath, [string]$MarkerPath) {
  if (-not (Test-Path -LiteralPath $ExePath)) { return $null }
  $meta = Read-ManagedMarker -MarkerPath $MarkerPath
  if (-not $meta.Exists) {
    throw "Refusing to overwrite unknown executable at '$ExePath' (missing .firesymbio-managed marker)."
  }
  if (-not $meta.Valid) {
    throw "Refusing to overwrite executable at '$ExePath' (invalid .firesymbio-managed marker)."
  }
  $actual = Get-Sha256Hex -Path $ExePath
  if ($meta.Sha256 -ne $actual) {
    throw "Refusing to overwrite modified or unknown executable at '$ExePath' (hash mismatch)."
  }
  return $meta
}

$repoRoot = Split-Path -Parent $PSScriptRoot
$exeTarget = Join-Path $InstallDir "firesymbio.exe"
$markerPath = Join-Path $InstallDir ".firesymbio-managed"

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
$priorMeta = Assert-SafeTarget -ExePath $exeTarget -MarkerPath $markerPath
$pathAdded = ($null -ne $priorMeta -and $priorMeta.HasPathMeta -and $priorMeta.PathAdded)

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
Write-ManagedMarker -MarkerPath $markerPath -Sha256 $hash -PathAdded $pathAdded

$pathStatus = "skipped"
if (-not $SkipPathUpdate) {
  if ($PathFile -ne "") {
    $cur = if (Test-Path -LiteralPath $PathFile) { [System.IO.File]::ReadAllText($PathFile, [System.Text.Encoding]::UTF8) } else { "" }
    $next, $changed = Add-PathEntry -CurrentPath $cur.Trim() -Dir $InstallDir
    if ($changed) {
      [System.IO.File]::WriteAllText($PathFile, $next, (New-Object System.Text.UTF8Encoding($false)))
      $pathAdded = $true
      Write-ManagedMarker -MarkerPath $markerPath -Sha256 $hash -PathAdded $true
      $pathStatus = "added (path-file)"
    } else {
      $pathStatus = "already present (path-file)"
    }
  } else {
    $cur = [Environment]::GetEnvironmentVariable("Path", "User")
    $next, $changed = Add-PathEntry -CurrentPath $cur -Dir $InstallDir
    if ($changed) {
      [Environment]::SetEnvironmentVariable("Path", $next, "User")
      $pathAdded = $true
      Write-ManagedMarker -MarkerPath $markerPath -Sha256 $hash -PathAdded $true
      $pathStatus = "added to User PATH (open a new terminal to use 'firesymbio')"
    } else {
      $pathStatus = "already present in User PATH"
    }
  }
}

Write-Host "FireSymbio installed: $exeTarget"
Write-Host "PATH status: $pathStatus"
Write-Host "Data store preserved outside install dir (FIRESYMBIO_HOME)."
