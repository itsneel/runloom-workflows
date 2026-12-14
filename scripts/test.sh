#!/usr/bin/env bash
set -eu
export LIBRARY_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "${1:?Pass the Runloom source directory}/server/workflows"
overlay=$(mktemp)
trap 'rm -f "$overlay"' EXIT
python3 - "$LIBRARY_ROOT" > "$overlay" <<'PY'
import json,os,sys
print(json.dumps({"Replace":{os.path.abspath("internal/api/library_test.go"):sys.argv[1]+"/scripts/library_test.go"}}))
PY
go test -count=1 -mod=vendor -overlay "$overlay" ./internal/api -run '^TestLibraryImports$' -v
