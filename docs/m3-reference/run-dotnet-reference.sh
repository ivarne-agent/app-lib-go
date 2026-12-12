#!/usr/bin/env bash
# Start (or restart) the .NET v9 process reference app ttd/dotnet-process-app on port 5006 behind logging proxies,
# against the running localtest-v2 stack, and register it with the front door. Stop everything with:
#   run-dotnet-reference.sh stop
#
# Layout of the scratch dir ($DOTNET_REF_DIR):
#   App/            template v9 (altinn-studio src/App/template/v9/src/App) + the config in docs/m3-reference/config
#   artifacts/      build output
#   frontend-dist/  frontend bundle (copy of scripts/.run/frontend-dist), served by cors_server.py on :$FEPORT
#   secrets/        app-codes.json with the WorkflowEngineCallback code (studioctl's local-dev code)
#   certs/          localtest-accesstoken.pfx
#   capture/        logproxy binary (built from docs/m3-reference/capture/proxy) and the JSONL logs ($CAPTURE_DIR)
#
# Proxies (one logproxy process, global sequence numbers, one JSONL per listener):
#   inbound   0.0.0.0:$INPORT  -> 127.0.0.1:$PORT                       (front door and engine -> app; Host kept)
#   platform  127.0.0.1:5110   -> local.altinn.cloud:8000              (Storage, Register, Profile, Auth, PDP, AM, Events, GetTestOrgToken)
#   engine    127.0.0.1:5111   -> workflow-engine.local.altinn.cloud:8000
#   pdf       127.0.0.1:5112   -> pdf.local.altinn.cloud:8000
set -euo pipefail
S=${DOTNET_REF_DIR:?set DOTNET_REF_DIR to the scratch dir}
CAP=${CAPTURE_DIR:-$S/capture/logs}
PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
PORT=${PORT:-5006}; INPORT=${INPORT:-5106}; FEPORT=${FEPORT:-8081}
ORG=ttd; APP=dotnet-process-app
RUN=$S/run; mkdir -p "$RUN" "$CAP"

stop_pid() { local f=$1; if [[ -f $f ]]; then local p; p=$(cat "$f"); kill "$p" 2>/dev/null && for _ in $(seq 1 20); do kill -0 "$p" 2>/dev/null || break; sleep 0.25; done; rm -f "$f"; fi; }
stop_pid "$RUN/app.pid"; stop_pid "$RUN/fe.pid"; stop_pid "$RUN/proxy.pid"
if [[ ${1:-} == stop ]]; then
  curl -s -o /dev/null -X DELETE "$PLATFORM/localtest/api/apps/$ORG/$APP" || true
  echo "stopped and deregistered $ORG/$APP"; exit 0
fi
curl -fsS -m 3 -o /dev/null "$PLATFORM/health" || { echo "front door not answering at $PLATFORM" >&2; exit 1; }

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
STUDIO=${ALTINN_STUDIO:-/home/agent/code/altinn-studio}             # checkout at c2519eb667 (template v9)
LOCALTEST=${LOCALTEST_RESEARCH:-/home/agent/code/localtest-research/localtest}   # certs + studioctl's app-codes
if [[ ! -d $S/App ]]; then
  # Build the scratch dir from the template and the config captured in docs/m3-reference/config
  mkdir -p "$S"
  cp -r "$STUDIO/src/App/template/v9/src/App" "$S/App"; cp "$STUDIO/src/App/template/v9/global.json" "$S/"
  rm -rf "$S/App/config" "$S/App/ui" "$S/App/models"; mkdir -p "$S/App/config/process" "$S/App/config/authorization" "$S/App/wwwroot"
  cp "$HERE/config/process.bpmn" "$S/App/config/process/"; cp "$HERE/config/policy.xml" "$S/App/config/authorization/"
  cp "$HERE/config/applicationmetadata.json" "$S/App/config/"; cp -r "$HERE/config/texts" "$S/App/config/"
  cp -r "$HERE/config/ui" "$HERE/config/models" "$S/App/"
  cp "$HERE/../../examples/form-app/App/wwwroot/testData.json" "$S/App/wwwroot/"
  mkdir -p "$S/certs" "$S/secrets" "$S/capture"
  cp "$LOCALTEST/certs/localtest-accesstoken.pfx" "$S/certs/"
  cp "$LOCALTEST/studioctl/src/cli/internal/appsecrets/testdata/app-codes.golden.json" "$S/secrets/app-codes.json"
  cp -r "$HERE/../../scripts/.run/frontend-dist" "$S/frontend-dist"; cp "$HERE/capture/cors_server.py" "$S/"
  (cd "$HERE/capture/proxy" && go build -o "$S/capture/logproxy" .)
fi

DLL=$S/artifacts/bin/App/release/Altinn.Application.dll
if [[ ! -f $DLL ]]; then
  (cd "$S/App" && dotnet build -m:1 -c Release --artifacts-path "$S/artifacts" -p:UseSharedCompilation=false --nologo -v q)
  dotnet build-server shutdown >/dev/null 2>&1 || true
fi

