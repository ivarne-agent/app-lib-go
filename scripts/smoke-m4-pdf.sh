#!/usr/bin/env bash
# M4 smoke test of the PDF task (design/m4.md WP P2): submit one instance of the running example app and check the PDF
# that the process stored.
#
#   scripts/smoke-m4-pdf.sh                                     # ttd/go-form-app (user 30001, party 530001)
#   EXAMPLE=expression-validation-test scripts/smoke-m4-pdf.sh  # the converted app on 5006 (user 12345, party 512345)
#   EVIDENCE_DIR=docs/m4-evidence/pdf-real scripts/smoke-m4-pdf.sh   # also keep the PDF, page 1 as PNG, its text and
#                                                                    # the log excerpts there
#
# Both stacks (scripts/stack-mode.sh):
#   full     the real PDF service (pdf3) renders the app's own instance page as the service owner. Checks: the PDF is
#            a real document (%PDF, > 5000 bytes, pdftotext has every entered value and the receipt header); pdf3's
#            log has the request for this instance, "Completed PDF request" and no error; every app request the PDF
#            browser made (access log lines since the submit with principal=service-owner or pdf=true) answered 2xx as
#            principal=service-owner, and the instance page was among them.
#   minimal  the front door's emulator answers with its stub: the PDF is the 602-byte "Minimal PDF without content".
# The instance is hard deleted at the end (as its owner: the example policy gives the service owner no delete).
# Environment: PLATFORM (default http://local.altinn.cloud:8000), EXAMPLE, EVIDENCE_DIR, RUN_DIR (default scripts/.run).
# Needs pdftotext (poppler-utils); pdftoppm for the PNG.
# shellcheck disable=SC2015  # "A && pass || bad" is intended: pass never fails
set -euo pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# shellcheck source=lib-token.sh
. "$here/lib-token.sh"

PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
EXAMPLE=${EXAMPLE:-form-app}
RUN_DIR=${RUN_DIR:-$here/.run}
ROOT=$(cd "$here/.." && pwd)
APP_ID=$(sed -n 's/^[[:space:]]*"id":[[:space:]]*"\([^"/]*\/[^"]*\)".*/\1/p' "$ROOT/examples/$EXAMPLE/App/config/applicationmetadata.json" | head -1)
BASE=$PLATFORM/$APP_ID
APPLOG=$RUN_DIR/${APP_ID/\//-}.log
mode=$("$here/stack-mode.sh")

# Per example: the user, the party, one JSON patch with the values and the texts the PDF must contain.
case $EXAMPLE in
  form-app)
    USER_ID=30001 PARTY_ID=530001
    PATCH='[{"op":"replace","path":"/navn","value":"Kari-PDFTEST"},{"op":"replace","path":"/etternavn","value":"Nordmann-PDFTEST"},
{"op":"replace","path":"/alder","value":47},{"op":"replace","path":"/harKommentar","value":"nei"},
{"op":"add","path":"/varer","value":[{"navn":"Eple-PDFTEST","antall":3},{"navn":"Pære-PDFTEST","antall":2}]}]'
    WANT=("Kari-PDFTEST" "Nordmann-PDFTEST" "47" "Eple-PDFTEST" "Pære-PDFTEST" "Go skjemaapp" "Gunnar Skjema") ;;
  expression-validation-test)
    USER_ID=12345 PARTY_ID=512345
    # The model has an XML root element: the form data is {"root": null} after instantiation.
    PATCH='[{"op":"add","path":"/root","value":{"fornavn":"Kari-PDFTEST","etternavn":"Nordmann-PDFTEST","alder":47,
"kjonn":"2","epost":"kari.pdftest@altinn.no","telefonnummer":98765432,"bosted":"1103"}}]'
    WANT=("Kari-PDFTEST" "Nordmann-PDFTEST" "47" "Kvinne" "kari.pdftest@altinn.no" "Stavanger" "Expression validation test" "Ola Nordmann") ;;
  *) echo "no test data for EXAMPLE=$EXAMPLE" >&2; exit 2 ;;
esac

