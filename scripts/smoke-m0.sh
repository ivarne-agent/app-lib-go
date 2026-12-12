#!/usr/bin/env bash
# M0 smoke test: curl checks through the front door against the running example app (scripts/run-example.sh).
#
#   scripts/smoke-m0.sh
#
# Idempotent and read-only apart from the cookie refresh the keepAlive route performs. Prints PASS/FAIL per check and
# exits non-zero when any check fails. Environment: PLATFORM (default http://local.altinn.cloud:8000), USER_ID (30001).
set -euo pipefail
# shellcheck source=lib-token.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib-token.sh"

PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
USER_ID=${USER_ID:-30001}
BASE=$PLATFORM/ttd/go-form-app
fail=0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

TOKEN=$(test_user_token "$PLATFORM" "$USER_ID") || { echo "FAIL token: cannot get a test user token from $PLATFORM"; exit 1; }

# check NAME AUTH METHOD PATH EXPECTED_STATUS CONTENT_TYPE_REGEX [BODY_REGEX]
# AUTH is cookie, bearer or none. A redirect is not followed.
check() {
  local name=$1 auth=$2 method=$3 path=$4 want=$5 ctype=$6 body=${7:-}
  local args=(-s -m 20 -o "$tmp/body" -D "$tmp/headers" -w '%{http_code}' -X "$method")
  case $auth in
    cookie) args+=(-b "AltinnStudioRuntime=$TOKEN") ;;
    bearer) args+=(-H "Authorization: Bearer $TOKEN") ;;
  esac
  local got ct
  got=$(curl "${args[@]}" "$BASE$path" || true)
  ct=$(grep -i '^content-type:' "$tmp/headers" | head -1 | tr -d '\r' | cut -d' ' -f2- || true)
  local ok=1
  [[ $got == "$want" ]] || ok=0
  [[ -z $ctype || $ct =~ $ctype ]] || ok=0
  [[ -z $body ]] || grep -Eq "$body" "$tmp/body" || ok=0
  if ((ok)); then
    echo "PASS $name: $method $path ($auth) -> $got ${ct:-no content type}"
  else
    echo "FAIL $name: $method $path ($auth) -> $got ${ct:-no content type}, want $want ${ctype:+/ $ctype }${body:+/ body ~ $body}"
    head -c 300 "$tmp/body" | sed 's/^/     /'; echo
    fail=1
  fi
}

for auth in cookie bearer; do
  check "index ($auth)" $auth GET / 200 '^text/html' 'altinnAppGlobalData'
  check "index page route ($auth)" $auth GET /instance-selection 200 '^text/html'
  check "frontend js ($auth)" $auth GET /altinn-app-frontend/altinn-app-frontend.js 200 'javascript'
  check "frontend css ($auth)" $auth GET /altinn-app-frontend/altinn-app-frontend.css 200 '^text/css'
  check "applicationmetadata ($auth)" $auth GET /api/v1/applicationmetadata 200 '^application/json' '"id":"ttd/go-form-app"'
  check "authorizationpolicy ($auth)" $auth GET /api/v1/meta/authorizationpolicy 200 'xml'
  check "process ($auth)" $auth GET /api/v1/meta/process 200 'xml'
  check "applicationlanguages ($auth)" $auth GET /api/v1/applicationlanguages 200 '^application/json' '"language"'
  check "texts nb ($auth)" $auth GET /api/v1/texts/nb 200 '^application/json' '"resources"'
  check "applicationsettings ($auth)" $auth GET /api/v1/applicationsettings 200 '^application/json'
  check "footer ($auth)" $auth GET /api/v1/footer 200 '^text/plain' '"footer"'
  check "layouts ($auth)" $auth GET /api/layouts/Task_1 200 '^text/plain' '"Side1"'
  check "layoutsettings ($auth)" $auth GET /api/layoutsettings/Task_1 200 '^text/plain' '"order"'
  check "layoutsets is gone in v9 ($auth)" $auth GET /api/layoutsets 400 ''
  check "jsonschema ($auth)" $auth GET /api/jsonschema/skjema 200 '^text/plain' '"properties"'
  check "jsonschema unknown ($auth)" $auth GET /api/jsonschema/nope 404 'problem\+json'
  check "validationconfig ($auth)" $auth GET /api/validationconfig/skjema 200 'json' '"validations"'
  check "testData.json from wwwroot ($auth)" $auth GET /testData.json 200 'json' 'Skjema'
  check "parties ($auth)" $auth GET /api/v1/parties 200 '^application/json' '"partyId":530001'
  check "active instances ($auth)" $auth GET /instances/530001/active 200 '^application/json'
done
check "keepAlive (cookie)" cookie GET /api/authentication/keepAlive 200 ''
check "instantiate POST without owner is 400 (bearer, no csrf)" bearer POST /instances 400 'text/plain' 'instanceOwner'

check "anonymous index redirects to login" none GET / 302 '' ''
if grep -qi '^location: .*/authentication/api/v1/authentication?goto=' "$tmp/headers"; then
  echo "PASS anonymous redirect target is the platform login (goto=...)"
else
  echo "FAIL anonymous redirect target: $(grep -i '^location:' "$tmp/headers" || echo none)"; fail=1
fi
check "anonymous api is 401" none GET /api/v1/parties 401 ''
check "garbage token is 401" none GET /api/v1/parties 401 ''
got=$(curl -s -o /dev/null -w '%{http_code}' -H 'Authorization: Bearer abc.def.ghi' "$BASE/api/v1/parties" || true)
if [[ $got == 401 ]]; then echo "PASS garbage bearer token -> 401"; else echo "FAIL garbage bearer token -> $got, want 401"; fail=1; fi

# The front door's registry shows the app as provisioned.
if curl -fsS -m 10 "$PLATFORM/localtest/api/apps" | grep -q '"state":"succeeded"'; then
  echo "PASS front door shows ttd/go-form-app provisioned"
else
  echo "FAIL front door does not show ttd/go-form-app as provisioned"; fail=1
fi

if ((fail)); then echo "SMOKE M0: FAIL"; exit 1; fi
echo "SMOKE M0: PASS"
