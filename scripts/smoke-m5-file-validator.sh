#!/usr/bin/env bash
# M5 smoke test: the example app's file validator kun-a4 (examples/form-app/files.go) on the data type vedlegg of
# ttd/go-form-app, through the front door.
#
#   scripts/run-example.sh && scripts/smoke-m5-file-validator.sh
#
# Checks: a PNG of 595 x 842 pixels and a PDF are accepted (200, the element in the instance and in Storage); a PNG of
# another size, and a file sent as image/png that is not a PNG, are refused (400 "File validation failed", one issue
# from the validator kun-a4 with the text key vedlegg.ikke-a4 and its translated description, nothing stored). The
# instance it creates is hard deleted at the end. Prints PASS/FAIL per check and exits non-zero when any check fails.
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
    local code
    code=$(curl -s -m 10 -o /dev/null -w '%{http_code}' -X DELETE -H "Authorization: Bearer $TOKEN" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$GUID?hard=true" || true)
    [[ $code == 200 ]] && echo "cleanup: instance $GUID hard deleted" || echo "WARN could not hard delete instance $GUID (status $code)"
  fi
  rm -rf "$tmp"
}
trap cleanup EXIT

pass() { echo "PASS $1"; }
bad() { echo "FAIL $1"; fail=1; }
py() { python3 -I -c 'import json,sys; j=json.load(open(sys.argv[2])); sys.exit(0 if eval(sys.argv[1]) else 1)' "$1" "$2"; }
pyget() { python3 -I -c 'import json,sys; j=json.load(open(sys.argv[2])); print(eval(sys.argv[1]))' "$1" "$2"; }
dump() { head -c 600 "$tmp/body" | sed 's/^/     /'; echo; }
check() { if py "$2" "$tmp/body"; then pass "$1"; else bad "$1 ($2)"; dump; fi; }

TOKEN=$(test_user_token "$PLATFORM" "$USER_ID") || { echo "FAIL token: no test user token from $PLATFORM"; exit 1; }
# The index page issues the XSRF pair (cookie AS-XSRF-TOKEN, readable cookie XSRF-TOKEN echoed in the header).
jar=$tmp/jar
curl -fsS -m 20 -o /dev/null -c "$jar" -b "AltinnStudioRuntime=$TOKEN" "$BASE/" || { echo "FAIL index page"; exit 1; }
XSRF=$(awk '$6=="XSRF-TOKEN"{print $7}' "$jar")
[[ -n $XSRF ]] || { echo "FAIL no XSRF-TOKEN cookie from the index page"; exit 1; }
COOKIES="AltinnStudioRuntime=$TOKEN; AS-XSRF-TOKEN=$(awk '$6=="AS-XSRF-TOKEN"{print $7}' "$jar"); XSRF-TOKEN=$XSRF"

