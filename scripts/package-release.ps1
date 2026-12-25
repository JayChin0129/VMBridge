[CmdletBinding()]
param(
  [Parameter(Mandatory = $true)]
  [string]$Version,

  # Defaults to <repo>/build/release. Relative paths are resolved from the
  # caller's current PowerShell location before build.ps1 changes location.
  [string]$OutputDirectory,

  [switch]$SkipBuild
)

Set-StrictMode -Version 2.0
$ErrorActionPreference = 'Stop'
$repoRoot = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path

$Version = $Version.Trim()
if ($Version.StartsWith('v')) {
  $Version = $Version.Substring(1)
}
if ($Version -notmatch '^[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$') {
  throw "Version must be a semantic version such as 0.6.0 or 0.6.0-rc.1 (an optional leading 'v' is accepted)."
}

if ([string]::IsNullOrWhiteSpace($OutputDirectory)) {
  $resolvedOutput = [IO.Path]::GetFullPath((Join-Path $repoRoot 'build\release'))
} else {
  $resolvedOutput = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutputDirectory)
}

if (-not $SkipBuild) {
  Write-Host 'Running build.ps1 before packaging. Close VMBridge first; build.ps1 refuses to replace a running executable.'
  Push-Location -LiteralPath $repoRoot
  try {
    & (Join-Path $repoRoot 'build.ps1')
  } finally {
    Pop-Location
  }
}

$bundleName = "VMBridge-$Version-windows-x64"
$exe = Join-Path $repoRoot 'build\VMBridge.exe'
$thirdParty = Join-Path $repoRoot 'build\THIRD-PARTY.txt'
$rootFiles = @(
  'README.md',
  'README.zh-CN.md',
  'LICENSE',
  'SECURITY.md',
  'AGENTS.md',
  'CHANGELOG.md'
)

foreach ($required in @($exe, $thirdParty)) {
  if (-not (Test-Path -LiteralPath $required -PathType Leaf)) {
    throw "Required build output is missing: $required. Run build.ps1 (or omit -SkipBuild)."
  }
  if ((Get-Item -LiteralPath $required).Length -le 0) {
    throw "Required build output is empty: $required."
  }
}
foreach ($name in $rootFiles) {
  if (-not (Test-Path -LiteralPath (Join-Path $repoRoot $name) -PathType Leaf)) {
    throw "Required release file is missing: $name."
  }
}
foreach ($dirName in 'docs', 'examples') {
  if (-not (Test-Path -LiteralPath (Join-Path $repoRoot $dirName) -PathType Container)) {
    throw "Required release directory is missing: $dirName."
  }
}

[void][IO.Directory]::CreateDirectory($resolvedOutput)
$zipPath = Join-Path $resolvedOutput ($bundleName + '.zip')
$shaPath = $zipPath + '.sha256'
$token = [guid]::NewGuid().ToString('N')
$stage = Join-Path $resolvedOutput ('.staging-' + $token)
$stageRoot = Join-Path $stage $bundleName
$zipTemp = Join-Path $resolvedOutput ('.' + $bundleName + '.' + $token + '.zip.partial')
$shaTemp = Join-Path $resolvedOutput ('.' + $bundleName + '.' + $token + '.sha256.partial')

