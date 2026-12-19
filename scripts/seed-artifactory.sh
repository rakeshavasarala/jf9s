#!/bin/sh
set -eu
URL="${JF9S_URL:-http://localhost:8082}"
USER="${JF9S_USER:-admin}"
PASS="${JF9S_PASSWORD:-password}"
AUTH="$USER:$PASS"
REPO="${JF9S_SEED_REPO:-example-repo-local}"

echo "hello jf9s" | curl -sf -u "$AUTH" -T - "$URL/artifactory/$REPO/readme.txt" >/dev/null
echo "nested" | curl -sf -u "$AUTH" -T - "$URL/artifactory/$REPO/team/api/app.txt" >/dev/null
echo "seeded $REPO"
