#!/usr/bin/env bash
# Live-network vulnerability scan. Reachability-aware: module-only findings
# are reported, reachable advisories fail. Always runs fresh via
# `ccid check vuln`, never restored from cache (advisory DB is mutable).
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
export GOBIN="${RUNNER_TEMP:-/tmp}/go-bin"
mkdir -p "$GOBIN"
export PATH="$GOBIN:$PATH"
if ! command -v govulncheck >/dev/null 2>&1; then
  go install golang.org/x/vuln/cmd/govulncheck@v1.1.4
fi
govulncheck -tags noassets ./...