# png WIDTH HEIGHT FILE: a valid grayscale PNG of that size.
png() {
  python3 -I -c '
import struct, sys, zlib
w, h = int(sys.argv[1]), int(sys.argv[2])
def chunk(t, d):
    c = struct.pack(">I", len(d)) + t + d
    return c + struct.pack(">I", zlib.crc32(t + d) & 0xffffffff)
raw = b"".join(b"\x00" + b"\xff" * w for _ in range(h))
open(sys.argv[3], "wb").write(b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", w, h, 8, 0, 0, 0, 0)) + chunk(b"IDAT", zlib.compress(raw)) + chunk(b"IEND", b""))
' "$1" "$2" "$3"
}
png 595 842 "$tmp/a4.png"
png 842 595 "$tmp/landscape.png"
printf '%%PDF-1.4\n1 0 obj\n<<>>\nendobj\ntrailer\n<<>>\n%%%%EOF\n' >"$tmp/small.pdf"
printf 'this is not a png\n' >"$tmp/fake.png"

# upload NAME WANT_STATUS FILE CONTENT_TYPE FILENAME: like the frontend, the raw file as body.
upload() {
  local name=$1 want=$2 file=$3 ctype=$4 fname=$5 got
  got=$(curl -s -m 60 -o "$tmp/body" -w '%{http_code}' -X POST -H "Cookie: $COOKIES" -H "X-XSRF-TOKEN: $XSRF" \
    -H 'Accept: application/json, text/plain, */*' -H "Content-Type: $ctype" -H "Content-Disposition: attachment; filename=$fname" \
    --data-binary "@$file" "$BASE/instances/$PARTY_ID/$GUID/data/vedlegg?language=nb" || true)
  if [[ $got == "$want" ]]; then pass "$name -> $got"; else bad "$name -> $got, want $want"; dump; fi
}
# vedlegg_in_storage: the filenames of the vedlegg elements of the instance in Storage, sorted and comma separated.
vedlegg_in_storage() {
  curl -fsS -m 20 -o "$tmp/storage.json" -H "Authorization: Bearer $TOKEN" "$PLATFORM/storage/api/v1/instances/$PARTY_ID/$GUID"
  pyget "','.join(sorted(d['filename'] for d in j['data'] if d['dataType']=='vedlegg'))" "$tmp/storage.json"
}

# 1. Instantiate.
got=$(curl -s -m 60 -o "$tmp/body" -w '%{http_code}' -X POST -H "Cookie: $COOKIES" -H "X-XSRF-TOKEN: $XSRF" -H 'Accept: application/json' \
  "$BASE/instances?instanceOwnerPartyId=$PARTY_ID&language=nb" || true)
[[ $got == 201 ]] && pass "1: instantiate -> 201" || { bad "1: instantiate -> $got"; dump; exit 1; }
GUID=$(pyget 'j["id"].split("/")[1]' "$tmp/body")

# 2. Accepted: an A4 PNG and a PDF (the validator only looks at PNGs).
upload "2: upload an A4 PNG (595x842)" 200 "$tmp/a4.png" image/png "a4.png"
check "2: newDataElementId, element of vedlegg named a4.png in the instance" \
  "len(j['newDataElementId'])==36 and any(d['id']==j['newDataElementId'] and d['dataType']=='vedlegg' and d['filename']=='a4.png' and d['contentType']=='image/png' for d in j['instance']['data'])"
upload "2: upload a PDF" 200 "$tmp/small.pdf" application/pdf "small.pdf"
[[ $(vedlegg_in_storage) == "a4.png,small.pdf" ]] && pass "2: Storage has a4.png and small.pdf" || bad "2: Storage has: $(vedlegg_in_storage)"

# 3. Refused: a PNG of another size.
upload "3: upload a landscape PNG (842x595)" 400 "$tmp/landscape.png" image/png "landscape.png"
check "3: title File validation failed, one issue: severity error, source kun-a4, text key vedlegg.ikke-a4, translated description" \
  "j['status']==400 and j['title']=='File validation failed' and len(j['uploadValidationIssues'])==1 and j['uploadValidationIssues'][0]['source']=='kun-a4' and j['uploadValidationIssues'][0]['customTextKey']=='vedlegg.ikke-a4' and j['uploadValidationIssues'][0]['severity']==1 and 'A4' in j['uploadValidationIssues'][0]['description']"
echo "     issue: $(pyget "j['uploadValidationIssues'][0]" "$tmp/body")"

# 4. Refused: a file that is called a PNG and is not one.
upload "4: upload text as image/png" 400 "$tmp/fake.png" image/png "fake.png"
check "4: one issue from kun-a4" \
  "j['title']=='File validation failed' and len(j['uploadValidationIssues'])==1 and j['uploadValidationIssues'][0]['source']=='kun-a4'"

# 5. Nothing of the refused uploads was stored.
[[ $(vedlegg_in_storage) == "a4.png,small.pdf" ]] && pass "5: Storage still has only a4.png and small.pdf" || bad "5: Storage has: $(vedlegg_in_storage)"

echo
[[ $fail == 0 ]] && echo "ALL PASS" || { echo "SOME FAILED"; exit 1; }
