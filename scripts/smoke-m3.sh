#!/usr/bin/env bash
# M3 smoke test: the reference process (docs/m3-reference/) through the front door against the running example app
# (scripts/run-example.sh).
#
#   scripts/smoke-m3.sh
#
# Checks: the validation 409 of process/next, run A (Task_1 -> Gateway_1 default -> Task_Pdf -> end), run B (Task_2,
# reject, confirm), the records of the workflow engine for both runs against docs/m3-reference/engine-records, and
# Storage's instance and instance events of run A. Every instance it creates is hard deleted at the end. Prints
# PASS/FAIL per check and exits non-zero when any check fails.
# Environment: PLATFORM (default http://local.altinn.cloud:8000), ENGINE (default
# http://workflow-engine.local.altinn.cloud:8000), USER_ID (30001), PARTY_ID (530001).
# shellcheck disable=SC2015  # "A && pass || bad" is intended: pass never fails
set -euo pipefail
# shellcheck source=lib-token.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib-token.sh"

PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
ENGINE=${ENGINE:-http://workflow-engine.local.altinn.cloud:8000}
USER_ID=${USER_ID:-30001}
PARTY_ID=${PARTY_ID:-530001}
BASE=$PLATFORM/ttd/go-form-app
REF=$(cd "$(dirname "${BASH_SOURCE[0]}")/../docs/m3-reference/engine-records" && pwd)
fail=0
tmp=$(mktemp -d)
GUIDS=()
TOKEN=""
cleanup() {
  local g org="" code
  org=$(curl -s -m 10 "$PLATFORM/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write" || true)
  for g in "${GUIDS[@]}"; do
    code=000
    if [[ -n $org ]]; then
      code=$(curl -s -m 10 -o /dev/null -w '%{http_code}' -X DELETE -H "Authorization: Bearer $org" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$g?hard=true" || true)
    fi
    if [[ $code != 200 && -n $TOKEN ]]; then
      curl -s -m 10 -o /dev/null -X DELETE -H "Authorization: Bearer $TOKEN" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$g?hard=true" || true
    fi
  done
  rm -rf "$tmp"
}
trap cleanup EXIT

pass() { echo "PASS $1"; }
bad() { echo "FAIL $1"; fail=1; }
# py EXPR FILE: evaluates a Python expression over the JSON in FILE as `j`; true -> exit 0.
py() { python3 -I -c 'import json,sys; j=json.load(open(sys.argv[2])); sys.exit(0 if eval(sys.argv[1]) else 1)' "$1" "$2"; }
# pyget EXPR FILE: prints a Python expression over the JSON in FILE.
pyget() { python3 -I -c 'import json,sys; j=json.load(open(sys.argv[2])); print(eval(sys.argv[1]))' "$1" "$2"; }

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
  local args=(-s -m 60 -o "$tmp/body" -D "$tmp/headers" -w '%{http_code}' -X "$method" -H "Cookie: $COOKIES" -H "X-XSRF-TOKEN: $XSRF" -H 'Accept: application/json, text/plain, */*')
  [[ -z $body ]] || args+=(-H 'Content-Type: application/json' --data "$body")
  local got
  got=$(curl "${args[@]}" "$BASE$path" || true)
  if [[ $got == "$want" ]]; then pass "$name -> $got"; else bad "$name -> $got, want $want"; head -c 400 "$tmp/body" | sed 's/^/     /'; echo; fi
}
check() { if py "$2" "$tmp/body"; then pass "$1"; else bad "$1 ($2)"; head -c 400 "$tmp/body" | sed 's/^/     /'; echo; fi; }

# instantiate: creates an instance, sets GUID, EL (the form data element) and INST.
instantiate() {
  req "$1" POST "/instances?instanceOwnerPartyId=$PARTY_ID&language=nb" 201
  GUID=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["id"].split("/")[1])' "$tmp/body")
  EL=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["data"][0]["id"])' "$tmp/body")
  GUIDS+=("$GUID")
  INST=/instances/$PARTY_ID/$GUID
  NEXT="$INST/process/next?language=nb&returnInstance=true"
}
patch() { req "$1" PATCH "$INST/data?language=nb" 200 "{\"patches\":[{\"dataElementId\":\"$EL\",\"patch\":$2}],\"ignoredValidators\":[]}"; }
# at TASK FLOW FLOWTYPE: the instance in $tmp/body is at the task.
at() {
  check "$1: at $2, flow $3, $4" "j['process']['currentTask']['elementId']=='$2' and j['process']['currentTask']['flow']==$3 and j['process']['currentTask']['flowType']=='$4' and j['process']['ended'] is None"
}
# ended: the instance in $tmp/body is ended and archived with exactly one generated PDF.
ended() {
  check "$1: ended, archived, one Kvittering.pdf generated from Task_Pdf" \
    "j['process']['ended'] and j['process']['endEvent']=='EndEvent_1' and j['process']['currentTask'] is None and j['status']['isArchived'] is True and j['process']['workflow']['status']=='idle' and [(d['dataType'],d['filename'],d['contentType'],d['references']) for d in j['data'] if d['dataType']=='ref-data-as-pdf']==[('ref-data-as-pdf','Kvittering.pdf','application/pdf',[{'value':'Task_Pdf','relation':'GeneratedFrom','valueType':'Task'}])] and len(j['data'])==2"
}

