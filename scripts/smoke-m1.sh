#!/usr/bin/env bash
# M1 smoke test: the frontend's flow through the front door against the running example app (scripts/run-example.sh).
#
#   scripts/smoke-m1.sh
#
# As the browser does: test user token as cookie, the XSRF pair of the index page. Instantiate, enriched, bootstrap-form,
# three patches (set a field, add a repeating-group row with test ops and a client generated altinnRowId, remove a
# field), form data from the app and directly from Storage, active instances, parties. The instance it creates is
# deleted at the end (hard delete through Storage), so the script can be run again. Prints PASS/FAIL per check and exits
# non-zero when any check fails. Environment: PLATFORM (default http://local.altinn.cloud:8000), USER_ID (30001), PARTY_ID (530001).
# shellcheck disable=SC2015  # "A && pass || bad" is intended: pass never fails
set -euo pipefail
# shellcheck source=lib-token.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib-token.sh"

PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
USER_ID=${USER_ID:-30001}
PARTY_ID=${PARTY_ID:-530001}
BASE=$PLATFORM/ttd/go-form-app
fail=0
tmp=$(mktemp -d)
GUID=""
TOKEN=""
cleanup() {
  if [[ -n $GUID && -n $TOKEN ]]; then
    curl -s -m 10 -o /dev/null -X DELETE -H "Authorization: Bearer $TOKEN" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$GUID?hard=true" || true
  fi
  rm -rf "$tmp"
}
trap cleanup EXIT

pass() { echo "PASS $1"; }
bad() { echo "FAIL $1"; fail=1; }
# py EXPR FILE: evaluates a Python expression over the JSON in FILE as `j`; true -> exit 0.
py() { python3 -I -c 'import json,sys; j=json.load(open(sys.argv[2])); sys.exit(0 if eval(sys.argv[1]) else 1)' "$1" "$2"; }

TOKEN=$(test_user_token "$PLATFORM" "$USER_ID") || { echo "FAIL token: no test user token from $PLATFORM"; exit 1; }
# The index page issues the XSRF pair (cookie AS-XSRF-TOKEN, readable cookie XSRF-TOKEN echoed in the header).
jar=$tmp/jar
curl -fsS -m 20 -o /dev/null -c "$jar" -b "AltinnStudioRuntime=$TOKEN" "$BASE/" || { echo "FAIL index page"; exit 1; }
XSRF=$(awk '$6=="XSRF-TOKEN"{print $7}' "$jar")
[[ -n $XSRF ]] || { echo "FAIL no XSRF-TOKEN cookie from the index page"; exit 1; }
COOKIES="AltinnStudioRuntime=$TOKEN; AS-XSRF-TOKEN=$(awk '$6=="AS-XSRF-TOKEN"{print $7}' "$jar"); XSRF-TOKEN=$XSRF"

# req NAME METHOD PATH WANT_STATUS [BODY]: response body in $tmp/body, headers in $tmp/headers.
req() {
  local name=$1 method=$2 path=$3 want=$4 body=${5:-}
  local args=(-s -m 30 -o "$tmp/body" -D "$tmp/headers" -w '%{http_code}' -X "$method" -H "Cookie: $COOKIES" -H "X-XSRF-TOKEN: $XSRF" -H 'Accept: application/json, text/plain, */*')
  [[ -z $body ]] || args+=(-H 'Content-Type: application/json' --data "$body")
  local got
  got=$(curl "${args[@]}" "$BASE$path" || true)
  if [[ $got == "$want" ]]; then pass "$name -> $got"; else bad "$name -> $got, want $want"; head -c 400 "$tmp/body" | sed 's/^/     /'; echo; fi
}
check() { if py "$2" "$tmp/body"; then pass "$1"; else bad "$1 ($2)"; head -c 400 "$tmp/body" | sed 's/^/     /'; echo; fi; }

# 1. Instantiate (the frontend does this at once when onEntry.show is new-instance).
req "instantiate" POST "/instances?instanceOwnerPartyId=$PARTY_ID&language=nb" 201
check "instantiate: instance in Task_1, one skjema element, owner party" \
  "j['process']['currentTask']['elementId']=='Task_1' and j['process']['status']=='idle' and len(j['data'])==1 and j['data'][0]['dataType']=='skjema' and j['instanceOwner']['party']['partyId']==$PARTY_ID"
