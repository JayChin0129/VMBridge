[CmdletBinding()]
param(
  # Opt in to TestMavenRun. This requires JDK/Maven and a populated offline cache;
  # it never warms the cache or downloads dependencies. See docs/RELEASING.md.
  [switch]$IncludeMavenFixtures
)
$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
$target = Join-Path $PSScriptRoot 'build/VMBridge.exe'
if (Get-Process -Name VMBridge -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $target }) {
  throw "Close the running VMBridge before replacing its executable."
}
if(Test-Path '.tools/go/bin/go.exe') { $env:Path="$PSScriptRoot\.tools\go\bin;$env:Path" }
if(-not (Get-Command npm.cmd -ErrorAction SilentlyContinue)) { $env:Path="$env:ProgramFiles\nodejs;$env:Path" }
$env:CGO_ENABLED='0'
Push-Location "$PSScriptRoot/ui"
try {
  npm.cmd ci
  if ($LASTEXITCODE) { throw "npm ci" }
  npm.cmd test
  if ($LASTEXITCODE) { throw "frontend tests" }
  npm.cmd run build
  if ($LASTEXITCODE) { throw "frontend" }
} finally { Pop-Location }
New-Item -ItemType Directory -Force build | Out-Null
$mavenSetting = $env:VMBRIDGE_MAVEN
try {
  if ($IncludeMavenFixtures) { $env:VMBRIDGE_MAVEN='1' }
  go test -count=1 .
  if ($LASTEXITCODE) { throw "go tests" }
} finally {
  $env:VMBRIDGE_MAVEN = $mavenSetting
}
go vet .
if ($LASTEXITCODE) { throw "go vet" }
go build -trimpath -tags production -ldflags="-s -w -H windowsgui" -o build/VMBridge.exe .
if ($LASTEXITCODE) { throw "go build" }
./scripts/notices.ps1
Copy-Item docs -Destination build -Recurse -Force
Copy-Item AGENTS.md,CHANGELOG.md -Destination build -Force
Copy-Item examples -Destination build -Recurse -Force