HP=${PLATFORM#http://}; HOSTNAME_=${HP%%:*}
( exec nohup "$S/capture/logproxy" -dir "$CAP" \
    -l "inbound=0.0.0.0:$INPORT,http://127.0.0.1:$PORT,keep" \
    -l "platform=127.0.0.1:5110,$PLATFORM" \
    -l "engine=127.0.0.1:5111,http://workflow-engine.$HP" \
    -l "pdf=127.0.0.1:5112,http://pdf.$HP" >"$RUN/proxy.log" 2>&1 </dev/null ) & echo $! >"$RUN/proxy.pid"
( cd "$S/frontend-dist" && exec nohup python3 "$S/cors_server.py" "$S/frontend-dist" "$FEPORT" >"$RUN/fe.log" 2>&1 </dev/null ) & echo $! >"$RUN/fe.pid"

P=http://127.0.0.1:5110
export ASPNETCORE_ENVIRONMENT=Development
export DOTNET_gcConcurrent=0 DOTNET_GCHeapHardLimit=0x30000000 DOTNET_TieredPGO=0
export Logging__LogLevel__Default=Debug Logging__LogLevel__Microsoft=Warning Logging__LogLevel__System=Warning
export AccessTokenSettings__AccessTokenSigningCertificateFullPath="$S/certs/localtest-accesstoken.pfx"
export AccessTokenSettings__AccessTokenSigningKeysFolder="/certs/"
export AccessTokenSettings__AccessTokenSigningCertificateFileName="localtest-accesstoken.pfx"
export Kestrel__EndPoints__Http__Url="http://127.0.0.1:$PORT"
export AppSettings__OpenIdWellKnownEndpoint="$P/authentication/api/v1/openid/"
export AppSettings__AppFrontendAssetBaseUrl="http://localhost:$FEPORT"
export GeneralSettings__ExternalAppBaseUrl="$PLATFORM/$ORG/$APP/"
export GeneralSettings__HostName="$HOSTNAME_"          # local.altinn.cloud: makes IsLocaltestPlatform() true
export PlatformSettings__ApiStorageEndpoint="$P/storage/api/v1/"   # its authority is also the GetTestOrgToken base
export PlatformSettings__ApiRegisterEndpoint="$P/register/api/v1/"
export PlatformSettings__ApiProfileEndpoint="$P/profile/api/v1/"
export PlatformSettings__ApiAuthenticationEndpoint="$P/authentication/api/v1/"
export PlatformSettings__ApiAuthorizationEndpoint="$P/authorization/api/v1/"
export PlatformSettings__ApiEventsEndpoint="$P/events/api/v1/"
export PlatformSettings__ApiPdf2Endpoint="http://127.0.0.1:5112/pdf"
export PlatformSettings__ApiNotificationEndpoint="$P/notifications/api/v1/"
export PlatformSettings__ApiCorrespondenceEndpoint="$P/correspondence/api/v1/"
export PlatformSettings__ApiAccessManagementEndpoint="$P/accessmanagement/api/v1/"
export PlatformSettings__ApiWorkflowEngineEndpoint="http://127.0.0.1:5111/api/v1/"
export PlatformFrontendSettings__ArbeidsflateInboxUrl="http://af.$HP/"
export PlatformFrontendSettings__LogoutUrl="$PLATFORM/authentication/api/v1/logout"
export AppSettings__RuntimeSecretsDirectory="$S/secrets"
export RUNTIME_APP_SECRETS_DIR="$S/secrets" RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME=maskinporten-settings.json RUNTIME_APP_SECRETS_APPCODES_FILENAME=app-codes.json
export STUDIOCTL_APP_RUN=1

# studioctl-server adopts (and re-registers) any listening process whose command line contains "Altinn.Application"
# or "Altinn.App"; run the app through neutrally named links so it stays registered at the inbound proxy.
B=$S/runbin; rm -rf "$B"; mkdir -p "$B"
for f in "$(dirname "$DLL")"/*; do ln -s "$f" "$B/"; done
ln -s "$DLL" "$B/refapp.dll"
ln -s "${DLL%.dll}.runtimeconfig.json" "$B/refapp.runtimeconfig.json"
ln -s "${DLL%.dll}.deps.json" "$B/refapp.deps.json"
( cd "$S/App" && exec nohup dotnet exec --runtimeconfig "$B/refapp.runtimeconfig.json" --depsfile "$B/refapp.deps.json" "$B/refapp.dll" --Logging:LogLevel:System.Net.Http.HttpClient=Information --Logging:LogLevel:Microsoft.AspNetCore.Hosting.Diagnostics=Information >>"$RUN/app.log" 2>&1 </dev/null ) & echo $! >"$RUN/app.pid"
for i in $(seq 1 90); do curl -sf -o /dev/null "http://127.0.0.1:$PORT/$ORG/$APP/api/v1/applicationmetadata" && break; sleep 1; done
echo "app $ORG/$APP on :$PORT pid $(cat "$RUN/app.pid"), ready after ${i}s, log $RUN/app.log; proxies log to $CAP"
curl -s -m 120 -X PUT "$PLATFORM/localtest/api/apps/$ORG/$APP" -H 'Content-Type: application/json' \
  -d "{\"url\":\"http://host.docker.internal:$INPORT\"}"; echo