grep -qi '^location: https://.*/ttd/go-form-app/instances/' "$tmp/headers" && pass "instantiate: Location header" || bad "instantiate: Location header: $(grep -i '^location' "$tmp/headers" || echo none)"
grep -qi '^content-type: application/json; charset=utf-8' "$tmp/headers" && pass "instantiate: content type" || bad "instantiate: content type"
GUID=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["id"].split("/")[1])' "$tmp/body")
EL=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["data"][0]["id"])' "$tmp/body")
INST=/instances/$PARTY_ID/$GUID

# 2. What the frontend loads next.
req "enriched" GET "$INST/enriched" 200
check "enriched: current task flags and process tasks" \
  "j['process']['currentTask']['write'] is True and j['process']['currentTask']['elementType']=='Task' and j['process']['processTasks'][0]['elementId']=='Task_1' and j['process']['workflow']['status']=='idle'"
req "parties (allowedtoinstantiatefilter)" GET "/api/v1/parties?allowedtoinstantiatefilter=true" 200
check "parties: the test user's party, SSN masked" "j[0]['partyId']==$PARTY_ID and j[0]['ssn'].endswith('*****')"
req "bootstrap-form" GET "$INST/bootstrap-form/Task_1?language=nb" 200
check "bootstrap-form: layout, schema, initial data, writable" \
  "'Side1' in j['layouts'] and j['dataModels']['skjema']['dataElementId']=='$EL' and j['dataModels']['skjema']['writable'] is True and j['dataModels']['skjema']['initialData']['navn'] is None and 'properties' in j['dataModels']['skjema']['schema']"
check "bootstrap-form: the OnInstantiate hook of the example set eier to the owner party" \
  "j['dataModels']['skjema']['initialData']['eier']=='$PARTY_ID' and j['dataModels']['skjema']['initialData']['antallTotalt'] is None"

# 3. Patches as the frontend sends them (exchanges 10, 16, 19 of docs/m1-reference).
IGN='"ignoredValidators":["DataAnnotations","Required","Expression"]'
patch() { req "$1" PATCH "$INST/data?language=nb" 200 "{\"patches\":[{\"dataElementId\":\"$EL\",\"patch\":$2}],$IGN}"; }
patch "patch 1: set navn" '[{"op":"test","path":"/navn","value":null},{"op":"replace","path":"/navn","value":"Ola"}]'
check "patch 1: the task hook computed fulltNavn from navn" "j['newDataModels'][0]['data']['fulltNavn']=='Ola'"
check "patch 1: new model has navn, others null; instance without owner party" \
  "j['newDataModels'][0]['data']['navn']=='Ola' and j['newDataModels'][0]['data']['varer'] is None and j['validationIssues']==[] and 'party' not in j['instance']['instanceOwner'] and j['instance']['data'][0]['size']>0"
ROW=$(python3 -I -c 'import uuid; print(uuid.uuid4())')
patch "patch 2: add a row" "[{\"op\":\"test\",\"path\":\"/varer\",\"value\":null},{\"op\":\"replace\",\"path\":\"/varer\",\"value\":[{\"altinnRowId\":\"$ROW\"}]}]"
check "patch 2: the row has the other properties as null; the data type hook made the total 0" \
  "j['newDataModels'][0]['data']['varer']==[{'altinnRowId':'$ROW','navn':None,'antall':None}] and j['newDataModels'][0]['data']['antallTotalt']==0"
patch "patch 2a: set a row quantity" '[{"op":"test","path":"/varer/0/antall","value":null},{"op":"replace","path":"/varer/0/antall","value":3}]'
check "patch 2a: the data type hook summed the quantities" "j['newDataModels'][0]['data']['antallTotalt']==3"
patch "patch 2b: set a row field" '[{"op":"test","path":"/varer/0/navn","value":null},{"op":"replace","path":"/varer/0/navn","value":"Epler"}]'
patch "patch 3: remove navn" '[{"op":"test","path":"/navn","value":"Ola"},{"op":"remove","path":"/navn"}]'
check "patch 3: navn is null again" "j['newDataModels'][0]['data']['navn'] is None and j['newDataModels'][0]['data']['varer'][0]['navn']=='Epler'"
patch "patch 4: the test op of the next edit passes" '[{"op":"test","path":"/navn","value":null},{"op":"replace","path":"/navn","value":"Kari"}]'
req "patch with a failing test op" PATCH "$INST/data?language=nb" 409 "{\"patches\":[{\"dataElementId\":\"$EL\",\"patch\":[{\"op\":\"test\",\"path\":\"/navn\",\"value\":\"x\"}]}],$IGN}"
check "409 is a problem with the previous model" "j['title']=='Precondition in patch failed' and j['previousModel']['navn']=='Kari' and j['patchOperationIndex']==0"
got=$(curl -s -o /dev/null -w '%{http_code}' -X PATCH -H "Cookie: $COOKIES" -H 'Content-Type: application/json' --data '{"patches":[]}' "$BASE$INST/data")
[[ $got == 400 ]] && pass "patch without X-XSRF-TOKEN -> 400" || bad "patch without X-XSRF-TOKEN -> $got, want 400"

