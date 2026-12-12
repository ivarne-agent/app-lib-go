#!/usr/bin/env bash
# M4 smoke test of the process failure paths (design/m4.md 1.2): faults injected into the workflow engine's
# callbacks of the example app, run against the real engine and Storage of the localtest stack.
#
#   scripts/smoke-m4-process.sh                 # F-a .. F-h, F-k, F-l
#   scripts/smoke-m4-process.sh --destructive   # also F-i (app killed mid-callback) and F-j (app unregistered)
#   scripts/smoke-m4-process.sh F-b F-h         # only these cases
#
# The example app must run with the test-only fault injection (examples/form-app/faults.go) and a short wait for the
# chain, so the script restarts it on port 5005 with FORMAPP_TEST_FAULTS=1 APP_PROCESS_WAIT_TIMEOUT=15s through
# scripts/run-example.sh, and at the end restarts it once more without them (fault injection off). Pass --keep-test-app
# to leave it in test mode, or --no-restart when it already runs in test mode.
#
# Each case uses its own instance (Task_1 with harKommentar nei: Task_1 -> Task_Pdf -> end), sets its faults keyed by
# that instance, checks the HTTP answers, the engine's records and the final instance, and clears its faults. Every
# instance is hard deleted at the end; a workflow left active or failed is cancelled first. Prints PASS/FAIL per check
# and exits non-zero when any check fails.
# Environment: PLATFORM (default http://local.altinn.cloud:8000), ENGINE (default
# http://workflow-engine.local.altinn.cloud:8000), USER_ID (30001), PARTY_ID (530001), WAIT (15s, the app's
# APP_PROCESS_WAIT_TIMEOUT).
# shellcheck disable=SC2015  # "A && pass || bad" is intended: pass never fails
set -euo pipefail
# shellcheck source=lib-token.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib-token.sh"

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
ENGINE=${ENGINE:-http://workflow-engine.local.altinn.cloud:8000}
NS="ttd%2Fgo-form-app"
USER_ID=${USER_ID:-30001}
PARTY_ID=${PARTY_ID:-530001}
WAIT=${WAIT:-15s}
WAIT_S=${WAIT%s}
BASE=$PLATFORM/ttd/go-form-app
LOG=${RUN_DIR:-$ROOT/scripts/.run}/ttd-go-form-app.log

destructive=0 restart=1 keep=0
CASES=()
for a in "$@"; do
  case $a in
    --destructive) destructive=1 ;;
    --no-restart) restart=0 ;;
    --keep-test-app) keep=1 ;;
    F-*) CASES+=("$a") ;;
    *) echo "unknown argument $a" >&2; exit 2 ;;
  esac
