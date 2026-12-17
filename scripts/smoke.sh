#!/usr/bin/env bash
set -euo pipefail

base="${BASE_URL:-http://127.0.0.1:${SPESE_PORT:-8080}}"
for path in healthz readyz api/v1/openapi.yaml; do
  curl -fsS --max-time 10 "$base/$path" --output /dev/null
  echo "OK $path"
done
for view in overview spending wealth transactions; do
  curl -fsS --max-time 35 "$base/api/v1/dashboard/$view" | python3 -c '
import json, sys
doc = json.load(sys.stdin)
key = {"overview":"flow", "spending":"categories", "wealth":"balances", "transactions":"rows"}[sys.argv[1]]
if key not in doc["data"] or not doc["meta"]["asOf"]:
    sys.exit("Invalid dashboard response")
print("OK", sys.argv[1], "stale" if doc["meta"]["stale"] else "fresh")
' "$view"
done
