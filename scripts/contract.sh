#!/bin/sh
set -eu
URL="${JF9S_CONTRACT_URL:-http://localhost:8082}"
USER="${JF9S_USER:-admin}"
PASS="${JF9S_PASSWORD:-password}"
AUTH="$USER:$PASS"
OUT=testdata/contract
mkdir -p "$OUT"

echo "Recording Artifactory contract responses from $URL"
curl -sf -u "$AUTH" "$URL/artifactory/api/repositories" > "$OUT/repositories.json"
curl -sf -u "$AUTH" "$URL/artifactory/api/storageinfo" > "$OUT/storageinfo.json"
curl -sf -u "$AUTH" "$URL/artifactory/api/system/version" > "$OUT/version.json"
curl -sf -u "$AUTH" -H 'Content-Type: text/plain' -X POST "$URL/artifactory/api/search/aql" \
  --data 'items.find({"repo":"example-repo-local","path":".","type":"any"}).include("repo","path","name","type","size")' \
  > "$OUT/aql.json"

python3 - <<'PY'
import json, pathlib, sys
out = pathlib.Path("testdata/contract")
repos = json.loads((out / "repositories.json").read_text())
assert isinstance(repos, list) and repos, "repositories list empty"
for key in ("key", "type", "packageType"):
    assert key in repos[0], f"repositories missing {key}"
info = json.loads((out / "storageinfo.json").read_text())
assert "repositoriesSummaryList" in info, "storageinfo missing repositoriesSummaryList"
ver = json.loads((out / "version.json").read_text())
assert "version" in ver, "version missing"
aql = json.loads((out / "aql.json").read_text())
assert "results" in aql and "range" in aql, "aql missing results/range"
print("contract checks passed")
PY
