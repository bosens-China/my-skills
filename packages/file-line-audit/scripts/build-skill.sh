#!/usr/bin/env bash
set -euo pipefail

package_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
repo_root="$(cd "$package_root/../.." && pwd)"
output_dir="$repo_root/agentweave/skills/file-line-audit/scripts"

mkdir -p "$output_dir"

build_target() {
  local goos="$1"
  local goarch="$2"
  local output="$3"
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -buildvcs=false -trimpath -ldflags="-s -w" -o "$output_dir/$output" ./cmd/line-audit
}

cd "$package_root"

build_target windows amd64 line-audit-windows-amd64.exe
build_target linux amd64 line-audit-linux-amd64
build_target linux arm64 line-audit-linux-arm64
build_target darwin amd64 line-audit-darwin-amd64
build_target darwin arm64 line-audit-darwin-arm64
