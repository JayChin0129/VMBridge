[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'
$repoRoot = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..')).Path
Set-Location -LiteralPath $repoRoot

# Match build.ps1: use the checkout's private Go only when it is available.
$localGo = Join-Path $repoRoot '.tools\go\bin\go.exe'
if (-not (Get-Command go -ErrorAction SilentlyContinue) -and (Test-Path -LiteralPath $localGo -PathType Leaf)) {
  $env:Path = (Join-Path $repoRoot '.tools\go\bin') + ';' + $env:Path
}
foreach ($tool in 'go', 'mvn.cmd', 'javac', 'java') {
  if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) {
    throw "Required tool not found: $tool. Install it or add it to PATH before running the Maven fixture."
  }
}

# The test constructs an empty Maven settings file and runs Maven offline. With
# those settings Maven's local repository is the default under the user profile.
$profileDir = [Environment]::GetFolderPath([Environment+SpecialFolder]::UserProfile)
$localRepo = Join-Path $profileDir '.m2\repository'
$plugins = @(
  @{ Name = 'maven-resources-plugin'; Version = '3.3.1' },
  @{ Name = 'maven-compiler-plugin'; Version = '3.13.0' },
  @{ Name = 'maven-surefire-plugin'; Version = '3.5.2' },
  @{ Name = 'maven-jar-plugin'; Version = '3.4.2' }
)
$missing = @()
foreach ($plugin in $plugins) {
  $pluginDir = Join-Path $localRepo ('org\apache\maven\plugins\' + $plugin.Name + '\' + $plugin.Version)
  if (-not (Test-Path -LiteralPath $pluginDir -PathType Container)) {
    $missing += ($plugin.Name + ':' + $plugin.Version)
  }
}
if ($missing.Count -gt 0) {
  $message = "Offline Maven cache is not ready at $localRepo. Missing plugin directories: " + ($missing -join ', ') + '. ' +
    'This script does not download dependencies. Populate the cache in a separate network-enabled step, then retry. ' +
    'See docs/RELEASING.md.'
  throw $message
}
Write-Host 'Maven offline cache preflight passed; transitive artifacts are still resolved offline by Maven.'

$previousMaven = $env:VMBRIDGE_MAVEN
try {
  $env:VMBRIDGE_MAVEN = '1'
  & go test -run '^TestMavenRun$' -count=1 -v .
  $exitCode = $LASTEXITCODE
} finally {
  if ($null -eq $previousMaven) {
    Remove-Item Env:VMBRIDGE_MAVEN -ErrorAction SilentlyContinue
  } else {
    $env:VMBRIDGE_MAVEN = $previousMaven
  }
}
if ($exitCode -ne 0) {
  throw "TestMavenRun with VMBRIDGE_MAVEN=1 failed with exit code $exitCode."
}
