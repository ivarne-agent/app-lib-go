#!/usr/bin/env bash
# M4 smoke test: upload, delete and tags of attachments through the front door against the running converted Cypress
# app ttd/expression-validation-test (examples/expression-validation-test).
#
#   scripts/smoke-m4-attachments.sh
#
# Checks: upload to vedlegg-cv (file name with percent-encoding, the stored file name in Storage, the alias route
# data/type/{dataType}), the refusals of the upload (Content-Disposition, file name, mime type, content type, size,
# zero bytes, chunked body above the limit), unknown, form data and generated data types, maxCount, tags (distinct,
# invalid name, unknown element, validation in the response), the app's AllTagsValidator, delete (and its refusals),
# and the 409s of upload, tags and delete after the process has ended. Every instance it creates is hard deleted at
# the end. Prints PASS/FAIL per check and exits non-zero when any check fails.
# Environment: PLATFORM (default http://local.altinn.cloud:8000), USER_ID (12345), PARTY_ID (512345).
# shellcheck disable=SC2015  # "A && pass || bad" is intended: pass never fails
set -euo pipefail
# shellcheck source=lib-token.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib-token.sh"

PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
USER_ID=${USER_ID:-12345}
PARTY_ID=${PARTY_ID:-512345}
BASE=$PLATFORM/ttd/expression-validation-test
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

# upload NAME WANT_STATUS DATATYPE FILE CONTENT_TYPE FILENAME [EXTRA CURL ARGS...]: like the frontend, the raw file as
# body, Content-Disposition: attachment; filename=<encodeURIComponent(name)> (unquoted). An empty FILENAME sends no
# Content-Disposition. DATATYPE may be "type/vedlegg-cv" for the alias route. Query: language=nb.
upload() {
  local name=$1 want=$2 dt=$3 file=$4 ctype=$5 fname=$6
  shift 6
  local args=(-s -m 120 -o "$tmp/body" -D "$tmp/headers" -w '%{http_code}' -X POST -H "Cookie: $COOKIES" -H "X-XSRF-TOKEN: $XSRF" -H 'Accept: application/json, text/plain, */*' -H "Content-Type: $ctype" --data-binary "@$file")
  [[ -z $fname ]] || args+=(-H "Content-Disposition: attachment; filename=$(python3 -I -c 'import sys,urllib.parse; print(urllib.parse.quote(sys.argv[1], safe="-_.!~*()'"'"'"))' "$fname")")
  local got
  got=$(curl "${args[@]}" "$@" "$BASE$INST/data/$dt?language=nb" || true)
  if [[ $got == "$want" ]]; then pass "$name -> $got"; else bad "$name -> $got, want $want"; head -c 400 "$tmp/body" | sed 's/^/     /'; echo; fi
}
# refused NAME TITLE CODE: the body in $tmp/body is the 400 of a refused upload.
refused() {
  check "$1: title, code $3" "j['status']==400 and j['title']=='$2' and j['uploadValidationIssues'][0]['code']=='$3'"
}

