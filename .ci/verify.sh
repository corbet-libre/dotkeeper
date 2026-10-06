#!/usr/bin/env bash
# Ports the lint, cross-compile, perf-budget and fuzz-smoke CI jobs.
# govulncheck lives in .ci/vuln.sh (live network advisory DB: always fresh,
# never cached). Multipeer (Docker Compose) is platform-only, not ported.
set -euo pipefail
exec 2>&1
cd "$(dirname "${BASH_SOURCE[0]}")/.."

echo "--- gofmt (CI verbatim)"
gofmt_out=$(gofmt -l $(git ls-files '*.go') 2>&1) || { rc=$?; printf '%s\n' "$gofmt_out"; echo "gofmt gate failed rc=$rc" >&2; exit "$rc"; }
changed=$gofmt_out
if [ -n "$changed" ]; then
  echo "gofmt would rewrite the following files:" >&2
  echo "$changed" >&2
  exit 1
fi

echo "--- golangci-lint (CI-verbatim pin v2.11.4, job-local GOBIN)"
export GOBIN="${RUNNER_TEMP:-/tmp}/go-bin"
mkdir -p "$GOBIN"
export PATH="$GOBIN:$PATH"
if ! command -v golangci-lint >/dev/null 2>&1; then
  go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.4
fi
golangci-lint run --build-tags noassets --timeout 5m ./...

echo "--- cross-compile sanity (CI verbatim, CGO off)"
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -tags noassets ./cmd/dotkeeper
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -tags noassets ./cmd/dotkeeper
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags noassets ./cmd/dotkeeper

echo "--- perf-budget gate (CI verbatim)"
DK_PERF_GATE=1 go test -tags noassets -run TestPerfBudgets ./internal/reconcile/

echo "--- fuzz smoke (CI verbatim loop, 30s per target)"
set -u
pkgs=$(go list -tags noassets ./...)
targets=""
for pkg in $pkgs; do
  for target in $(go test -tags noassets -list '^Fuzz' "$pkg" 2>/dev/null | grep '^Fuzz' || true); do
    targets="${targets}${targets:+ }${pkg}=${target}"
  done
done
if [ -z "$targets" ]; then
  echo "fuzz-smoke: no fuzz targets were found, so no units were run" >&2
  exit 1
fi
failed=""
for entry in $targets; do
  pkg=${entry%=*}
  target=${entry#*=}
  echo "fuzz $pkg $target"
  if ! go test -tags noassets -run='^$' -fuzz="^${target}$" -fuzztime=30s "$pkg"; then
    failed="${failed} ${pkg}:${target}"
  fi
done
if [ -n "$failed" ]; then
  echo "failed fuzz targets:$failed" >&2
  exit 1
fi
