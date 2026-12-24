$ErrorActionPreference = 'Stop'
$notices = @("VMBridge | Third-party notices", "Go", (Get-Content (Join-Path (go env GOROOT) 'LICENSE') -Raw))
$modules = go list -tags production -deps -f '{{if .Module}}{{if not .Module.Main}}{{.Module.Path}}@{{.Module.Version}}|{{.Module.Dir}}{{end}}{{end}}' . | Sort-Object -Unique
if ($LASTEXITCODE) {throw 'go list'}
foreach ($entry in $modules) {
  if (!$entry) {continue}
  $name, $dir = $entry.Split('|')
  $files = Get-ChildItem -LiteralPath $dir -File | Where-Object Name -Match '^LICENSE|^COPYING|^NOTICE'
  if (!$files) {throw "Missing license for $name"}
  $notices += $name
  foreach ($item in $files) {$notices += Get-Content -Raw -LiteralPath $item.FullName -Encoding utf8}
}
foreach ($name in 'react','react-dom','scheduler','lucide-react','@xterm/xterm','@xterm/addon-fit') {
  $version = (Get-Content "ui/node_modules/$name/package.json" -Raw | ConvertFrom-Json).version
  $notices += "$name@$version"
  $notices += Get-Content "ui/node_modules/$name/LICENSE" -Raw -Encoding utf8
}
$notices -join "`n`n" | Set-Content build/THIRD-PARTY.txt -Encoding utf8
Copy-Item LICENSE,README.zh-CN.md,README.md,SECURITY.md -Destination build -Force
