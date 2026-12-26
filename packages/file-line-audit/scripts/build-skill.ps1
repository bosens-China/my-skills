Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$packageRoot = Split-Path -Parent $PSScriptRoot
$repoRoot = Split-Path -Parent (Split-Path -Parent $packageRoot)
$outputDir = Join-Path $repoRoot "agentweave\skills\file-line-audit\scripts"

New-Item -ItemType Directory -Force -Path $outputDir | Out-Null

$targets = @(
  @{ GOOS = "windows"; GOARCH = "amd64"; Output = "line-audit-windows-amd64.exe" },
  @{ GOOS = "linux"; GOARCH = "amd64"; Output = "line-audit-linux-amd64" },
  @{ GOOS = "linux"; GOARCH = "arm64"; Output = "line-audit-linux-arm64" },
  @{ GOOS = "darwin"; GOARCH = "amd64"; Output = "line-audit-darwin-amd64" },
  @{ GOOS = "darwin"; GOARCH = "arm64"; Output = "line-audit-darwin-arm64" }
)

$origCgoEnabled = $env:CGO_ENABLED
$origGoos = $env:GOOS
$origGoarch = $env:GOARCH

Push-Location $packageRoot
try {
  foreach ($target in $targets) {
    $goos = $target.GOOS
    $goarch = $target.GOARCH
    $env:CGO_ENABLED = "0"
    $env:GOOS = $goos
    $env:GOARCH = $goarch
    $outputPath = Join-Path $outputDir $target.Output
    & go build -buildvcs=false -trimpath "-ldflags=-s -w" -o $outputPath ./cmd/line-audit
    if ($LASTEXITCODE -ne 0) {
      throw "go build failed for $goos/$goarch (exit $LASTEXITCODE)"
    }
  }
}
finally {
  Pop-Location
  if ($null -eq $origCgoEnabled) { Remove-Item Env:CGO_ENABLED -ErrorAction SilentlyContinue } else { $env:CGO_ENABLED = $origCgoEnabled }
  if ($null -eq $origGoos) { Remove-Item Env:GOOS -ErrorAction SilentlyContinue } else { $env:GOOS = $origGoos }
  if ($null -eq $origGoarch) { Remove-Item Env:GOARCH -ErrorAction SilentlyContinue } else { $env:GOARCH = $origGoarch }
}
