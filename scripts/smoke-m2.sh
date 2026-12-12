#!/usr/bin/env bash
# M2 smoke test: validation through the front door against the running example app (scripts/run-example.sh).
#
#   scripts/smoke-m2.sh
#
# Instantiates, then checks what the backend says about the data: the initial validation in bootstrap-form, the
# validationIssues of PATCH as the frontend sends it (its own three validators ignored) and with nothing ignored,
# and GET validate with the required validator, the expression validations of models/skjema.validation.json, the JSON
# schema (source DataAnnotations), the example's own validator, hidden data and the calculation of
# models/skjema.calculation.json. The instance it creates is deleted
# at the end. Prints PASS/FAIL per check and exits non-zero when any check fails.
# Environment: PLATFORM (default http://local.altinn.cloud:8000), USER_ID (30001), PARTY_ID (530001).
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

req "instantiate" POST "/instances?instanceOwnerPartyId=$PARTY_ID&language=nb" 201
GUID=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["id"].split("/")[1])' "$tmp/body")
EL=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["data"][0]["id"])' "$tmp/body")
INST=/instances/$PARTY_ID/$GUID
# S: "source field code" of every issue of a flat list, sorted. P: the same for the pairs of a PATCH response.
S="sorted(i['source']+' '+(i['field'] or '')+' '+i['code'] for i in j)"
P="{p['source']: sorted((i['field'] or '')+' '+i['code'] for i in p['issues']) for p in j['validationIssues']}"

# 1. A new instance: the required field of the layout is empty.
req "bootstrap-form" GET "$INST/bootstrap-form/Task_1?language=nb" 200
check "bootstrap-form: initialValidationIssues has the required issue as .NET writes it" \
  "[(i['source'],i['field'],i['code'],i['severity'],i['description'],i['customTextKey'],i['componentId'],i['dataElementId'],i['customTextParameters']['componentTitle']) for i in j['dataModels']['skjema']['initialValidationIssues']]==[('Required','navn','required',1,'Feltet er påkrevd','validation_errors.required','navn','$EL','Fornavn')]"
check "bootstrap-form: no task issues, the expression validation config is passed to the frontend" \
  "'validationIssues' not in j and 'etternavn' in j['dataModels']['skjema']['expressionValidationConfig']['validations']"
req "validate (en)" GET "$INST/validate?language=en" 200
check "validate: the same issue, described in English" "$S==['Required navn required'] and j[0]['description']=='Field is required'"

# 2. PATCH as the frontend sends it: only the app's own validator answers, and only when its paths changed.
IGN='"ignoredValidators":["DataAnnotations","Required","Expression"]'
patch() { req "$1" PATCH "$INST/data?language=nb" 200 "{\"patches\":[{\"dataElementId\":\"$EL\",\"patch\":$2}],${3:-$IGN}}"; }
patch "patch navn" '[{"op":"test","path":"/navn","value":null},{"op":"replace","path":"/navn","value":"Ola"}]'
check "patch navn: no validator of the app ran" "j['validationIssues']==[]"
check "patch navn: the calculation of models/skjema.calculation.json wrote initialer" "j['newDataModels'][0]['data']['initialer']=='O'"
patch "patch alder 12" '[{"op":"test","path":"/alder","value":null},{"op":"replace","path":"/alder","value":12}]'
check "patch alder 12: the app's validator asks for a comment" "$P=={'data-skjema-1': ['kommentar kommentar.mangler']}"
check "patch alder 12: the issue has the app's text, the element and severity error" \
  "[(i['description'],i['dataElementId'],i['severity'],i['customTextKey']) for i in j['validationIssues'][0]['issues']]==[('Skriv en kommentar når alderen er under 18 år','$EL',1,'kommentar.mangler')]"
patch "patch alder 40" '[{"op":"test","path":"/alder","value":12},{"op":"replace","path":"/alder","value":40}]'
check "patch alder 40: the validator ran and found nothing, so the frontend drops the issue" "$P=={'data-skjema-1': []}"

