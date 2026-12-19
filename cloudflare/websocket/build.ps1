$ErrorActionPreference = "Stop"
$root = (Resolve-Path (Join-Path $PSScriptRoot "../..")).Path
Push-Location $root
try {
  $oldOS = $env:GOOS
  $oldArch = $env:GOARCH
  $env:GOOS = "js"
  $env:GOARCH = "wasm"
  go build -o cloudflare/websocket/validator.wasm ./cloudflare/websocket/cmd/validator
  if ($LASTEXITCODE -ne 0) { throw "Go wasm build failed" }
  $env:GOOS = $oldOS
  $env:GOARCH = $oldArch
  $goroot = go env GOROOT
  Copy-Item (Join-Path $goroot "lib/wasm/wasm_exec.js") cloudflare/websocket/wasm_exec.js
} finally {
  $env:GOOS = $oldOS
  $env:GOARCH = $oldArch
  Pop-Location
}
