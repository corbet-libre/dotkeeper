#!/usr/bin/env bash
# Shared entrypoint for either scheduler; ccid supplies verified source and checks.
set -euo pipefail
: "${CI_TOOL_BINARY:?Missing verified ccid tool}"
: "${CI_TOOL_BINARY_SHA256:?Missing tool digest}"
: "${CHECKS:?Missing declared checks}"
printf '%s  %s\n' "$CI_TOOL_BINARY_SHA256" "$CI_TOOL_BINARY" | sha256sum --check --strict

cache_tag=${CMNP_TAG:-c2}
local_tag=${CMNP_LOCAL_TAG:-default}
[[ $cache_tag =~ ^[a-zA-Z0-9_-]+$ && $local_tag =~ ^[a-zA-Z0-9_-]+$ ]] || { echo 'Invalid cache namespace' >&2; exit 2; }
WS="${CI_WORKSPACE_CACHE:-/workspaces/ccid-cached}/$cache_tag"
GC="${CI_GO_CACHE:-/caches/go/ccid-cached}/$cache_tag"
mkdir -p "$WS" "$GC/mod" "$GC/build"
# Serialize shared local state across both schedulers without clearing any caches.
exec 9>"$WS/lock"
flock -w 60 9
mkdir -p "$WS/moon-cache/$local_tag/hashes" "$WS/moon-cache/$local_tag/outputs" "$WS/moon-home" "$WS/proto" "$WS/ccid-cache"
mkdir -p .moon/cache
ln -s "$WS/moon-cache/$local_tag/hashes" .moon/cache/hashes
ln -s "$WS/moon-cache/$local_tag/outputs" .moon/cache/outputs
tool_paths=$(nix build --no-link --print-out-paths nixpkgs#moon nixpkgs#proto nixpkgs#git nixpkgs#gnumake)
for path in $tool_paths; do
  PATH="$path/bin:$PATH"
done
export PROTO_HOME="$WS/proto" MOON_HOME="$WS/moon-home"
export PATH="$(dirname "$CI_TOOL_BINARY"):$PROTO_HOME/bin:$PATH"
export GOMODCACHE="$GC/mod" GOCACHE="$GC/build" GOTOOLCHAIN=local CGO_ENABLED=0 CI_CACHE_ROOT="$WS/ccid-cache"
export GOMAXPROCS="${CI_JOBS:-4}"
export GOFLAGS="-p=$GOMAXPROCS -buildvcs=false ${GOFLAGS:-}"
git config --global user.name CI
git config --global user.email ci@dotkeeper.dev
proto install
ccid source-revision
moon --version
go version
args=(--check "$CHECKS")
if [[ ${CCID_FORCE:-} == 1 ]]; then args+=(--force); fi
ccid cached "${args[@]}"
IFS=, read -r -a selected_checks <<< "$CHECKS"
for check in "${selected_checks[@]}"; do
  test -s ".ccid/results/$check.jsonl"
  case "$check" in
    build) test -x dotkeeper ;;
    build-content) test -x dotkeeper-check ;;
    coverage) test -s coverage.out ;;
  esac
done
# Keep original cache receipts observable without rewriting their provenance.
python3 - "${selected_checks[@]}" <<'PY_RECEIPTS'
import hashlib, json, pathlib, sys
for check in sys.argv[1:]:
    receipt = pathlib.Path(f".ccid/results/{check}.jsonl")
    plan = next(json.loads(line) for line in receipt.read_text().splitlines() if json.loads(line).get("event") == "plan")
    outputs = {}
    for filename in {"build": ["dotkeeper"], "build-content": ["dotkeeper-check"], "coverage": ["coverage.out"]}.get(check, []):
        outputs[filename] = hashlib.sha256(pathlib.Path(filename).read_bytes()).hexdigest()
    print(json.dumps({"event": "cache-receipt", "check": check, "source_commit": plan["source_commit"], "outputs": outputs}))
PY_RECEIPTS