# 3. Nothing ignored: the built-in validators answer too, each with its own entry.
ROW=$(python3 -I -c 'import uuid; print(uuid.uuid4())')
patch "patch: last name like the first, age over the maximum, a forbidden row" \
  "[{\"op\":\"replace\",\"path\":\"/etternavn\",\"value\":\"OLA\"},{\"op\":\"replace\",\"path\":\"/alder\",\"value\":200},{\"op\":\"replace\",\"path\":\"/varer\",\"value\":[{\"altinnRowId\":\"$ROW\",\"navn\":\"Sprit\",\"antall\":0}]}]" \
  '"ignoredValidators":[]'
check "all validators: Required, Expression, DataAnnotations and the app's" \
  "$P=={'Required': [], 'Expression': ['etternavn etternavn.likt', 'varer[0].navn vare.forbudt'], 'DataAnnotations': ['alder maximum', 'varer[0].antall minimum'], 'data-skjema-1': []}"
check "expression issues: warning and error, text key as code" \
  "sorted((i['code'],i['severity'],i['customTextKey']) for p in j['validationIssues'] if p['source']=='Expression' for i in p['issues'])==[('etternavn.likt',2,'etternavn.likt'),('vare.forbudt',1,'vare.forbudt')]"
check "schema issues: the frontend's text with the limit filled in" \
  "sorted(i['description'] for p in j['validationIssues'] if p['source']=='DataAnnotations' for i in p['issues'])==['Minste gyldig tall er 1','Største gyldig tall er 150']"

# 4. GET validate: everything, and the filters.
ALL="['DataAnnotations alder maximum', 'DataAnnotations varer[0].antall minimum', 'Expression etternavn etternavn.likt', 'Expression varer[0].navn vare.forbudt']"
req "validate" GET "$INST/validate?language=nb" 200
check "validate: all issues of the task" "$S==$ALL"
check "validate: every issue names the data element" "all(i['dataElementId']=='$EL' for i in j)"
req "validate, ignoredValidators" GET "$INST/validate?ignoredValidators=DataAnnotations,Required,Expression" 200
check "validate with the frontend's three ignored: nothing left" "j==[]"
req "validate, onlyIncrementalValidators=false" GET "$INST/validate?onlyIncrementalValidators=false" 200
check "no validator of this runtime is non-incremental" "j==[]"

# 5. Hidden data: kommentar is hidden unless harKommentar is ja. A too long comment counts only when it is shown.
LONG=$(python3 -I -c 'print("x"*501)')
patch "patch: valid data, a too long comment while it is hidden" \
  "[{\"op\":\"replace\",\"path\":\"/etternavn\",\"value\":\"Nordmann\"},{\"op\":\"replace\",\"path\":\"/alder\",\"value\":40},{\"op\":\"replace\",\"path\":\"/varer/0/navn\",\"value\":\"Epler\"},{\"op\":\"replace\",\"path\":\"/varer/0/antall\",\"value\":2},{\"op\":\"replace\",\"path\":\"/harKommentar\",\"value\":\"nei\"},{\"op\":\"replace\",\"path\":\"/kommentar\",\"value\":\"$LONG\"}]"
req "validate with the comment hidden" GET "$INST/validate" 200
check "hidden data gives no schema issue" "j==[]"
patch "patch: show the comment" '[{"op":"replace","path":"/harKommentar","value":"ja"}]'
req "validate with the comment shown" GET "$INST/validate" 200
check "shown data does" "$S==['DataAnnotations kommentar maxLength']"
req "GET form data" GET "$INST/data/$EL" 200
check "validation removed nothing from the stored data" "len(j['kommentar'])==501 and j['varer'][0]['navn']=='Epler'"

# 6. Authentication and addressing.
got=$(curl -s -m 20 -o /dev/null -w '%{http_code}' "$BASE$INST/validate")
[[ $got == 401 ]] && pass "validate without a token -> 401" || bad "validate without a token -> $got, want 401"
req "validate under another party in the path" GET "/instances/$((PARTY_ID + 1))/$GUID/validate" 404

if ((fail)); then echo "SMOKE M2: FAIL"; exit 1; fi
echo "SMOKE M2: PASS"
