#!/usr/bin/env bash
# Build and start an example app (default examples/form-app) against the localtest stack, then register it with the
# front door (idempotent).
#
#   scripts/run-example.sh                                     # examples/form-app as ttd/go-form-app on 5005
#   EXAMPLE=expression-validation-test scripts/run-example.sh  # examples/expression-validation-test on 5006
#
# Steps: build (go build) -> start on 0.0.0.0:$PORT with the environment studioctl run would give a .NET app
#        -> wait for health -> PUT localtest/api/apps/{org}/{app} -> print the URL.
# A second run stops the process this script started before, and registers again (the front door provisions again).
#
# Environment (all optional):
#   EXAMPLE          folder under examples/ to run                (default form-app)
#   PORT             port the app listens on                      (default 5005 for form-app, 5006 for
#                    expression-validation-test, else required)
#   PLATFORM         front door origin                            (default http://local.altinn.cloud:8000)
#   RUN_DIR          pid file, log and the built binary           (default scripts/.run)
#   FRONTEND_DIST    directory with altinn-app-frontend.{js,css}  (default: see resolve_frontend_dist)
#   APP_CMD          command to run instead of building the Go binary (used to test with a stub; the build is skipped)
#   LOCALTEST_CERT   localtest-accesstoken.pfx, when it exists    (default /home/agent/m0-home/data/infra/localtest-v2/certs/...)
#   FRONT_DOOR_URL   how the front door reaches the app           (default http://host.docker.internal:$PORT)
# Passed through to the app, test-only (scripts/smoke-m4-process.sh sets them):
#   FORMAPP_TEST_FAULTS=1     form-app's callback fault injection (examples/form-app/faults.go; default off)
#   APP_PROCESS_WAIT_TIMEOUT  how long process/next waits for its chain, a Go duration (default 100s)
#   APP_HOSTNAME              GeneralSettings__HostName instead of the front door's host; any other host than
#                             local.altinn.cloud makes the app take the Maskinporten token source when
#                             RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME is set (scripts/smoke-m4-token.sh)
#   APP_PDP_URL               the PDP base URL instead of the front door's (the PDP-unreachable row of smoke-m4-authz:
#                             APP_PDP_URL=http://127.0.0.1:1/ scripts/run-example.sh)
# See docs/m0-localtest-runbook.md for what each variable means.
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
EXAMPLE=${EXAMPLE:-form-app}
case "$EXAMPLE" in
  form-app) default_port=5005 ;;
  expression-validation-test) default_port=5006 ;;
  *) default_port="" ;;
esac
PORT=${PORT:-$default_port}
if [[ -z "$PORT" ]]; then
  echo "set PORT for EXAMPLE=$EXAMPLE" >&2
  exit 1
fi
PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
RUN_DIR=${RUN_DIR:-$ROOT/scripts/.run}
EXAMPLE_DIR=$ROOT/examples/$EXAMPLE
APP_DIR=$EXAMPLE_DIR/App
# org and app come from the app's own metadata ("id": "ttd/go-form-app"), as the runtime takes them.
APP_ID=$(sed -n 's/^[[:space:]]*"id":[[:space:]]*"\([^"/]*\/[^"]*\)".*/\1/p' "$APP_DIR/config/applicationmetadata.json" | head -1)
if [[ -z "$APP_ID" ]]; then
  echo "no \"id\": \"org/app\" in $APP_DIR/config/applicationmetadata.json" >&2
  exit 1
