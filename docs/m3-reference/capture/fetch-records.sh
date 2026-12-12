#!/usr/bin/env bash
# Fetch the engine's and Storage's own records of an instance: fetch-records.sh OUTDIR RUN PARTY GUID
# Engine: GET workflows?collectionKey=, GET collections/{guid} (no auth); Storage: instance + instanceevents with a
# service owner token from GetTestOrgToken. JWT signatures are cut before saving.
set -euo pipefail
OUT=$1 RUN=$2 PARTY=$3 G=$4
PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}; HP=${PLATFORM#http://}
E="http://workflow-engine.$HP/api/v1/ttd%2Fdotnet-process-app"
mkdir -p "$OUT"
TOK=$(curl -fsS "$PLATFORM/Home/GetTestOrgToken?org=ttd&orgNumber=991825827&authenticationLevel=3&scopes=altinn:serviceowner/instances.read%20altinn:serviceowner/instances.write")
cut_sig() { python3 -c '
import json,re,sys
s=sys.stdin.read()
s=re.sub(r"(eyJ[A-Za-z0-9_-]+\.eyJ[A-Za-z0-9_-]+)\.[A-Za-z0-9_-]+", r"\1.<sig>", s)
try: print(json.dumps(json.loads(s), indent=2, ensure_ascii=False))
except Exception: print(s)'; }
curl -fsS "$E/workflows?collectionKey=$G" | cut_sig >"$OUT/$RUN-workflows.json"
curl -fsS "$E/collections/$G" | cut_sig >"$OUT/$RUN-collection.json"
curl -fsS -H "Authorization: Bearer $TOK" "$PLATFORM/storage/api/v1/instances/$PARTY/$G" | cut_sig >"$OUT/$RUN-storage-instance.json"
curl -fsS -H "Authorization: Bearer $TOK" "$PLATFORM/storage/api/v1/instances/$PARTY/$G/events" | cut_sig >"$OUT/$RUN-storage-instanceevents.json"
echo "$RUN: $(wc -c <"$OUT/$RUN-workflows.json") B workflows, $(wc -c <"$OUT/$RUN-storage-instanceevents.json") B events"