function Copy-ReleaseDirectory {
  param(
    [Parameter(Mandatory = $true)][string]$Source,
    [Parameter(Mandatory = $true)][string]$Destination
  )

  $sourcePath = (Resolve-Path -LiteralPath $Source).Path
  $destinationPath = Join-Path $Destination (Split-Path -Leaf $sourcePath)
  [void][IO.Directory]::CreateDirectory($destinationPath)
  foreach ($file in Get-ChildItem -LiteralPath $sourcePath -Recurse -File -Force) {
    $relative = $file.FullName.Substring($sourcePath.Length).TrimStart([char[]]@('\', '/'))
    $skip = $false
    foreach ($part in ($relative -split '[\\/]')) {
      if ($part -match '^(\.git|\.tools|node_modules|__pycache__|design-edge|\.DS_Store|Thumbs\.db)$' -or
          $part -like '.env*' -or
          $part -match '\.(pem|key|pfx|p12|pyc)$') {
        $skip = $true
        break
      }
    }
    if ($skip) { continue }
    $destinationFile = Join-Path $destinationPath $relative
    [void][IO.Directory]::CreateDirectory((Split-Path -Parent $destinationFile))
    Copy-Item -LiteralPath $file.FullName -Destination $destinationFile -Force
  }
}

try {
  [void][IO.Directory]::CreateDirectory($stageRoot)
  Copy-Item -LiteralPath $exe -Destination (Join-Path $stageRoot 'VMBridge.exe') -Force
  Copy-Item -LiteralPath $thirdParty -Destination (Join-Path $stageRoot 'THIRD-PARTY.txt') -Force
  foreach ($name in $rootFiles) {
    Copy-Item -LiteralPath (Join-Path $repoRoot $name) -Destination (Join-Path $stageRoot $name) -Force
  }
  foreach ($dirName in 'docs', 'examples') {
    Copy-ReleaseDirectory -Source (Join-Path $repoRoot $dirName) -Destination $stageRoot
  }

  Add-Type -AssemblyName System.IO.Compression
  Add-Type -AssemblyName System.IO.Compression.FileSystem
  $archive = [System.IO.Compression.ZipFile]::Open($zipTemp, [System.IO.Compression.ZipArchiveMode]::Create)
  try {
    foreach ($file in (Get-ChildItem -LiteralPath $stageRoot -Recurse -File | Sort-Object FullName)) {
      $relative = $file.FullName.Substring($stageRoot.Length).TrimStart([char[]]@('\', '/')) -replace '\\', '/'
      $entryName = $bundleName + '/' + $relative
      [void][System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile(
        $archive,
        $file.FullName,
        $entryName,
        [System.IO.Compression.CompressionLevel]::Optimal
      )
    }
  } finally {
    $archive.Dispose()
  }

  # Re-open the archive and check both the required files and the allowlist.
  # This catches a bad stage path or an accidentally included source/tool tree.
  $requiredEntries = @(
    'VMBridge.exe',
    'README.md',
    'README.zh-CN.md',
    'LICENSE',
    'SECURITY.md',
    'AGENTS.md',
    'CHANGELOG.md',
    'THIRD-PARTY.txt',
    'docs/VALIDATION.md',
    'docs/QUICKSTART.md',
    'docs/RELEASING.md',
    'examples/shipping/main.py'
  )
  $allowedTop = @(
    'VMBridge.exe',
    'README.md',
    'README.zh-CN.md',
    'LICENSE',
    'SECURITY.md',
    'AGENTS.md',
    'CHANGELOG.md',
    'THIRD-PARTY.txt',
    'docs',
    'examples'
  )
  $check = [System.IO.Compression.ZipFile]::OpenRead($zipTemp)
  try {
    $entryNames = @($check.Entries | ForEach-Object { $_.FullName })
    foreach ($name in $requiredEntries) {
      if ($entryNames -notcontains ($bundleName + '/' + $name)) {
        throw "Release archive is missing required entry: $bundleName/$name"
      }
    }
    foreach ($name in $entryNames) {
      if (-not $name.StartsWith($bundleName + '/') -or $name.Contains('\')) {
        throw "Release archive has an unexpected entry path: $name"
      }
      $relative = $name.Substring($bundleName.Length + 1)
      if (-not $relative -or $relative.StartsWith('/') -or $relative.Split('/') -contains '..') {
        throw "Release archive has an unsafe entry path: $name"
      }
      if ($allowedTop -notcontains $relative.Split('/')[0]) {
        throw "Release archive contains a top-level item outside the allowlist: $relative"
      }
    }
  } finally {
    $check.Dispose()
  }

  $hash = (Get-FileHash -LiteralPath $zipTemp -Algorithm SHA256).Hash.ToLowerInvariant()
  [IO.File]::WriteAllText($shaTemp, $hash + '  ' + [IO.Path]::GetFileName($zipPath) + "`n", [Text.Encoding]::ASCII)
  Move-Item -LiteralPath $zipTemp -Destination $zipPath -Force
  Move-Item -LiteralPath $shaTemp -Destination $shaPath -Force

  Write-Host "Release bundle: $zipPath"
  Write-Host "SHA-256: $hash"
  Write-Host "Checksum file: $shaPath"
} finally {
  if ([IO.Directory]::Exists($stage)) {
    [IO.Directory]::Delete($stage, $true)
  }
  foreach ($temp in @($zipTemp, $shaTemp)) {
    if ([IO.File]::Exists($temp)) {
      [IO.File]::Delete($temp)
    }
  }
}
