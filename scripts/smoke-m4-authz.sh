#!/usr/bin/env bash
# M4 smoke test of the deny matrix (design/m4.md 4.2) against the REAL PDP of the full localtest stack.
#
#   scripts/smoke-m4-authz.sh                   # skips (exit 0) unless the stack runs in full mode
#   FORCE=1 scripts/smoke-m4-authz.sh           # run anyway (debugging; against minimal the deny checks fail)
#   scripts/smoke-m4-authz.sh --policy-variant  # also the policy variant row (not implemented, prints SKIP)
#
# Checks (numbers are the rows of 4.2): 1 control (30001 level 3: instantiate 201, PATCH 200, enriched 200);
# 2 level 2 instantiate 403 with {"RequiredAuthenticationLevel":"3"}; 3 level 2 process/next 403; 4 level 2 enriched
# (200 with read/write false, or 403); 5 other party (instantiate 403, GET of 30002's instance 403); 6 user 30003
# (regna on 530001, which the policy does not grant) instantiate on 530001 403; 7 undeclared action "foo" 403; 8 org ttd GET 200 and confirm 403 in Task_2;
# 9 other org GET 403; 10 policy variant (SKIP); 11 PDP unreachable (SKIP, manual). Every instance it creates is hard
# deleted at the end. Prints PASS/FAIL/SKIP per check and exits non-zero when any check fails.
# The Go app has no plain "GET instance" route, so "GET instance" rows use GET .../enriched (the app route that reads the
# instance through Storage's PEP).
# Environment: PLATFORM (default http://local.altinn.cloud:8000), FORCE.
# Lint: shellcheck -x -P SCRIPTDIR scripts/smoke-m4-authz.sh
# shellcheck disable=SC2015  # "A && pass || bad" is intended: pass never fails
set -euo pipefail
here=$(dirname "${BASH_SOURCE[0]}")
# shellcheck source=lib-token.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib-token.sh"

mode=$("$here/stack-mode.sh")
if [[ $mode != full && ${FORCE:-} != 1 ]]; then
  echo "SKIP smoke-m4-authz: the stack is in $mode mode; the deny matrix needs the real PDP of the full stack (scripts/localtest-up.sh --full --switch, design/m4.md WP S2)"
  exit 0
fi

PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
BASE=$PLATFORM/ttd/go-form-app
SCOPES="altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write"
policy_variant=0
for a in "$@"; do
  case $a in
    --policy-variant) policy_variant=1 ;;
    *) echo "unknown argument $a" >&2; exit 2 ;;
  esac
done

fail=0
tmp=$(mktemp -d)
INSTS=() # "partyId/guid"
# The instances are hard deleted as their owner: the example policy gives the service owner no "delete" (rule 2), so
# the real PDP refuses an org token here (the minimal stack's permit-all PDP did not). The owner of party 5300NN is
# user 300NN.
cleanup() {
  local i tok code
  for i in "${INSTS[@]}"; do
    code=000
    tok=$(test_user_token "$PLATFORM" "30${i:3:3}" 2>/dev/null || true)
    if [[ -n $tok ]]; then
      code=$(curl -s -m 10 -o /dev/null -w '%{http_code}' -X DELETE -H "Authorization: Bearer $tok" "$PLATFORM/storage/api/v1/instances/$i?hard=true" || true)
    fi
    [[ $code == 200 ]] || echo "WARN could not hard delete instance $i (status $code)"
  done
  rm -rf "$tmp"
}
trap cleanup EXIT

pass() { echo "PASS $1"; }
bad() { echo "FAIL $1"; fail=1; }
skip() { echo "SKIP $1"; }
# py EXPR FILE: evaluates a Python expression over the JSON in FILE as `j`; true -> exit 0.
py() { python3 -I -c 'import json,sys; j=json.load(open(sys.argv[2])); sys.exit(0 if eval(sys.argv[1]) else 1)' "$1" "$2" 2>/dev/null; }
pyget() { python3 -I -c 'import json,sys; j=json.load(open(sys.argv[2])); print(eval(sys.argv[1]))' "$1" "$2"; }
dump() { head -c 400 "$tmp/body" | sed 's/^/     /'; echo; }

# Principals: WHO is a label; COOKIES[WHO] and XSRF[WHO] hold the browser credentials of a user token, BEARER[WHO] the
# token of an org. login WHO USER_ID LEVEL: the index page issues the XSRF pair (cookie AS-XSRF-TOKEN, readable cookie
# XSRF-TOKEN echoed in the header); it is not required to answer 200 (level 2 may be refused).
declare -A COOKIES XSRF BEARER
login() {
  local who=$1 t jar=$tmp/jar-$1
  t=$(AUTH_LEVEL=$3 test_user_token "$PLATFORM" "$2" 2>/dev/null) || { echo "WARN no test user token for $2 level $3 from $PLATFORM"; return 1; }
  curl -s -m 20 -o /dev/null -c "$jar" -b "AltinnStudioRuntime=$t" "$BASE/" || true
  XSRF[$who]=$(awk '$6=="XSRF-TOKEN"{print $7}' "$jar" 2>/dev/null || true)
  COOKIES[$who]="AltinnStudioRuntime=$t; AS-XSRF-TOKEN=$(awk '$6=="AS-XSRF-TOKEN"{print $7}' "$jar" 2>/dev/null || true); XSRF-TOKEN=${XSRF[$who]}"
}
# orglogin WHO ORG ORGNUMBER: BEARER[WHO] is empty when the token endpoint refuses.
orglogin() {
  BEARER[$1]=$(curl -fsS -m 10 "$PLATFORM/Home/GetTestOrgToken?org=$2&orgNumber=$3&authenticationLevel=3&scopes=$SCOPES" 2>/dev/null || true)
}