# instantiate: creates an instance, sets GUID, EL (the form data element) and INST.
instantiate() {
  req "$1" POST "/instances?instanceOwnerPartyId=$PARTY_ID&language=nb" 201
  GUID=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["id"].split("/")[1])' "$tmp/body")
  EL=$(python3 -I -c 'import json,sys; print(json.load(open(sys.argv[1]))["data"][0]["id"])' "$tmp/body")
  GUIDS+=("$GUID")
  INST=/instances/$PARTY_ID/$GUID
}
patch() { req "$1" PATCH "$INST/data?language=nb" 200 "{\"patches\":[{\"dataElementId\":\"$EL\",\"patch\":$2}],\"ignoredValidators\":[]}"; }
# storage: reads the instance from Storage with the user's token into $tmp/storage.json.
storage() { curl -fsS -m 20 -o "$tmp/storage.json" -H "Authorization: Bearer $TOKEN" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$GUID"; }
TAGS_QS="ignoredValidators=DataAnnotations,Required,Expression&language=nb"

# Test files.
printf '%%PDF-1.4\n1 0 obj\n<<>>\nendobj\ntrailer\n<<>>\n%%%%EOF\n' >"$tmp/small.pdf"
: >"$tmp/empty.pdf"
printf 'MZ' >"$tmp/prog.exe"
printf 'hello\n' >"$tmp/note.txt"
LIMIT=$((25 * 1024 * 1024))
head -c $((LIMIT + 1)) /dev/zero >"$tmp/big.pdf"

# 1. Instantiate.
instantiate "1: instantiate"
check "1: skjema element id" "j['data'][0]['dataType']=='skjema' and len(j['data'])==1"

# 2. Upload to vedlegg-cv.
upload "2: upload Mitt vedlegg æ.pdf" 200 vedlegg-cv "$tmp/small.pdf" application/pdf "Mitt vedlegg æ.pdf"
NEW=$(pyget "j['newDataElementId']" "$tmp/body" 2>/dev/null || true)
check "2: newDataElementId in instance.data with the decoded filename, validationIssues [], newDataModels []" \
  "any(d['id']=='$NEW' and d['dataType']=='vedlegg-cv' and d['filename']=='Mitt vedlegg æ.pdf' and d['contentType']=='application/pdf' for d in j['instance']['data']) and j['validationIssues']==[] and j['newDataModels']==[]"
if storage; then
  py "any(d['id']=='$NEW' and d['filename']=='Mitt vedlegg æ.pdf' for d in j['data'])" "$tmp/storage.json" && pass "2: Storage has the filename Mitt vedlegg æ.pdf" || bad "2: Storage filename: $(pyget "[(d['id'],d['filename']) for d in j['data']]" "$tmp/storage.json")"
else bad "2: instance not readable from Storage"; fi

# 3. The alias route.
upload "3: upload through data/type/vedlegg-cv" 200 type/vedlegg-cv "$tmp/small.pdf" application/pdf "Alias.pdf"
check "3: newDataElementId" "len(j['newDataElementId'])==36"

# 4. Refusals of the upload.
upload "4: no Content-Disposition" 400 vedlegg-cv "$tmp/small.pdf" application/pdf ""
refused "4: no Content-Disposition" "File validation failed" ContentTypeNotAllowed
upload "4: filename without dot" 400 vedlegg-cv "$tmp/small.pdf" application/pdf "utenpunktum"
refused "4: filename without dot" "File validation failed" InvalidFileNameFormat
upload "4: .exe as application/x-msdownload" 400 vedlegg-cv "$tmp/prog.exe" application/x-msdownload "prog.exe"
refused "4: .exe" "File validation failed" InvalidFileNameFormat
upload "4: .txt as text/plain" 400 vedlegg-cv "$tmp/note.txt" text/plain "note.txt"
refused "4: .txt" "File validation failed" ContentTypeNotAllowed
upload "4: 25 MB + 1 byte" 400 vedlegg-cv "$tmp/big.pdf" application/pdf "stor.pdf"
refused "4: Content-Length above 25 MB" "File validation failed" DataElementTooLarge
upload "4: zero bytes" 400 vedlegg-cv "$tmp/empty.pdf" application/pdf "tom.pdf"
check "4: zero bytes: title Invalid data" "j['status']==400 and j['title']=='Invalid data'"
upload "4: chunked body above 25 MB" 413 vedlegg-cv "$tmp/big.pdf" application/pdf "stor.pdf" -H 'Transfer-Encoding: chunked'
check "4: chunked: title Request too large" "j['status']==413 and j['title']=='Request too large'"

# 5. Data types that cannot be uploaded to.
upload "5: unknown data type" 400 finnesikke "$tmp/small.pdf" application/pdf "a.pdf"
check "5: unknown data type: title" "j['title']=='Data Type Not Found'"
upload "5: form data type skjema" 501 skjema "$tmp/small.pdf" application/pdf "a.pdf"
upload "5: ref-data-as-pdf" 403 ref-data-as-pdf "$tmp/small.pdf" application/pdf "a.pdf"

# 6. maxCount: 2 vedlegg-cv elements so far (checks 2 and 3), up to 10, the 11th is refused.
for n in 3 4 5 6 7 8 9 10; do
  upload "6: upload $n of 10" 200 vedlegg-cv "$tmp/small.pdf" application/pdf "Vedlegg $n.pdf"
  LAST=$(pyget "j['newDataElementId']" "$tmp/body" 2>/dev/null || true)
  check "6: vedlegg-cv has $n elements" "len([d for d in j['instance']['data'] if d['dataType']=='vedlegg-cv'])==$n"
done
upload "6: the 11th" 409 vedlegg-cv "$tmp/small.pdf" application/pdf "For mange.pdf"
check "6: the 11th: title Max Count Exceeded" "j['title']=='Max Count Exceeded' and j['status']==409"

# 7. Tags.
req "7: set tags diploma, diploma" PUT "$INST/data/$NEW/tags?$TAGS_QS" 200 '{"tags":["diploma","diploma"]}'
check "7: tags == [diploma], validationIssues is a list with source task-Task_1-1" \
  "j['tags']==['diploma'] and isinstance(j['validationIssues'],list) and any(s['source']=='task-Task_1-1' for s in j['validationIssues'])"
if storage; then
  py "[d['tags'] for d in j['data'] if d['id']=='$NEW']==[['diploma']]" "$tmp/storage.json" && pass "7: Storage has the tag diploma" || bad "7: Storage tags"
else bad "7: instance not readable from Storage"; fi
req "7: invalid tag name 'a b'" PUT "$INST/data/$NEW/tags?$TAGS_QS" 400 '{"tags":["a b"]}'
check "7: invalid tag: title" "j['title']=='Invalid tag name'"
req "7: unknown element guid" PUT "$INST/data/00000000-0000-4000-8000-000000000000/tags?$TAGS_QS" 404 '{"tags":["diploma"]}'

# 8. The app's AllTagsValidator: with SF_validate-tags every option without a tag on a vedlegg-cv element is an issue.
# SF_skjul-felter hides the required fields of the form, as the Cypress test does; they are filled in at step 10.
patch "8: patch root: SF_validate-tags true" '[{"op":"replace","path":"/root","value":{"SF_validate-tags":true,"SF_skjul-felter":"fornavn,etternavn,alder,kjonn,epost,telefon,bosted"}}]'
check "8: issues for Søknad and Motivasjonsbrev, not Vitnemål" \
  "(lambda m: \"Du må laste opp 'Søknad'\" in m and \"Du må laste opp 'Motivasjonsbrev'\" in m and not any('Vitnemål' in x for x in m))([i['description'] for s in j['validationIssues'] if s['source']=='task-Task_1-1' for i in s['issues']])"
req "8: set tags application, motivation on another element" PUT "$INST/data/$LAST/tags?$TAGS_QS" 200 '{"tags":["application","motivation"]}'
check "8: no issues from task-Task_1-1" "isinstance(j['validationIssues'],list) and not [i for s in j['validationIssues'] if s['source']=='task-Task_1-1' for i in s['issues']]"

# 9. Delete.
req "9: delete an attachment" DELETE "$INST/data/$NEW?language=nb" 200
check "9: instance without the element" "all(d['id']!='$NEW' for d in j['instance']['data']) and j['validationIssues']==[]"
if storage; then
  py "all(d['id']!='$NEW' for d in j['data'])" "$tmp/storage.json" && pass "9: the element is gone from Storage" || bad "9: the element is still in Storage"
else bad "9: instance not readable from Storage"; fi
req "9: delete again" DELETE "$INST/data/$NEW?language=nb" 404
req "9: delete the skjema element" DELETE "$INST/data/$EL?language=nb" 400
check "9: title Cannot Delete main data element" "j['title']=='Cannot Delete main data element'"

# 10. Submit, then the task binding: the instance has left Task_1.
patch "10: fill in the form" '[{"op":"replace","path":"/root","value":{"SF_validate-tags":false,"fornavn":"Ola","etternavn":"Nordmann","alder":30,"kjonn":"1","epost":"ola@altinn.no","telefonnummer":91234567,"bosted":"0301"}}]'
req "10: next" PUT "$INST/process/next?language=nb" 200
ENDED=0
for _ in $(seq 1 30); do
  if storage && py "j['process'].get('ended')" "$tmp/storage.json"; then ENDED=1; break; fi
  sleep 1
done
((ENDED)) && pass "10: the process ended" || bad "10: the process did not end: $(pyget "j['process']" "$tmp/storage.json")"
# Shadow fields (appLogic.shadowFields.prefix SF_) are stripped when Task_1 ends: null in the stored data, the rest kept.
if curl -fsS -m 20 -o "$tmp/skjema.json" -H "Authorization: Bearer $TOKEN" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$GUID/data/$EL"; then
  py "all(v is None for k,v in j['root'].items() if k.startswith('SF_')) and 'SF_validate-tags' in j['root'] and j['root']['fornavn']=='Ola'" "$tmp/skjema.json" \
    && pass "10: the SF_ fields are null in the stored skjema, the rest is kept" || bad "10: stored skjema after the task: $(head -c 300 "$tmp/skjema.json")"
else bad "10: skjema not readable from Storage"; fi
upload "10: upload after the process ended" 409 vedlegg-cv "$tmp/small.pdf" application/pdf "Etter.pdf"
req "10: tags after the process ended" PUT "$INST/data/$LAST/tags?$TAGS_QS" 409 '{"tags":["diploma"]}'
req "10: delete after the process ended" DELETE "$INST/data/$LAST?language=nb" 409

# 11. Summary.
if ((fail)); then echo "SMOKE M4 ATTACHMENTS: FAIL"; exit 1; fi
echo "SMOKE M4 ATTACHMENTS: PASS"