done
want_case() { # NAME: the case runs
  local c
  if ((${#CASES[@]} == 0)); then
    [[ $1 != F-i && $1 != F-j ]] || ((destructive))
    return
  fi
  for c in "${CASES[@]}"; do [[ $c == "$1" ]] && return 0; done
  return 1
}

fail=0
tmp=$(mktemp -d)
GUIDS=()
TOKEN=""
start_app() { # test|normal
  if [[ $1 == test ]]; then
    FORMAPP_TEST_FAULTS=1 APP_PROCESS_WAIT_TIMEOUT=$WAIT "$ROOT/scripts/run-example.sh" >"$tmp/run-example.out" 2>&1
  else
    env -u FORMAPP_TEST_FAULTS -u APP_PROCESS_WAIT_TIMEOUT "$ROOT/scripts/run-example.sh" >"$tmp/run-example.out" 2>&1
  fi || { echo "FAIL run-example.sh ($1):"; tail -5 "$tmp/run-example.out"; return 1; }
}
orgtoken() {
  curl -s -m 10 "$PLATFORM/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn%3Aserviceowner%20altinn%3Aserviceowner%2Finstances.read%20altinn%3Aserviceowner%2Finstances.write" || true
}
cleanup() {
  local g org code id
  org=$(orgtoken)
  for g in "${GUIDS[@]}"; do
    curl -s -m 10 -o /dev/null -X DELETE "$BASE/_test/faults?instance=$g" || true
    # Workflows that would keep calling back for a deleted instance: cancel them.
    for id in $(curl -s -m 10 "$ENGINE/api/v1/$NS/workflows?collectionKey=$g&includeState=false" 2>/dev/null |
      python3 -I -c 'import json,sys
try: d=json.load(sys.stdin)["data"]
except Exception: d=[]
print(" ".join(w["databaseId"] for w in d if w["overallStatus"] in ("Enqueued","Processing","Requeued","Waiting","Held","Failed")))' || true); do
      curl -s -m 10 -o /dev/null -X POST "$ENGINE/api/v1/$NS/workflows/$id/cancel" || true
    done
    code=000
    if [[ -n $org ]]; then
      code=$(curl -s -m 10 -o /dev/null -w '%{http_code}' -X DELETE -H "Authorization: Bearer $org" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$g?hard=true" || true)
    fi
    if [[ $code != 200 && -n $TOKEN ]]; then
      curl -s -m 10 -o /dev/null -X DELETE -H "Authorization: Bearer $TOKEN" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$g?hard=true" || true
    fi
  done
  if ((restart && !keep)); then
    start_app normal && echo "app restarted without fault injection" || echo "WARN could not restart the app without fault injection"
  fi
  rm -rf "$tmp"
}
trap cleanup EXIT

pass() { echo "PASS $1"; }
bad() { echo "FAIL $1"; fail=1; }
# py EXPR FILE: evaluates a Python expression over the JSON in FILE as `j`; true -> exit 0.
py() { python3 -I -c 'import json,sys; j=json.load(open(sys.argv[2])); sys.exit(0 if eval(sys.argv[1]) else 1)' "$1" "$2"; }
pyget() { python3 -I -c 'import json,sys; j=json.load(open(sys.argv[2])); print(eval(sys.argv[1]))' "$1" "$2"; }

if ((restart)); then
  start_app test || exit 1
fi
if [[ $(curl -s -m 5 -o /dev/null -w '%{http_code}' "$BASE/_test/faults") != 200 ]]; then
  echo "FAIL the app does not run with FORMAPP_TEST_FAULTS=1 ($BASE/_test/faults)"; exit 1
fi

TOKEN=$(test_user_token "$PLATFORM" "$USER_ID") || { echo "FAIL token: no test user token from $PLATFORM"; exit 1; }
# xsrf: the index page issues the XSRF pair; the app's key is per process, so this runs again after a restart.
xsrf() {
  local jar=$tmp/jar
  rm -f "$jar"
  curl -fsS -m 20 -o /dev/null -c "$jar" -b "AltinnStudioRuntime=$TOKEN" "$BASE/" || { echo "FAIL index page"; return 1; }
  XSRF=$(awk '$6=="XSRF-TOKEN"{print $7}' "$jar")
  [[ -n $XSRF ]] || { echo "FAIL no XSRF-TOKEN cookie from the index page"; return 1; }
  COOKIES="AltinnStudioRuntime=$TOKEN; AS-XSRF-TOKEN=$(awk '$6=="AS-XSRF-TOKEN"{print $7}' "$jar"); XSRF-TOKEN=$XSRF"
}
xsrf || exit 1

# req NAME METHOD PATH WANT_STATUS [BODY]: response body in $tmp/body, the time it took in $ELAPSED (seconds).
req() {
  local name=$1 method=$2 path=$3 want=$4 body=${5:-}
  local args=(-s -m 90 -o "$tmp/body" -w '%{http_code} %{time_total}' -X "$method" -H "Cookie: $COOKIES" -H "X-XSRF-TOKEN: $XSRF" -H 'Accept: application/json, text/plain, */*')
  [[ -z $body ]] || args+=(-H 'Content-Type: application/json' --data "$body")
  local got
  got=$(curl "${args[@]}" "$BASE$path" || true)
  ELAPSED=${got#* }; got=${got%% *}
  if [[ $got == "$want" ]]; then pass "$name -> $got (${ELAPSED}s)"; else bad "$name -> $got, want $want (${ELAPSED}s)"; head -c 600 "$tmp/body" | sed 's/^/     /'; echo; fi
}
check() { if py "$2" "$tmp/body"; then pass "$1"; else bad "$1 ($2)"; head -c 600 "$tmp/body" | sed 's/^/     /'; echo; fi; }
# took NAME MIN MAX: $ELAPSED is within [MIN, MAX] seconds.
took() { if python3 -I -c 'import sys; sys.exit(0 if float(sys.argv[2])<=float(sys.argv[1])<=float(sys.argv[3]) else 1)' "$ELAPSED" "$2" "$3"; then pass "$1: ${ELAPSED}s in [$2, $3]"; else bad "$1: ${ELAPSED}s not in [$2, $3]"; fi; }

# faults JSON: sets the faults of the instances named in JSON.
faults() {
  local code
  code=$(curl -s -m 10 -o "$tmp/faults" -w '%{http_code}' -X PUT -H 'Content-Type: application/json' --data "$1" "$BASE/_test/faults")
  [[ $code == 200 ]] || { bad "set faults -> $code: $(head -c 300 "$tmp/faults")"; }
}
clear_faults() { curl -s -m 10 -o /dev/null -X DELETE "$BASE/_test/faults?instance=$GUID"; }
# hits: how often the faults of the instance were applied.
hits() { curl -s -m 10 "$BASE/_test/faults?instance=$GUID" | python3 -I -c 'import json,sys; print(sum(f["hits"] for f in json.load(sys.stdin) if f["mode"]!="override"))'; }

# instantiate: a new instance with navn and harKommentar nei, ready to submit; sets GUID, INST, NEXT.
instantiate() {
  req "$1: instantiate" POST "/instances?instanceOwnerPartyId=$PARTY_ID&language=nb" 201
  GUID=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["id"].split("/")[1])' "$tmp/body")
  EL=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["data"][0]["id"])' "$tmp/body")
  GUIDS+=("$GUID")
  INST=/instances/$PARTY_ID/$GUID
  NEXT="$INST/process/next?language=nb&returnInstance=true"
  patch "$1" '[{"op":"replace","path":"/navn","value":"Kari"},{"op":"replace","path":"/harKommentar","value":"nei"}]'
}
patch() { req "$1: patch" PATCH "$INST/data?language=nb" 200 "{\"patches\":[{\"dataElementId\":\"$EL\",\"patch\":$2}],\"ignoredValidators\":[]}"; }
# ended NAME: the instance in $tmp/body is ended and archived with exactly one generated PDF, the workflow idle.
ended() {
  check "$1: ended, archived, idle, one Kvittering.pdf" \
    "j['process']['ended'] and j['process']['endEvent']=='EndEvent_1' and j['process']['currentTask'] is None and j['status']['isArchived'] is True and j['process']['workflow']['status']=='idle' and [d['filename'] for d in j['data'] if d['dataType']=='ref-data-as-pdf']==['Kvittering.pdf'] and len(j['data'])==2"
}
# poll_until NAME SECONDS EXPR: GET enriched until EXPR holds over it; the last answer stays in $tmp/body.
poll_until() {
  local name=$1 secs=$2 expr=$3 start=$SECONDS
  while :; do
    curl -s -m 10 -o "$tmp/body" -H "Cookie: $COOKIES" "$BASE$INST/enriched" || true
    if py "$expr" "$tmp/body" 2>/dev/null; then pass "$name (after $((SECONDS - start)) s)"; return 0; fi
    if ((SECONDS - start >= secs)); then bad "$name: not within $secs s"; head -c 600 "$tmp/body" | sed 's/^/     /'; echo; return 1; fi
    sleep 1
  done
}
# engine NAME EXPR: EXPR over the instance's workflows in the engine: W is the list (oldest first), S(prefix) the
# steps whose operationId starts with prefix, in workflow order.
engine() {
  if ! curl -fsS -m 20 -o "$tmp/engine.json" "$ENGINE/api/v1/$NS/workflows?collectionKey=$GUID&includeState=false"; then bad "$1: engine records not readable"; return; fi
  if python3 -I - "$2" "$tmp/engine.json" <<'PY'
import json, sys
W = sorted(json.load(open(sys.argv[2]))['data'], key=lambda w: w['createdAt'])
for w in W:
    w['steps'].sort(key=lambda s: s['processingOrder'])
def S(prefix):
    return [s for w in W for s in w['steps'] if s['operationId'].startswith(prefix)]
def H(prefix):
    return [e for s in S(prefix) for e in (s.get('errorHistory') or [])]
sys.exit(0 if eval(sys.argv[1]) else 1)
PY
  then pass "$1"; else
    bad "$1 ($2)"
    python3 -I - "$tmp/engine.json" <<'PY' | sed 's/^/     /'
import json, sys
for w in sorted(json.load(open(sys.argv[1]))['data'], key=lambda w: w['createdAt']):
    print(w['operationId'], w['overallStatus'])
    for s in sorted(w['steps'], key=lambda s: s['processingOrder']):
        print('   ', s['operationId'], s['status'], 'retry', s['retryCount'], 'defer', s.get('deferCount'),
              [(e.get('httpStatusCode'), e['wasRetryable'], e['message'][:60]) for e in (s.get('errorHistory') or [])])
PY
  fi
}
# record: prints the instance's workflows in the engine, for the evidence.
record() {
  curl -fsS -m 20 "$ENGINE/api/v1/$NS/workflows?collectionKey=$GUID&includeState=false" | python3 -I -c '
import json, sys
for w in sorted(json.load(sys.stdin)["data"], key=lambda w: w["createdAt"]):
    print("     engine:", w["operationId"], w["overallStatus"])
    for s in sorted(w["steps"], key=lambda s: s["processingOrder"]):
        if s["retryCount"] or s.get("deferCount") or s.get("errorHistory") or s["status"] != "Completed":
            print("     engine:   ", s["operationId"], s["status"], "retryCount", s["retryCount"], "deferCount", s.get("deferCount"),
                  [(e.get("httpStatusCode"), e["wasRetryable"], e["message"][:70]) for e in (s.get("errorHistory") or [])])' || true
}
failure() { # NAME KIND: the problem in $tmp/body is a workflow failure of the kind
  check "$1: workflowFailure.kind $2" "j['workflowFailure']['kind']=='$2'"
}

echo "== app: FORMAPP_TEST_FAULTS=1, APP_PROCESS_WAIT_TIMEOUT=$WAIT"

# F-a: ExecuteServiceTask fails three times (500), then passes: retried inside one process/next.
if want_case F-a; then
  echo "== F-a transient failure, retried"
  instantiate F-a
  faults "[{\"instance\":\"$GUID\",\"command\":\"ExecuteServiceTask\",\"mode\":\"transient\",\"count\":3}]"
  req "F-a: next" PUT "$NEXT" 200
  took "F-a: next waited for the retries" 4 "$WAIT_S"
  ended F-a
  engine "F-a: ExecuteServiceTask Completed with retryCount 3 and three retryable 500s" \
    "[(s['status'],s['retryCount']) for s in S('ExecuteServiceTask')]==[('Completed',3)] and [(e['httpStatusCode'],e['wasRetryable']) for e in H('ExecuteServiceTask')]==[(500,True)]*3"
  engine "F-a: every workflow Completed" "all(w['overallStatus']=='Completed' for w in W) and len(W)==3"
  record; clear_faults
fi

# F-b: ExecuteServiceTask fails for good once: the committed transition waits for process/resume.
if want_case F-b; then
  echo "== F-b permanent failure after the commit, resumed"
  instantiate F-b
  faults "[{\"instance\":\"$GUID\",\"command\":\"ExecuteServiceTask\",\"mode\":\"permanent\",\"count\":1}]"
  req "F-b: next" PUT "$NEXT" 500
  failure F-b stepFailed
  check "F-b: the failure names the step, resumeWorkflow on the failed workflow, and the committed state (Task_Pdf)" \
    "(f:=j['workflowFailure']) and f['stepOperationId']=='ExecuteServiceTask: 0' and f['retryAction']=='resumeWorkflow' and f['retryTargetWorkflowId']==f['workflowId'] and f['retryCount']==0 and j['processStateChanged'] is True and j['processState']['currentTask']['elementId']=='Task_Pdf' and j['title']=='Something went wrong while moving to the next task.'"
  engine "F-b: ExecuteServiceTask Failed (422, not retryable), its workflow Failed" \
    "[s['status'] for s in S('ExecuteServiceTask')]==['Failed'] and [(e['httpStatusCode'],e['wasRetryable']) for e in H('ExecuteServiceTask')]==[(422,False)] and W[1]['overallStatus']=='Failed'"
  req "F-b: enriched" GET "$INST/enriched" 200
  check "F-b: enriched: in Task_Pdf, workflow failed with stepFailed and target Task_Pdf" \
    "j['process']['currentTask']['elementId']=='Task_Pdf' and j['process']['workflow']['status']=='failed' and j['process']['workflow']['failure']['kind']=='stepFailed' and j['process']['workflow']['targetTask']=='Task_Pdf'"
  req "F-b: next again" PUT "$NEXT" 409
  check "F-b: 409 resumeRequired" "j['processNextState']=='resumeRequired'"
  req "F-b: resume" POST "$INST/process/resume" 200
  check "F-b: resume answers the ended process" "j['ended'] and j['currentTask'] is None and j['workflow']['status']=='idle'"
  req "F-b: enriched after resume" GET "$INST/enriched" 200
  ended F-b
  engine "F-b: the failed step Completed after the resume, every workflow Completed" \
    "[s['status'] for s in S('ExecuteServiceTask')]==['Completed'] and all(w['overallStatus']=='Completed' for w in W) and len(W)==3"
  record; clear_faults
fi

# F-c: the acquire fails for good once: nothing committed. Measures open question O1.
if want_case F-c; then
  echo "== F-c permanent failure of the acquire (O1)"
  instantiate F-c
  faults "[{\"instance\":\"$GUID\",\"command\":\"AcquireProcessingStatus\",\"mode\":\"permanent\",\"count\":1}]"
  req "F-c: next" PUT "$NEXT" 500
  failure F-c stepFailed
  check "F-c: the failure names the acquire, nothing committed" \
    "j['workflowFailure']['stepOperationId']=='AcquireProcessingStatus' and 'processStateChanged' not in j"
  engine "F-c: the acquire Failed (422), one workflow" "len(W)==1 and W[0]['overallStatus']=='Failed' and [(e['httpStatusCode'],e['wasRetryable']) for e in H('AcquireProcessingStatus')]==[(422,False)]"
  req "F-c: enriched" GET "$INST/enriched" 200
  check "F-c: enriched: still Task_1, Storage idle, workflow failed" \
    "j['process']['currentTask']['elementId']=='Task_1' and j['process'].get('status') in (None,'Idle','idle') and j['process']['workflow']['status']=='failed'"
  req "F-c: next again from the same version" PUT "$NEXT" 500
  check "F-c: the engine hands back the failed acquire (O1)" "j['workflowFailure']['kind']=='stepFailed' and j['workflowFailure']['stepOperationId']=='AcquireProcessingStatus'"
  engine "F-c: still one workflow (same idempotency key)" "len(W)==1"
  req "F-c: resume" POST "$INST/process/resume" 200
  check "F-c: resume reruns the acquire and the transition completes" "j['ended'] and j['workflow']['status']=='idle'"
  req "F-c: enriched after resume" GET "$INST/enriched" 200
  ended F-c
  engine "F-c: every workflow Completed" "all(w['overallStatus']=='Completed' for w in W) and len(W)==3"
  record; clear_faults
fi

# F-c2: as F-c, but the data changes before the next try (a new instance version, so a new acquire key).
if want_case F-c2 || want_case F-c; then
  echo "== F-c2 permanent failure of the acquire, then a change and a new process/next (O1)"
  instantiate F-c2
  faults "[{\"instance\":\"$GUID\",\"command\":\"AcquireProcessingStatus\",\"mode\":\"permanent\",\"count\":1}]"
  req "F-c2: next" PUT "$NEXT" 500
  clear_faults # a fault counts per step, and the next acquire is a new step
  patch F-c2 '[{"op":"replace","path":"/navn","value":"Kari Nordmann"}]'
  req "F-c2: next from the new version" PUT "$NEXT" 409
  check "F-c2: 409 resumeRequired (the new acquire depends on the failed head)" "j['processNextState']=='resumeRequired'"
  engine "F-c2: the old acquire Failed, the new one DependencyFailed" "[w['overallStatus'] for w in W]==['Failed','DependencyFailed']"
  req "F-c2: resume" POST "$INST/process/resume" 200
  check "F-c2: resume completes the transition" "j['ended'] and j['workflow']['status']=='idle'"
  req "F-c2: enriched after resume" GET "$INST/enriched" 200
  ended F-c2
  engine "F-c2: the old acquire Completed on the resume (superseded), the new acquire and its chain Completed" \
    "[w['overallStatus'] for w in W]==['Completed']*4 and [len(s.get('errorHistory') or []) for s in S('AcquireProcessingStatus')]==[1,0]"
  record
fi

# F-d: CommitProcessState fails (500) until the fault is cleared: the wait times out, the chain completes later.
if want_case F-d; then
  echo "== F-d transient failure beyond the wait (504)"
  instantiate F-d
  faults "[{\"instance\":\"$GUID\",\"command\":\"CommitProcessState\",\"mode\":\"transient\",\"count\":0}]"
  req "F-d: next" PUT "$NEXT" 504
  took "F-d: 504 after the wait" "$((WAIT_S - 1))" "$((WAIT_S + 5))"
  failure F-d timeout
  check "F-d: nothing committed" "'processStateChanged' not in j and j['detail']=='Timeout while waiting for workflows to complete.'"
  req "F-d: next while retrying" PUT "$NEXT" 409
  check "F-d: 409 retrying" "j['processNextState']=='retrying'"
  req "F-d: resume while retrying" POST "$INST/process/resume" 409
  check "F-d: 409 retrying" "j['processNextState']=='retrying'"
  req "F-d: enriched while retrying" GET "$INST/enriched" 200
  check "F-d: enriched: processing, retrying, failed attempts counted, target Task_Pdf" \
    "(w:=j['process']['workflow']) and w['status']=='processing' and w['retrying'] is True and w['failedAttempts']>=3 and w['targetTask']=='Task_Pdf' and w.get('firstFailedAt')"
  clear_faults
  poll_until "F-d: after the fault is cleared the chain completes by itself" 60 \
    "j['process']['ended'] and j['process']['workflow']['status']=='idle'"
  ended F-d
  engine "F-d: CommitProcessState Completed after retryable 500s" \
    "S('CommitProcessState')[0]['status']=='Completed' and S('CommitProcessState')[0]['retryCount']>=3 and all(e['httpStatusCode']==500 and e['wasRetryable'] for e in S('CommitProcessState')[0]['errorHistory'])"
  record
fi

# F-e: as F-d, with a test-only retry strategy of three retries on CommitProcessState: the step fails within the wait.
if want_case F-e; then
  echo "== F-e retries exhausted (step retryStrategy)"
  instantiate F-e
  faults "[{\"instance\":\"$GUID\",\"command\":\"CommitProcessState\",\"mode\":\"override\",\"retryStrategy\":{\"backoffType\":\"Exponential\",\"baseInterval\":\"00:00:01\",\"maxRetries\":3}},{\"instance\":\"$GUID\",\"command\":\"CommitProcessState\",\"mode\":\"transient\",\"count\":0}]"
  req "F-e: next" PUT "$NEXT" 500
  took "F-e: failed within the wait" 3 "$WAIT_S"
  failure F-e stepFailed
  check "F-e: CommitProcessState failed after 3 retries, nothing committed" \
    "j['workflowFailure']['stepOperationId']=='CommitProcessState' and j['workflowFailure']['retryCount']==3 and 'processStateChanged' not in j"
  # The attempt that exhausts the retries is recorded as not retryable (WorkflowHandler.cs:414-423).
  engine "F-e: the step carries the strategy and Failed after 4 attempts of 500: three retried, the last one final" \
    "(s:=S('CommitProcessState')[0]) and s['status']=='Failed' and s['retryCount']==3 and [(e['httpStatusCode'],e['wasRetryable']) for e in s['errorHistory']]==[(500,True)]*3+[(500,False)] and (s.get('retryStrategy') or {}).get('maxRetries')==3"
  req "F-e: next while failed" PUT "$NEXT" 409
  check "F-e: 409 resumeRequired" "j['processNextState']=='resumeRequired'"
  clear_faults
  req "F-e: resume" POST "$INST/process/resume" 200
  check "F-e: resume completes the transition" "j['ended'] and j['workflow']['status']=='idle'"
  req "F-e: enriched after resume" GET "$INST/enriched" 200
  ended F-e
  record
fi

# F-f: CommitProcessState runs, but its answer is lost (500): the retry is answered by Storage as a replay.
if want_case F-f; then
  echo "== F-f replay of a committed step"
  instantiate F-f
  faults "[{\"instance\":\"$GUID\",\"command\":\"CommitProcessState\",\"mode\":\"replay\",\"count\":1}]"
  logstart=$(wc -l <"$LOG")
  req "F-f: next" PUT "$NEXT" 200
  ended F-f
  engine "F-f: both CommitProcessState steps Completed on their second attempt" \
    "[(s['status'],s['retryCount']) for s in S('CommitProcessState')]==[('Completed',1),('Completed',1)]"
  n=$(tail -n +"$((logstart + 1))" "$LOG" | grep -c "answered from an earlier attempt.*$GUID" || true)
  [[ $n -ge 2 ]] && pass "F-f: the app took the replay branch ($n saves answered from the earlier attempt)" || bad "F-f: replay branch taken $n times, want 2"
  req "F-f: process history" GET "$INST/process/history" 200
  check "F-f: every history event once (Task_1, Task_Pdf, end)" \
    "(lambda h: len(h)==len(set(h)) and len(h)>=3)([(e['eventType'],e.get('elementId'),e.get('occured') or e.get('started')) for e in j['processHistory']])"
  ORG=$(orgtoken)
  if curl -fsS -m 20 -o "$tmp/body" -H "Authorization: Bearer $ORG" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$GUID/events"; then
    check "F-f: Storage logged each process event once" \
      "(lambda t: t.count('process_EndTask')==2 and t.count('process_StartTask')==1 and t.count('process_EndEvent')==1 and t.count('Submited')==1)([e['eventType'] for e in j['instanceEvents']])"
  else bad "F-f: instance events not readable"; fi
  record; clear_faults
fi

# F-g: ExecuteServiceTask takes longer than its (test-only) 5 s maxExecutionTime: the engine cancels and retries.
if want_case F-g; then
  echo "== F-g step timeout"
  instantiate F-g
  faults "[{\"instance\":\"$GUID\",\"command\":\"ExecuteServiceTask\",\"mode\":\"override\",\"maxExecutionTime\":\"5s\"},{\"instance\":\"$GUID\",\"command\":\"ExecuteServiceTask\",\"mode\":\"sleep\",\"sleep\":\"9s\",\"count\":1}]"
  req "F-g: next" PUT "$NEXT" 200
  took "F-g: after the step timeout and one retry" 5 "$WAIT_S"
  ended F-g
  engine "F-g: ExecuteServiceTask cancelled once (retryable), then Completed" \
    "[(s['status'],s['retryCount']) for s in S('ExecuteServiceTask')]==[('Completed',1)] and [e['wasRetryable'] for e in H('ExecuteServiceTask')]==[True]"
  record; clear_faults
fi

# F-h: ExecuteServiceTask defers once for 10 s: the chain parks and process/next answers 202.
if want_case F-h; then
  echo "== F-h deferral (202)"
  instantiate F-h
  faults "[{\"instance\":\"$GUID\",\"command\":\"ExecuteServiceTask\",\"mode\":\"defer\",\"delay\":\"00:00:10\",\"reason\":\"m4 test deferral\",\"count\":1}]"
  req "F-h: next" PUT "$NEXT" 202
  took "F-h: 202 before the deferral ends" 0 9
  check "F-h: 202 with the instance in Task_Pdf, the workflow processing and waiting" \
    "j['process']['currentTask']['elementId']=='Task_Pdf' and j['process']['workflow']['status']=='processing' and j['process']['workflow'].get('waitingReason')=='m4 test deferral'"
  engine "F-h: ExecuteServiceTask deferred once" "[s['deferCount'] for s in S('ExecuteServiceTask')]==[1] and S('ExecuteServiceTask')[0].get('lastDeferReason')=='m4 test deferral'"
  poll_until "F-h: ended and idle after the deferral" 25 "j['process']['ended'] and j['process']['workflow']['status']=='idle'"
  ended F-h
  engine "F-h: every workflow Completed" "all(w['overallStatus']=='Completed' for w in W) and len(W)==3"
  record; clear_faults
fi

# F-k: ExecuteServiceTask takes 25 s (inside its 10 min step limit): process/next times out after the commit.
if want_case F-k; then
  echo "== F-k slow step beyond the wait (504 after the commit)"
  instantiate F-k
  faults "[{\"instance\":\"$GUID\",\"command\":\"ExecuteServiceTask\",\"mode\":\"sleep\",\"sleep\":\"25s\",\"count\":1}]"
  req "F-k: next" PUT "$NEXT" 504
  took "F-k: 504 after the wait" "$((WAIT_S - 1))" "$((WAIT_S + 5))"
  failure F-k timeout
  check "F-k: the transition to Task_Pdf was committed" "j['processStateChanged'] is True and j['processState']['currentTask']['elementId']=='Task_Pdf'"
  req "F-k: enriched while the step runs" GET "$INST/enriched" 200
  check "F-k: enriched: Task_Pdf, processing, not retrying" \
    "j['process']['currentTask']['elementId']=='Task_Pdf' and j['process']['workflow']['status']=='processing' and not j['process']['workflow'].get('retrying')"
  poll_until "F-k: ended and idle when the step is done" 30 "j['process']['ended'] and j['process']['workflow']['status']=='idle'"
  ended F-k
  engine "F-k: no retry" "all(s['retryCount']==0 for w in W for s in w['steps']) and all(w['overallStatus']=='Completed' for w in W)"
  record; clear_faults
fi

# F-l: two process/next at once from the same instance version.
if want_case F-l; then
  echo "== F-l two process/next at once"
  instantiate F-l
  for n in 1 2; do
    curl -s -m 60 -o "$tmp/l$n" -w '%{http_code}' -X PUT -H "Cookie: $COOKIES" -H "X-XSRF-TOKEN: $XSRF" "$BASE$NEXT" >"$tmp/l$n.code" &
  done
  wait
  c1=$(cat "$tmp/l1.code") c2=$(cat "$tmp/l2.code")
  [[ $c1 == 200 && $c2 == 200 ]] && pass "F-l: both 200" || {
    if [[ "$c1 $c2" == "200 409" || "$c1 $c2" == "409 200" ]]; then
      pass "F-l: one 200, one 409 ($c1 $c2)"
      cp "$tmp/l$([[ $c1 == 409 ]] && echo 1 || echo 2)" "$tmp/body"
      check "F-l: the 409 is a concurrent transition or a busy instance" "j.get('processNextState') in ('concurrentTransition','retrying','instanceChanged') or j.get('processStatus')"
    else bad "F-l: $c1 $c2"; head -c 300 "$tmp/l1"; echo; head -c 300 "$tmp/l2"; echo; fi
  }
  req "F-l: enriched" GET "$INST/enriched" 200
  ended F-l
  engine "F-l: one transition: one acquire and its chain, all Completed" \
    "len([w for w in W if w['operationId'].startswith('Process next: Mark')])==1 and len(W)==3 and all(w['overallStatus']=='Completed' for w in W)"
  record
fi

# wait_hit SECONDS: waits until a fault of the instance was applied.
wait_hit() {
  local start=$SECONDS
  until [[ $(hits 2>/dev/null || echo 0) -ge 1 ]]; do
    ((SECONDS - start < $1)) || return 1
    sleep 0.5
  done
}

# F-i: the app is killed (SIGKILL) while ExecuteServiceTask runs, then started again.
if want_case F-i; then
  echo "== F-i app killed mid-callback (destructive)"
  instantiate F-i
  faults "[{\"instance\":\"$GUID\",\"command\":\"ExecuteServiceTask\",\"mode\":\"sleep\",\"sleep\":\"15s\",\"count\":1}]"
  curl -s -m 90 -o "$tmp/i.body" -w '%{http_code}' -X PUT -H "Cookie: $COOKIES" -H "X-XSRF-TOKEN: $XSRF" "$BASE$NEXT" >"$tmp/i.code" &
  bg=$!
  if wait_hit 20; then
    pid=$(cat "${RUN_DIR:-$ROOT/scripts/.run}/ttd-go-form-app.pid")
    kill -9 "$pid" && pass "F-i: app (pid $pid) killed during the sleep of ExecuteServiceTask"
    sleep 3
    wait "$bg" || true
    echo "     the waiting process/next answered $(cat "$tmp/i.code") after the kill"
    start_app test && xsrf && pass "F-i: app started again" || bad "F-i: app did not start again"
    poll_until "F-i: ended and idle after the restart" 60 "j['process']['ended'] and j['process']['workflow']['status']=='idle'"
    ended F-i
    req "F-i: next on the ended process" PUT "$INST/process/next?language=nb" 409
    check "F-i: Process is ended." "j['detail']=='Process is ended.'"
    engine "F-i: ExecuteServiceTask retried after the kill (front door 503, retryable), then Completed" \
      "[s['status'] for s in S('ExecuteServiceTask')]==['Completed'] and S('ExecuteServiceTask')[0]['retryCount']>=1 and H('ExecuteServiceTask') and all(e['wasRetryable'] for e in H('ExecuteServiceTask'))"
    record
  else bad "F-i: the fault was never hit"; wait "$bg" || true; fi
fi

# F-j: the app is stopped and unregistered from the front door during the chain, then started again.
if want_case F-j; then
  echo "== F-j app unregistered during the chain (destructive)"
  instantiate F-j
  faults "[{\"instance\":\"$GUID\",\"command\":\"ExecuteServiceTask\",\"mode\":\"sleep\",\"sleep\":\"10s\",\"count\":1}]"
  curl -s -m 90 -o "$tmp/j.body" -w '%{http_code}' -X PUT -H "Cookie: $COOKIES" -H "X-XSRF-TOKEN: $XSRF" "$BASE$NEXT" >"$tmp/j.code" &
  bg=$!
  if wait_hit 20; then
    "$ROOT/scripts/stop-example.sh" >"$tmp/stop.out" 2>&1 && pass "F-j: app stopped and unregistered" || bad "F-j: stop-example.sh: $(tail -3 "$tmp/stop.out")"
    wait "$bg" || true
    echo "     the waiting process/next answered $(cat "$tmp/j.code")"
    sleep 8 # the engine retries against the front door, which has no app
    start_app test && xsrf && pass "F-j: app started and registered again" || bad "F-j: app did not start again"
    poll_until "F-j: ended and idle after the app is back" 90 "j['process']['ended'] and j['process']['workflow']['status']=='idle'"
    ended F-j
    engine "F-j: ExecuteServiceTask got the front door's unmarked 404 (retryable), then Completed" \
      "[s['status'] for s in S('ExecuteServiceTask')]==['Completed'] and any(e['httpStatusCode']==404 and e['wasRetryable'] for e in H('ExecuteServiceTask'))"
    record
  else bad "F-j: the fault was never hit"; wait "$bg" || true; fi
fi

if ((fail)); then echo "SMOKE M4 PROCESS: FAIL"; exit 1; fi
echo "SMOKE M4 PROCESS: PASS"