# 4. Reload: data from the app, and directly from Storage as the stored application/json.
req "reload: bootstrap-form has the data" GET "$INST/bootstrap-form/Task_1?language=nb" 200
check "reload: initial data" "j['dataModels']['skjema']['initialData']['navn']=='Kari' and j['dataModels']['skjema']['initialData']['varer'][0]['navn']=='Epler' and j['dataModels']['skjema']['initialData']['varer'][0]['altinnRowId']=='$ROW' and 'initialValidationIssues' not in j['dataModels']['skjema']"
req "GET form data from the app" GET "$INST/data/$EL" 200
check "app data: all properties, no row ids" "j['navn']=='Kari' and j['alder'] is None and j['varer']==[{'navn':'Epler','antall':3}] and j['antallTotalt']==3 and j['fulltNavn']=='Kari'"
req "GET form data with includeRowId" GET "$INST/data/$EL?includeRowId=true" 200
check "app data with row ids" "j['varer'][0]['altinnRowId']=='$ROW'"
code=$(curl -s -m 20 -o "$tmp/storage" -D "$tmp/storage.headers" -w '%{http_code}' -H "Authorization: Bearer $TOKEN" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$GUID/data/$EL" || true)
if [[ $code == 200 ]] && grep -qi '^content-type: application/json' "$tmp/storage.headers" && py "j['navn']=='Kari' and j['varer'][0]['altinnRowId']=='$ROW' and j['varer'][0]['navn']=='Epler' and j['varer'][0]['antall']==3" "$tmp/storage"; then
  pass "Storage holds the data as application/json with the expected content"
else
  bad "Storage content: $code $(grep -i '^content-type' "$tmp/storage.headers" || true) $(head -c 300 "$tmp/storage")"
fi

# 5. Lists.
req "active instances" GET "/instances/$PARTY_ID/active" 200
check "active: the instance, with all five properties" "any(i['id']=='$PARTY_ID/$GUID' and set(i)=={'id','presentationTexts','dueBefore','lastChanged','lastChangedBy'} for i in j)"
req "enriched after the patches" GET "$INST/enriched" 200
req "unknown instance is 404" GET "/instances/$PARTY_ID/5ace6c3b-e76c-4ccf-a6da-de1e9957fddb/enriched" 404
req "select party" PUT "/api/v1/parties/$PARTY_ID" 200
[[ $(cat "$tmp/body") == "Party successfully updated" ]] && pass "select party answers the literal text" || bad "select party text: $(head -c 100 "$tmp/body")"

# 6. Negative checks: the runtime must not serve what Storage would (Storage ignores the party in the path), and the
# legacy token cookie is cookie authentication too.
req "instance under another party in the path is not served" GET "/instances/$((PARTY_ID + 1))/$GUID/enriched" 404
req "form data under another party in the path is not served" GET "/instances/$((PARTY_ID + 1))/$GUID/data/$EL" 404
got=$(curl -s -m 20 -o "$tmp/body" -w '%{http_code}' -X PATCH -H "Cookie: .ALTINNTOKEN=$TOKEN" -H 'Content-Type: application/json' --data '{"patches":[]}' "$BASE$INST/data")
[[ $got == 400 ]] && grep -q antiforgery "$tmp/body" && pass "PATCH with only the .ALTINNTOKEN cookie and no XSRF header -> 400" || bad "PATCH with only the .ALTINNTOKEN cookie -> $got, want 400"

if ((fail)); then echo "SMOKE M1: FAIL"; exit 1; fi
echo "SMOKE M1: PASS"
