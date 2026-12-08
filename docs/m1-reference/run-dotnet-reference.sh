#!/usr/bin/env bash
# Start (or restart) the .NET v9 reference app ttd/dotnet-form-app on port 5006 against the running localtest-v2 stack
# and register it with the front door. Idempotent. Stop it with: docs/m1-reference/run-dotnet-reference.sh stop
#
# Everything lives in the scratch dir below: App/ (template v9 + form-app config), artifacts/ (build output),
# frontend-dist/ (copy of the Go example's 2026-11-20 frontend bundle, served by cors_server.py on :8081 so that both
# apps use the same bundle), secrets/ (app-codes.json with the WorkflowEngineCallback code), certs/ (access token pfx).
set -euo pipefail
S=${DOTNET_REF_DIR:-/tmp/claude-1000/-home-agent-code/1452c7fc-41c9-40a1-a0d4-62990c69f2a6/scratchpad/dotnet-ref}
PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
PORT=${PORT:-5006}; FEPORT=${FEPORT:-8081}
ORG=ttd; APP=dotnet-form-app
RUN=$S/run; mkdir -p "$RUN"

stop_pid() { local f=$1; if [[ -f $f ]]; then local p; p=$(cat "$f"); kill "$p" 2>/dev/null && for _ in $(seq 1 20); do kill -0 "$p" 2>/dev/null || break; sleep 0.25; done; rm -f "$f"; fi; }
stop_pid "$RUN/app.pid"; stop_pid "$RUN/fe.pid"
if [[ ${1:-} == stop ]]; then
  curl -s -o /dev/null -X DELETE "$PLATFORM/localtest/api/apps/$ORG/$APP" || true
  echo "stopped and deregistered $ORG/$APP"; exit 0
fi
curl -fsS -m 3 -o /dev/null "$PLATFORM/health" || { echo "front door not answering at $PLATFORM" >&2; exit 1; }

DLL=$S/artifacts/bin/App/release/Altinn.Application.dll
if [[ ! -f $DLL ]]; then
  # one build at a time, one MSBuild node, output into scratch only
  (cd "$S/App" && dotnet build -m:1 -c Release --artifacts-path "$S/artifacts" -p:UseSharedCompilation=false --nologo -v q)
  dotnet build-server shutdown >/dev/null 2>&1 || true
fi

( cd "$S/frontend-dist" && exec nohup python3 "$S/cors_server.py" "$S/frontend-dist" "$FEPORT" >"$RUN/fe.log" 2>&1 </dev/null ) & echo $! >"$RUN/fe.pid"

HOSTNAME_=${PLATFORM#http://}; HOSTNAME_=${HOSTNAME_%%:*}; HP=${PLATFORM#http://}
export ASPNETCORE_ENVIRONMENT=Development
export DOTNET_gcConcurrent=0 DOTNET_GCHeapHardLimit=0x30000000 DOTNET_TieredPGO=0
export Logging__LogLevel__Default=Debug Logging__LogLevel__Microsoft=Warning Logging__LogLevel__System=Warning
export AccessTokenSettings__AccessTokenSigningCertificateFullPath="$S/certs/localtest-accesstoken.pfx"
export AccessTokenSettings__AccessTokenSigningKeysFolder="/certs/"      # v9 concatenates parent-of-cwd + folder + file
export AccessTokenSettings__AccessTokenSigningCertificateFileName="localtest-accesstoken.pfx"
export Kestrel__EndPoints__Http__Url="http://0.0.0.0:$PORT"
export AppSettings__OpenIdWellKnownEndpoint="$PLATFORM/authentication/api/v1/openid/"
export AppSettings__AppFrontendAssetBaseUrl="http://localhost:$FEPORT"
export GeneralSettings__ExternalAppBaseUrl="$PLATFORM/$ORG/$APP/"
export GeneralSettings__HostName="$HOSTNAME_"
export PlatformSettings__ApiStorageEndpoint="$PLATFORM/storage/api/v1/"
export PlatformSettings__ApiRegisterEndpoint="$PLATFORM/register/api/v1/"
export PlatformSettings__ApiProfileEndpoint="$PLATFORM/profile/api/v1/"
export PlatformSettings__ApiAuthenticationEndpoint="$PLATFORM/authentication/api/v1/"
export PlatformSettings__ApiAuthorizationEndpoint="$PLATFORM/authorization/api/v1/"
export PlatformSettings__ApiEventsEndpoint="$PLATFORM/events/api/v1/"
export PlatformSettings__ApiPdf2Endpoint="http://pdf.$HP/pdf"
export PlatformSettings__ApiNotificationEndpoint="$PLATFORM/notifications/api/v1/"
export PlatformSettings__ApiCorrespondenceEndpoint="$PLATFORM/correspondence/api/v1/"
export PlatformSettings__ApiAccessManagementEndpoint="$PLATFORM/accessmanagement/api/v1/"
export PlatformSettings__ApiWorkflowEngineEndpoint="http://workflow-engine.$HP/api/v1/"
export PlatformFrontendSettings__ArbeidsflateInboxUrl="http://af.$HP/"
export PlatformFrontendSettings__LogoutUrl="$PLATFORM/authentication/api/v1/logout"
export AppSettings__RuntimeSecretsDirectory="$S/secrets"
export RUNTIME_APP_SECRETS_DIR="$S/secrets" RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME=maskinporten-settings.json RUNTIME_APP_SECRETS_APPCODES_FILENAME=app-codes.json
export STUDIOCTL_APP_RUN=1

( cd "$S/App" && exec nohup dotnet "$DLL" --Logging:LogLevel:System.Net.Http.HttpClient=Information --Logging:LogLevel:Microsoft.AspNetCore.Hosting.Diagnostics=Information >"$RUN/app.log" 2>&1 </dev/null ) & echo $! >"$RUN/app.pid"
for i in $(seq 1 90); do curl -sf -o /dev/null "http://127.0.0.1:$PORT/$ORG/$APP/api/v1/applicationmetadata" && break; sleep 1; done
echo "app $ORG/$APP on :$PORT pid $(cat "$RUN/app.pid"), ready after ${i}s, log $RUN/app.log"
curl -s -m 120 -X PUT "$PLATFORM/localtest/api/apps/$ORG/$APP" -H 'Content-Type: application/json' \
  -d "{\"url\":\"http://host.docker.internal:$PORT\"}"; echo