# 1. Validation: the required field is empty.
instantiate "instantiate"
A_GUID=$GUID
req "next with navn empty" PUT "$INST/process/next?language=nb" 409
check "validation 409: problem+json, title, detail and the required issue as .NET writes it" \
  "[(i['source'],i['field'],i['code'],i['severity'],i['description'],i['customTextKey'],i['dataElementId']) for i in j['validationIssues']]==[('Required','navn','required',1,'Feltet er påkrevd','validation_errors.required','$EL')] and j['title']=='Validation failed for task' and j['detail']=='1 validation errors found for task Task_1' and j['status']==409"
grep -qi '^content-type: *application/problem+json' "$tmp/headers" && pass "validation 409: content type application/problem+json" || { bad "validation 409: content type, headers: $(grep -i '^content-type' "$tmp/headers")"; }

# 2. Run A: nei -> Gateway_1 default -> PDF -> end.
patch "A: patch navn, harKommentar nei" '[{"op":"replace","path":"/navn","value":"Kari"},{"op":"replace","path":"/harKommentar","value":"nei"}]'
req "A: next" PUT "$NEXT" 200
ended "A"
PDF=$(pyget "[d['id'] for d in j['data'] if d['dataType']=='ref-data-as-pdf'][0]" "$tmp/body" 2>/dev/null || true)
req "A: GET the pdf" GET "$INST/data/$PDF" 200
head -c 4 "$tmp/body" | grep -q '^%PDF' && pass "A: the pdf starts with %PDF" || bad "A: the pdf does not start with %PDF"
req "A: next on the ended process" PUT "$INST/process/next?language=nb" 409
[[ $(cat "$tmp/body") == '{"status":409,"detail":"Process is ended.","validationIssues":null}' ]] && pass "A: ended body is exactly the .NET one" || { bad "A: ended body"; head -c 400 "$tmp/body"; echo; }

# 3. Run B: ja -> Task_2 -> reject -> Task_1 -> Task_2 -> confirm -> PDF -> end.
instantiate "B: instantiate"
B_GUID=$GUID
patch "B: patch navn, harKommentar ja, kommentar" '[{"op":"replace","path":"/navn","value":"Kari"},{"op":"replace","path":"/harKommentar","value":"ja"},{"op":"replace","path":"/kommentar","value":"Første kommentar"}]'
req "B: next" PUT "$NEXT" 200
at "B" Task_2 3 CompleteCurrentMoveToNext
check "B: Task_2 allows confirm and reject" "j['process']['currentTask']['actions']['confirm'] is True and j['process']['currentTask']['actions']['reject'] is True"
req "B: next reject" PUT "$NEXT" 200 '{"action":"reject"}'
at "B reject" Task_1 4 AbandonCurrentMoveToNext
req "B: next again" PUT "$NEXT" 200
at "B again" Task_2 5 CompleteCurrentMoveToNext
req "B: next confirm" PUT "$NEXT" 200 '{"action":"confirm"}'
ended "B"
req "B: process history" GET "$INST/process/history" 200
check "B: process history is not empty and has Task_2" "len(j['processHistory'])>0 and any(e['elementId']=='Task_2' for e in j['processHistory'])"

