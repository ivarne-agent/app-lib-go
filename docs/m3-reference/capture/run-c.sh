#!/usr/bin/env bash
# Run C: process API edge cases with curl and a test user token (the inbound proxy records everything).
#  C1: new instance, process/next with the required navn empty, GET process, GET process/history, process/next with an
#      action Task_1 does not allow, fill navn, process/next (-> PDF -> end), process/next on the ended process.
#  C2: new instance with harKommentar=ja, process/next -> Task_2, GET process, process/next {"action":"reject"} by
#      curl, process/next -> Task_2, process/next without an action on the confirmation task.
set -uo pipefail
OUT=${OUT:?}; INPORT=${INPORT:-5106}
PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}; B=$PLATFORM/ttd/dotnet-process-app
mark() { curl -s -o /dev/null "http://127.0.0.1:$INPORT/__marker/$1"; }
T=$(curl -fsS "$PLATFORM/Home/GetTestUserToken?userId=30001&authenticationLevel=3")
H=(-H "Authorization: Bearer $T")
call() { # name method url [body]
  local name=$1 m=$2 u=$3 body=${4-}; mark "C-$name"
  local args=(-s -o "$OUT/C-$name.body" -D "$OUT/C-$name.headers" -w '%{http_code} %{time_total}' -X "$m" "${H[@]}" "$u")
  [[ -n $body ]] && args+=(-H 'Content-Type: application/json' -d "$body")
  local r; r=$(curl "${args[@]}"); echo "C-$name: $m $u -> $r" >&2
}
patch() { # name instance dataId ops
  call "$1" PATCH "$B/instances/$2/data?language=nb" "{\"patches\":[{\"dataElementId\":\"$3\",\"patch\":$4}],\"ignoredValidators\":[]}"
}
new_instance() {
  call "$1" POST "$B/instances?instanceOwnerPartyId=530001&language=nb"
  python3 -c "import json,sys;d=json.load(open(sys.argv[1]));print(d['id'],[x['id'] for x in d['data'] if x['dataType']=='skjema'][0])" "$OUT/C-$1.body"
}

if [[ ${SECTION:-all} == all ]]; then
read -r I1 D1 < <(new_instance 01-create)
echo "C1 instance $I1 data $D1"
call 02-get-process GET "$B/instances/$I1/process"
call 03-next-required-missing PUT "$B/instances/$I1/process/next?language=nb"
call 04-get-history GET "$B/instances/$I1/process/history"
call 05-next-action-confirm-not-allowed PUT "$B/instances/$I1/process/next?language=nb" '{"action":"confirm"}'
call 06-next-action-unknown PUT "$B/instances/$I1/process/next?language=nb" '{"action":"foo"}'
patch 07-patch-navn "$I1" "$D1" '[{"op":"test","path":"/navn","value":null},{"op":"replace","path":"/navn","value":"Per"}]'
call 08-next-ok PUT "$B/instances/$I1/process/next?language=nb"
call 09-next-on-ended PUT "$B/instances/$I1/process/next?language=nb"
call 10-get-process-ended GET "$B/instances/$I1/process"
call 11-get-history-ended GET "$B/instances/$I1/process/history"

read -r I2 D2 < <(new_instance 20-create)
echo "C2 instance $I2 data $D2"
patch 21-patch "$I2" "$D2" '[{"op":"test","path":"/navn","value":null},{"op":"replace","path":"/navn","value":"Lise"},{"op":"test","path":"/harKommentar","value":null},{"op":"replace","path":"/harKommentar","value":"ja"}]'
call 22-next-to-task2 PUT "$B/instances/$I2/process/next?language=nb"
call 23-get-process-task2 GET "$B/instances/$I2/process"
call 24-next-reject PUT "$B/instances/$I2/process/next?language=nb" '{"action":"reject"}'
call 25-next-to-task2-again PUT "$B/instances/$I2/process/next?language=nb"
call 26-next-no-action-on-task2 PUT "$B/instances/$I2/process/next?language=nb"
call 27-get-history GET "$B/instances/$I2/process/history"
echo "$I1 $I2" > "$OUT/C-instances.txt"
fi

# C3: actions on Task_1 once its data is valid (with navn empty, validation answers first, see C-05/C-06)
read -r I3 D3 < <(new_instance 30-create)
echo "C3 instance $I3 data $D3"
patch 31-patch-navn "$I3" "$D3" '[{"op":"test","path":"/navn","value":null},{"op":"replace","path":"/navn","value":"Nils"},{"op":"test","path":"/harKommentar","value":null},{"op":"replace","path":"/harKommentar","value":"ja"}]'
call 32-next-action-unknown-valid PUT "$B/instances/$I3/process/next?language=nb" '{"action":"foo"}'
call 33-get-process-after-unknown GET "$B/instances/$I3/process"
call 34-next-action-confirm-on-task2 PUT "$B/instances/$I3/process/next?language=nb" '{"action":"confirm"}'
call 35-get-process GET "$B/instances/$I3/process"
call 36-next-action-sign-on-ended PUT "$B/instances/$I3/process/next?language=nb" '{"action":"sign"}'
call 37-get-history GET "$B/instances/$I3/process/history"
echo "$I3" >> "$OUT/C-instances.txt"
mark C-end