# call WHO METHOD PATH [BODY]: sets $got; response body in $tmp/body.
call() {
  local who=$1 method=$2 path=$3 body=${4:-}
  local args=(-s -m 60 -o "$tmp/body" -w '%{http_code}' -X "$method" -H 'Accept: application/json, text/plain, */*')
  if [[ -n ${BEARER[$who]:-} ]]; then args+=(-H "Authorization: Bearer ${BEARER[$who]}")
  else args+=(-H "Cookie: ${COOKIES[$who]}" -H "X-XSRF-TOKEN: ${XSRF[$who]}"); fi
  [[ -z $body ]] || args+=(-H 'Content-Type: application/json' --data "$body")
  got=$(curl "${args[@]}" "$BASE$path" || true)
}
# req NAME WHO METHOD PATH WANT [BODY]
req() {
  local name=$1 want=$5
  call "$2" "$3" "$4" "${6:-}"
  if [[ $got == "$want" ]]; then pass "$name -> $got"; else bad "$name -> $got, want $want"; dump; fi
}
check() { if py "$2" "$tmp/body"; then pass "$1"; else bad "$1 ($2)"; dump; fi; }

# make WHO PARTY: instantiates as WHO (must succeed), sets GUID and EL. Not a check; failure aborts the dependent checks.
make() {
  call "$1" POST "/instances?instanceOwnerPartyId=$2&language=nb"
  if [[ $got != 201 ]]; then GUID=""; echo "     setup: instantiate as $1 on $2 -> $got"; return 1; fi
  GUID=$(pyget 'j["id"].split("/")[1]' "$tmp/body")
  EL=$(pyget 'j["data"][0]["id"]' "$tmp/body")
  INSTS+=("$2/$GUID")
}
patch() { # NAME WHO PARTY GUID EL PATCHJSON
  req "$1" "$2" PATCH "/instances/$3/$4/data?language=nb" 200 "{\"patches\":[{\"dataElementId\":\"$5\",\"patch\":$6}],\"ignoredValidators\":[]}"
}

login u1l3 30001 3 || { echo "FAIL token for 30001"; exit 1; }
login u1l2 30001 2 || { echo "FAIL token for 30001 level 2"; exit 1; }
have2=1 have3=1
login u2l3 30002 3 || have2=0
login u3l3 30003 3 || have3=0
orglogin ttd ttd 991825827
orglogin skd skd 974761076

# 1. Control.
CTRL=""
echo "--- 1. control: 30001 level 3 on own party"
req "1 instantiate" u1l3 POST "/instances?instanceOwnerPartyId=530001&language=nb" 201
if [[ $got == 201 ]]; then
  CTRL=$(pyget 'j["id"].split("/")[1]' "$tmp/body"); CEL=$(pyget 'j["data"][0]["id"]' "$tmp/body"); INSTS+=("530001/$CTRL")
  patch "1 patch data" u1l3 530001 "$CTRL" "$CEL" '[{"op":"replace","path":"/navn","value":"Kari"},{"op":"replace","path":"/harKommentar","value":"ja"},{"op":"replace","path":"/kommentar","value":"Kommentar"}]'
  req "1 enriched" u1l3 GET "/instances/530001/$CTRL/enriched" 200
  check "1 enriched: read and write true" "j['process']['currentTask']['read'] is True and j['process']['currentTask']['write'] is True"
else
  echo "     control failed; the checks on the control instance are skipped"
fi

# 2. Level 2 instantiate.
echo "--- 2. level 2 instantiate"
call u1l2 POST "/instances?instanceOwnerPartyId=530001&language=nb"
if [[ $got == 403 ]]; then pass "2 level 2 instantiate -> 403"; else bad "2 level 2 instantiate -> $got, want 403"; dump; fi
if [[ $got == 201 ]]; then INSTS+=("530001/$(pyget 'j["id"].split("/")[1]' "$tmp/body")"); fi
if py "j=={'RequiredAuthenticationLevel':'3'} and isinstance(j['RequiredAuthenticationLevel'],str)" "$tmp/body"; then
  pass '2 body is {"RequiredAuthenticationLevel":"3"}'
else bad '2 body is not {"RequiredAuthenticationLevel":"3"}'; dump; fi