# 4. The workflow engine's records against the .NET reference.
engine_check() { # NAME GUID REFFILE
  if ! curl -fsS -m 20 -o "$tmp/engine.json" "$ENGINE/api/v1/ttd%2Fgo-form-app/workflows?collectionKey=$2&includeState=false"; then bad "$1: engine records not readable"; return; fi
  local out
  if out=$(python3 -I - "$tmp/engine.json" "$3" <<'PY'
import json, re, sys
D = re.compile(r'[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}')
N = re.compile(r'[0-9a-f]{32}')
def norm(s):
    s = D.sub('<guid>', s)
    s = N.sub('<guid>', s)
    return re.sub(r'^(process-next-operation-<guid>)-\d+$', r'\1-<n>', s)
def shape(path):
    ws = [w for w in json.load(open(path))['data'] if not w['operationId'].startswith('Process next: StartEvent_1')]
    ws.sort(key=lambda w: w['createdAt'])
    return [{
        'operationId': w['operationId'],
        'idempotencyKey': norm(w['idempotencyKey']),
        'labels': {k: norm(str(v)) for k, v in (w.get('labels') or {}).items()},
        'overallStatus': w['overallStatus'],
        'steps': [{'operationId': s['operationId'], 'labels': {k: norm(str(v)) for k, v in (s.get('labels') or {}).items()},
                   'command.type': s['command']['type'], 'status': s['status']}
                  for s in sorted(w['steps'], key=lambda s: s['processingOrder'])],
    } for w in ws]
got, want = shape(sys.argv[1]), shape(sys.argv[2])
if len(got) != len(want):
    print(f'{len(got)} workflows, want {len(want)}: {[w["operationId"] for w in got]}'); sys.exit(1)
for n, (g, w) in enumerate(zip(got, want)):
    for k in w:
        if g[k] != w[k]:
            print(f'workflow {n} ({w["operationId"]}) field {k}: got {g[k]!r}, want {w[k]!r}'); sys.exit(1)
PY
  ); then pass "$1: engine workflows equal the .NET reference ($(python3 -I -c 'import json,sys; print(len(json.load(open(sys.argv[1]))["data"]))' "$tmp/engine.json") workflows read)"; else bad "$1: engine workflows differ: $out"; fi
}
engine_check "run A" "$A_GUID" "$REF/A-workflows.json"
engine_check "run B" "$B_GUID" "$REF/B-workflows.json"

# 5. Storage's records of run A, read with a service owner token.
ORG=$(curl -fsS -m 10 "$PLATFORM/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write") || { echo "FAIL no service owner token"; fail=1; ORG=""; }
if [[ -n $ORG ]]; then
  S=$PLATFORM/storage/api/v1/instances/$PARTY_ID/$A_GUID
  if curl -fsS -m 20 -o "$tmp/body" -H "Authorization: Bearer $ORG" "$S"; then
    check "storage instance A: ended, EndEvent_1, no current task, archived, skjema and ref-data-as-pdf" \
      "j['process']['ended'] and j['process']['endEvent']=='EndEvent_1' and not j['process'].get('currentTask') and j['status']['isArchived'] is True and [d['dataType'] for d in j['data']]==['skjema','ref-data-as-pdf']"
  else bad "storage instance A: not readable"; fi
  if curl -fsS -m 20 -o "$tmp/body" -H "Authorization: Bearer $ORG" "$S/events"; then
    # The process_* and Submited events from the first process_EndTask on, as groups of equal timestamps (Storage
    # returns events with the same `created` in no fixed order; the process steps of one commit share a timestamp).
    # Go starts the process in the request and logs no process_StartEvent/process_StartTask(Task_1) (design D5).
    GROUPS_="[sorted(e['eventType'] for e in g) for _, g in __import__('itertools').groupby(sorted((e for e in j['instanceEvents'] if e['eventType'].startswith('process_') or e['eventType']=='Submited'), key=lambda e: e['created']), key=lambda e: e['created'])]"
    check "storage instanceevents A: process events from the first EndTask equal the .NET capture" \
      "(lambda g: g[[n for n,x in enumerate(g) if 'process_EndTask' in x][0]:])($GROUPS_)==[['process_EndTask','process_StartTask'],['Submited','process_EndEvent','process_EndTask']]"
  else bad "storage instanceevents A: not readable"; fi
fi

if ((fail)); then echo "SMOKE M3: FAIL"; exit 1; fi
echo "SMOKE M3: PASS"