fail=0
tmp=$(mktemp -d)
GUID=""
TOKEN=""
cleanup() {
  local code=000
  if [[ -n $GUID && -n $TOKEN ]]; then
    code=$(curl -s -m 10 -o /dev/null -w '%{http_code}' -X DELETE -H "Authorization: Bearer $TOKEN" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$GUID?hard=true" || true)
    [[ $code == 200 ]] || echo "WARN could not hard delete instance $PARTY_ID/$GUID (status $code)"
  fi
  rm -rf "$tmp"
}
trap cleanup EXIT
pass() { echo "PASS $1"; }
bad() { echo "FAIL $1"; fail=1; }
py() { python3 -I -c 'import json,sys; j=json.load(open(sys.argv[2])); sys.exit(0 if eval(sys.argv[1]) else 1)' "$1" "$2" 2>/dev/null; }
pyget() { python3 -I -c 'import json,sys; j=json.load(open(sys.argv[2])); print(eval(sys.argv[1]))' "$1" "$2"; }

echo "--- $APP_ID on the $mode stack"
TOKEN=$(test_user_token "$PLATFORM" "$USER_ID") || { echo "FAIL token for $USER_ID"; exit 1; }
jar=$tmp/jar
curl -fsS -m 20 -o /dev/null -c "$jar" -b "AltinnStudioRuntime=$TOKEN" "$BASE/" || { echo "FAIL index page"; exit 1; }
XSRF=$(awk '$6=="XSRF-TOKEN"{print $7}' "$jar")
COOKIES="AltinnStudioRuntime=$TOKEN; AS-XSRF-TOKEN=$(awk '$6=="AS-XSRF-TOKEN"{print $7}' "$jar"); XSRF-TOKEN=$XSRF"
# req NAME METHOD PATH WANT [BODY]
req() {
  local args=(-s -m 120 -o "$tmp/body" -w '%{http_code}' -X "$2" -H "Cookie: $COOKIES" -H "X-XSRF-TOKEN: $XSRF" -H 'Accept: application/json')
  [[ -z ${5:-} ]] || args+=(-H 'Content-Type: application/json' --data "$5")
  got=$(curl "${args[@]}" "$BASE$3" || true)
  if [[ $got == "$4" ]]; then pass "$1 -> $got"; else bad "$1 -> $got, want $4"; head -c 400 "$tmp/body"; echo; return 1; fi
}

req "instantiate" POST "/instances?instanceOwnerPartyId=$PARTY_ID&language=nb" 201 || exit 1
GUID=$(pyget 'j["id"].split("/")[1]' "$tmp/body")
EL=$(pyget '[d["id"] for d in j["data"] if d["dataType"]=="skjema"][0]' "$tmp/body")
INST=/instances/$PARTY_ID/$GUID
req "patch the values" PATCH "$INST/data?language=nb" 200 "{\"patches\":[{\"dataElementId\":\"$EL\",\"patch\":$(tr -d '\n' <<<"$PATCH")}],\"ignoredValidators\":[]}" || exit 1

since=$(date --iso-8601=seconds)
logline=$( (wc -l <"$APPLOG") 2>/dev/null || echo 0)
start=$(date +%s%N)
req "process/next to the end" PUT "$INST/process/next?language=nb&returnInstance=true" 200 || exit 1
echo "     process/next took $((($(date +%s%N) - start) / 1000000)) ms"
py "j['process'].get('ended') and j['process'].get('currentTask') is None" "$tmp/body" && pass "instance ended" || bad "instance not ended"
PDFEL=$(pyget '",".join(d["id"] for d in j["data"] if d["dataType"]=="ref-data-as-pdf")' "$tmp/body")
[[ -n $PDFEL && $PDFEL != *,* ]] && pass "one ref-data-as-pdf element" || bad "ref-data-as-pdf elements: '$PDFEL'"

pdf=$tmp/receipt.pdf
code=$(curl -s -m 30 -o "$pdf" -w '%{http_code}' -H "Cookie: $COOKIES" "$BASE$INST/data/${PDFEL%%,*}")
size=$(stat -c %s "$pdf" 2>/dev/null || echo 0)
[[ $code == 200 && $(head -c 4 "$pdf") == "%PDF" ]] && pass "download -> 200, %PDF, $size bytes" || bad "download -> $code, $(head -c 8 "$pdf" | tr -dc '[:print:]')"
pdftotext -layout "$pdf" "$tmp/receipt.txt" 2>/dev/null || true

if [[ $mode != full ]]; then
  [[ $size == 602 ]] && grep -q "Minimal PDF without content" "$tmp/receipt.txt" && pass "minimal stack: the emulator's 602-byte stub" ||
    bad "minimal stack: expected the 602-byte stub, got $size bytes"
else
  ((size > 5000)) && pass "rendered PDF ($size bytes)" || bad "PDF only $size bytes: not rendered"
  for w in "${WANT[@]}"; do grep -qF "$w" "$tmp/receipt.txt" && pass "PDF text has '$w'" || bad "PDF text lacks '$w'"; done

  docker logs --since "$since" localtest-v2-pdf3 >"$tmp/pdf3.log" 2>&1 || true
  grep "$GUID" "$tmp/pdf3.log" >"$tmp/pdf3-inst.log" || true
  n=$(grep -c 'msg="Processing PDF request"' "$tmp/pdf3-inst.log" || true)
  [[ $n == 1 ]] && pass "pdf3: one request for the instance" || bad "pdf3: $n requests for the instance"
  grep -q 'msg="Completed PDF request"' "$tmp/pdf3-inst.log" && pass "pdf3: completed ($(grep -o 'msg="Completed PDF request".*duration_ms=[0-9]*' "$tmp/pdf3-inst.log" | grep -o 'duration_ms=[0-9]*' | tail -1))" ||
    bad "pdf3: no completed request"
  if grep -qE 'level=(ERROR|WARN)|ErrElementNotReady' "$tmp/pdf3.log"; then bad "pdf3: errors in its log"; grep -E 'level=(ERROR|WARN)|ErrElementNotReady' "$tmp/pdf3.log" | head -3 | cut -c1-300
  else pass "pdf3: no error or warning in its log"; fi

  # The PDF browser sends the service owner cookie on every request and X-Altinn-IsPdf on the frontend's API calls
  # (not on the page and its assets); the workflow callbacks carry no Altinn token (principal=anonymous).
  tail -n +"$((logline + 1))" "$APPLOG" | grep 'msg=request' | grep -E 'principal=service-owner|pdf=true' >"$tmp/app-pdf.log" || true
  total=$(wc -l <"$tmp/app-pdf.log")
  badl=$(grep -vE 'status=2[0-9][0-9] .*principal=service-owner' "$tmp/app-pdf.log" || true)
  if ((total > 0)) && [[ -z $badl ]]; then pass "app: all $total requests of the PDF browser 2xx as service-owner"
  else bad "app: $total PDF requests, these not 2xx as service-owner:"; echo "$badl" | head -5 | cut -c1-250; fi
  grep -q "path=/$APP_ID/instance/$PARTY_ID/$GUID/" "$tmp/app-pdf.log" && pass "app: the PDF browser opened the instance page" || bad "app: no instance page request from the PDF browser"
fi

if [[ -n ${EVIDENCE_DIR:-} ]]; then
  mkdir -p "$EVIDENCE_DIR"
  pre=$EVIDENCE_DIR/${APP_ID#*/}
  cp "$pdf" "$pre.pdf"; cp "$tmp/receipt.txt" "$pre.txt"
  command -v pdftoppm >/dev/null && pdftoppm -png -r 80 -f 1 -l 1 -singlefile "$pdf" "$pre-page1" || true
  [[ -f $tmp/app-pdf.log ]] && cp "$tmp/app-pdf.log" "$pre.app-requests.log"
  [[ -f $tmp/pdf3-inst.log ]] && cp "$tmp/pdf3-inst.log" "$pre.pdf3.log"
  echo "     evidence in $pre.*"
fi

if ((fail)); then echo "SMOKE M4 PDF: FAIL"; exit 1; fi
echo "SMOKE M4 PDF: PASS"
