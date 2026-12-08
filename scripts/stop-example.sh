#!/usr/bin/env bash
# Deregister the example app from the front door and stop its process (idempotent). Leaves the stack running.
#
#   scripts/stop-example.sh
#
# Environment: PLATFORM (default http://local.altinn.cloud:8000), RUN_DIR (default scripts/.run)
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
RUN_DIR=${RUN_DIR:-$ROOT/scripts/.run}
PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
ORG=ttd
APP=go-form-app
PIDF=$RUN_DIR/$ORG-$APP.pid

# DELETE answers 204 also when nothing was registered; it removes the route and the app's test users from the Register.
code=$(curl -s -m 30 -o /dev/null -w '%{http_code}' -X DELETE "$PLATFORM/localtest/api/apps/$ORG/$APP" || true)
echo "deregistered $ORG/$APP: HTTP ${code:-none}"

if [[ -f "$PIDF" ]]; then
  pid=$(cat "$PIDF")
  if kill -0 "$pid" 2>/dev/null; then
    kill "$pid"
    for _ in $(seq 1 20); do kill -0 "$pid" 2>/dev/null || break; sleep 0.25; done
    kill -0 "$pid" 2>/dev/null && kill -9 "$pid" || true
    echo "stopped pid $pid"
  fi
  rm -f "$PIDF"
fi