fi
ORG=${APP_ID%%/*}
APP=${APP_ID#*/}
FRONT_DOOR_URL=${FRONT_DOOR_URL:-http://host.docker.internal:$PORT}
PIDF=$RUN_DIR/$ORG-$APP.pid
LOG=$RUN_DIR/$ORG-$APP.log
BIN=$RUN_DIR/$EXAMPLE   # must not contain "Altinn.App": studioctl-server auto-registers processes whose name does

mkdir -p "$RUN_DIR"

if ! curl -fsS -m 3 -o /dev/null "$PLATFORM/health"; then
  echo "front door does not answer at $PLATFORM; run scripts/localtest-up.sh first" >&2
  exit 1
fi

# The app's frontend bundle: the v9 app library serves the dist of src/App/frontend under /{org}/{app}/altinn-app-frontend/.
resolve_frontend_dist() {
  if [[ -n "${FRONTEND_DIST:-}" ]]; then echo "$FRONTEND_DIST"; return; fi
  local candidate
  for candidate in "$RUN_DIR/frontend-dist" /home/agent/code/altinn-studio/src/App/frontend/dist; do
    if [[ -f "$candidate/altinn-app-frontend.js" ]]; then echo "$candidate"; return; fi
  done
  # No build of the main checkout: take the newest dist of any worktree and keep a copy, so it stays put.
  local newest
  newest=$(find /home/agent/code/.worktrees -maxdepth 6 -path '*/src/App/frontend/dist/altinn-app-frontend.js' -printf '%T@ %p\n' 2>/dev/null | sort -rn | head -1 | cut -d' ' -f2- || true)
  if [[ -n "$newest" ]]; then
    mkdir -p "$RUN_DIR/frontend-dist"
    cp -r "$(dirname "$newest")/." "$RUN_DIR/frontend-dist/"
    echo "$RUN_DIR/frontend-dist"
    return
  fi
  echo ""
}
FRONTEND_DIST=$(resolve_frontend_dist)
if [[ -z "$FRONTEND_DIST" ]]; then
  echo "warning: no built frontend (src/App/frontend/dist); the index page will load no bundle. Run 'yarn build' there or set FRONTEND_DIST." >&2
fi

# Stop what an earlier run of this script started. Anything else on the port is not ours: fail instead of killing it.
if [[ -f "$PIDF" ]]; then
  old=$(cat "$PIDF")
  if kill -0 "$old" 2>/dev/null; then
    kill "$old"
    for _ in $(seq 1 20); do kill -0 "$old" 2>/dev/null || break; sleep 0.25; done
  fi
  rm -f "$PIDF"
fi
if ss -ltn 2>/dev/null | grep -qE "[:.]${PORT}[[:space:]]"; then
  echo "port $PORT is in use by a process this script did not start; free it or set PORT" >&2
  exit 1
fi

if [[ -z "${APP_CMD:-}" ]]; then
  if [[ ! -f "$EXAMPLE_DIR/main.go" ]]; then
    echo "$EXAMPLE_DIR/main.go does not exist yet; nothing to build" >&2
    exit 1
  fi
  (cd "$ROOT" && go build -o "$BIN" "./examples/$EXAMPLE")
  APP_CMD=$BIN
fi

# The environment studioctl run gives a .NET app (docs/m0-localtest-runbook.md, "Environment variables"), at the default origin.
export ASPNETCORE_ENVIRONMENT=Development
export STUDIOCTL_APP_RUN=1
export Kestrel__EndPoints__Http__Url="http://0.0.0.0:$PORT"
export AppSettings__OpenIdWellKnownEndpoint="$PLATFORM/authentication/api/v1/openid/"
export GeneralSettings__ExternalAppBaseUrl="$PLATFORM/$ORG/$APP/"
host=${PLATFORM#*://}; host=${host%%[:/]*}
export GeneralSettings__HostName="${APP_HOSTNAME:-$host}"
export PlatformSettings__ApiStorageEndpoint="$PLATFORM/storage/api/v1/"
export PlatformSettings__ApiRegisterEndpoint="$PLATFORM/register/api/v1/"
export PlatformSettings__ApiProfileEndpoint="$PLATFORM/profile/api/v1/"
export PlatformSettings__ApiAuthenticationEndpoint="$PLATFORM/authentication/api/v1/"
export PlatformSettings__ApiAuthorizationEndpoint="${APP_PDP_URL:-$PLATFORM/authorization/api/v1/}"
export PlatformSettings__ApiEventsEndpoint="$PLATFORM/events/api/v1/"
export PlatformSettings__ApiNotificationEndpoint="$PLATFORM/notifications/api/v1/"
export PlatformSettings__ApiCorrespondenceEndpoint="$PLATFORM/correspondence/api/v1/"
export PlatformSettings__ApiAccessManagementEndpoint="$PLATFORM/accessmanagement/api/v1/"
export PlatformSettings__ApiPdf2Endpoint="${PLATFORM%%://*}://pdf.${PLATFORM#*://}/pdf"
export PlatformSettings__ApiWorkflowEngineEndpoint="${PLATFORM%%://*}://workflow-engine.${PLATFORM#*://}/api/v1/"
export PlatformFrontendSettings__ArbeidsflateInboxUrl="$PLATFORM/"
export PlatformFrontendSettings__LogoutUrl="$PLATFORM/authentication/api/v1/logout"
# Workflow engine callbacks: the app codes file as studioctl run provisions it (docs/m3-reference/run-dotnet-reference.sh, design/process.md 2.6).
# The code is the localtest one (src/cli/internal/appsecrets/appcodes.go); the file is rewritten at every start.
SECRETS_DIR=$RUN_DIR/secrets
mkdir -p "$SECRETS_DIR"
cat >"$SECRETS_DIR/app-codes.json" <<'JSON'
{"AppCodes":{"WorkflowEngineCallback":[{"Id":"local-dev","Code":"LOCAL-DEV-ONLY-workflow-engine-callback-secret","IssuedAt":"2020-01-01T00:00:00Z","ExpiresAt":"2999-01-01T00:00:00Z"}]}}
JSON
export AppSettings__RuntimeSecretsDirectory="$SECRETS_DIR"
export RUNTIME_APP_SECRETS_DIR="$SECRETS_DIR"
export RUNTIME_APP_SECRETS_APPCODES_FILENAME=app-codes.json
# The platform access token key (Register and Profile calls); the service owner token needs nothing: in localtest the app
# fetches it from {front door}/Home/GetTestOrgToken, derived from PlatformSettings__ApiStorageEndpoint and GeneralSettings__HostName.
LT_CERT=${LOCALTEST_CERT:-/home/agent/m0-home/data/infra/localtest-v2/certs/localtest-accesstoken.pfx}
if [[ -f "$LT_CERT" ]]; then
  export AccessTokenSettings__AccessTokenSigningCertificateFullPath="$LT_CERT"
  AccessTokenSettings__AccessTokenSigningKeysFolder="$(dirname "$LT_CERT")/"
  AccessTokenSettings__AccessTokenSigningCertificateFileName="$(basename "$LT_CERT")"
  export AccessTokenSettings__AccessTokenSigningKeysFolder AccessTokenSettings__AccessTokenSigningCertificateFileName
fi
# Not part of studioctl: the Go runtime reads the frontend bundle directory from APP_FRONTEND_DIST (org and app come from the metadata).
export APP_FRONTEND_DIST=$FRONTEND_DIST
# Local runs are strict: a form data path the data model does not have, or a typed read that does not fit the schema type, is an error.
export APP_STRICT_FORMDATA=true

# The app runs in the background with its working directory in App/, as a .NET app does (the config/ and ui/ folders are relative to it).
# shellcheck disable=SC2086
( cd "$APP_DIR" && exec nohup $APP_CMD >"$LOG" 2>&1 </dev/null ) &
pid=$!
echo "$pid" >"$PIDF"
disown "$pid"

ready=""
for _ in $(seq 1 60); do
  if ! kill -0 "$pid" 2>/dev/null; then
    echo "app exited early; log $LOG:" >&2
    tail -20 "$LOG" >&2
    rm -f "$PIDF"
    exit 1
  fi
  if curl -fsS -m 2 -o /dev/null "http://127.0.0.1:$PORT/$ORG/$APP/health" 2>/dev/null \
    || curl -fsS -m 2 -o /dev/null "http://127.0.0.1:$PORT/health" 2>/dev/null; then
    ready=1
    break
  fi
  sleep 0.5
done
if [[ -z "$ready" ]]; then
  echo "app did not answer /health or /$ORG/$APP/health within 30 s; log $LOG" >&2
  exit 1
fi
echo "app $ORG/$APP listens on port $PORT (pid $pid, log $LOG)"

# One call: the front door routes /{org}/{app}/ to the app and provisions Register, Storage, the PDP and Access
# Management from the app's own API. 200 = provisioned; 502 = a fetch or a push failed (the body names it).
result=$(mktemp)
trap 'rm -f "$result"' EXIT
code=$(curl -s -m 120 -o "$result" -w '%{http_code}' -X PUT "$PLATFORM/localtest/api/apps/$ORG/$APP" \
  -H 'Content-Type: application/json' -d "{\"url\":\"$FRONT_DOOR_URL\"}")
cat "$result"; echo
if [[ "$code" != "200" ]]; then
  echo "registration failed: HTTP $code" >&2
  exit 1
fi
echo "registered: HTTP $code"
if [[ "$EXAMPLE" == form-app ]]; then
  users="users Gunnar Skjema 30001, Gro Tester 30002, Siri Utenrolle 30003 (only regna on 530001)"
else
  users="the app's wwwroot/testData.json, or the stack's seed when it has none (e.g. Ola Nordmann 12345)"
fi
echo "open $PLATFORM/$ORG/$APP/ (log in as a test user at $PLATFORM/ first: $users)"