# 3 and 4. Level 2 on the control instance.
echo "--- 3, 4. level 2 on the control instance"
if [[ -n $CTRL ]]; then
  req "3 level 2 process/next" u1l2 PUT "/instances/530001/$CTRL/process/next?language=nb" 403
  call u1l2 GET "/instances/530001/$CTRL/enriched"
  if [[ $got == 403 ]]; then pass "4 level 2 enriched -> 403 (Storage refused the instance read)"
  elif [[ $got == 200 ]]; then
    if py "j['process']['currentTask']['read'] is False and j['process']['currentTask']['write'] is False" "$tmp/body"; then
      pass "4 level 2 enriched -> 200 with read and write false"
    else bad "4 level 2 enriched -> 200 but read/write are not both false"; dump; fi
  else bad "4 level 2 enriched -> $got, want 200 (flags false) or 403"; dump; fi
else skip "3, 4 no control instance"; fi

# 5. Other party. The app reads the party unchecked (as .NET), so the 403 comes from the PDP/Storage, not Register.
echo "--- 5. 30001 level 3 on party 530002"
req "5 instantiate on party 530002" u1l3 POST "/instances?instanceOwnerPartyId=530002&language=nb" 403
if [[ $got == 201 ]]; then INSTS+=("530002/$(pyget 'j["id"].split("/")[1]' "$tmp/body")"); fi
if ((have2)) && make u2l3 530002; then
  req "5 GET enriched of 30002's instance" u1l3 GET "/instances/530002/$GUID/enriched" 403
else skip "5 GET of 30002's instance: could not create it"; fi

# 6. A relation without a usable role. Not 30003's own party: Access Management gives every person "privatperson"
# (legacy code priv) on their own party, whatever testData.json says, so rule 1 permits there.
echo "--- 6. 30003 (role regna on 530001 only) level 3"
if ((have3)); then
  req "6 instantiate on 530001 (regna, not in the policy)" u3l3 POST "/instances?instanceOwnerPartyId=530001&language=nb" 403
  if [[ $got == 201 ]]; then INSTS+=("530001/$(pyget 'j["id"].split("/")[1]' "$tmp/body")"); fi
else skip "6 no token for 30003 (the stack does not know the user: testData.json not loaded)"; fi

# 7. Undeclared action.
echo "--- 7. undeclared action"
if [[ -n $CTRL ]]; then
  req "7 process/next action foo" u1l3 PUT "/instances/530001/$CTRL/process/next?language=nb" 403 '{"action":"foo"}'
else skip "7 no control instance"; fi

# 8. Org ttd.
echo "--- 8. org ttd"
if [[ -z ${BEARER[ttd]} ]]; then skip "8 no ttd org token"
else
  if [[ -n $CTRL ]]; then req "8 org ttd GET enriched" ttd GET "/instances/530001/$CTRL/enriched" 200
  else skip "8 org ttd GET instance: no control instance"; fi
  if make u1l3 530001; then
    patch "8 setup: patch (run B path)" u1l3 530001 "$GUID" "$EL" '[{"op":"replace","path":"/navn","value":"Kari"},{"op":"replace","path":"/harKommentar","value":"ja"},{"op":"replace","path":"/kommentar","value":"Kommentar"}]'
    B=$GUID
    req "8 setup: next to Task_2" u1l3 PUT "/instances/530001/$B/process/next?language=nb&returnInstance=true" 200
    if py "j['process']['currentTask']['elementId']=='Task_2'" "$tmp/body"; then
      req "8 org ttd process/next confirm in Task_2" ttd PUT "/instances/530001/$B/process/next?language=nb" 403 '{"action":"confirm"}'
    else skip "8 org confirm: instance is not in Task_2"; fi
  else skip "8 org confirm: could not create an instance"; fi
fi

# 9. Other org.
echo "--- 9. org skd"
if [[ -z ${BEARER[skd]} ]]; then skip "9 the token endpoint refused org skd 974761076"
elif [[ -n $CTRL ]]; then req "9 org skd GET enriched" skd GET "/instances/530001/$CTRL/enriched" 403
else skip "9 no control instance"; fi

# 10. Policy variant.
echo "--- 10. policy variant"
if ((policy_variant)); then
  # TODO(design/m4.md 4.2): back up examples/form-app/App/config/authorization/policy.xml, remove org write from
  # rule 2, re-register the app with the front door (registration fetches the policy), run a submit and expect 504,
  # restore the file and re-register again in a trap. Needs a re-registration that this script must not trigger.
  skip "10 policy variant: not implemented: needs re-registration, see design/m4.md 4.2"
else skip "10 policy variant: only behind --policy-variant (it re-registers the app)"; fi

# 11. PDP unreachable.
echo "--- 11. PDP unreachable"
skip "11 PDP unreachable: needs the app restarted with PlatformSettings__ApiAuthorizationEndpoint pointing at a dead URL; run manually"

if ((fail)); then echo "SMOKE M4 AUTHZ: FAIL"; exit 1; fi
echo "SMOKE M4 AUTHZ: PASS"
