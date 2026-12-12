#!/usr/bin/env bash
# Start the localtest-v2 platform stack in minimal mode (idempotent) and wait until the front door answers.
#
#   scripts/localtest-up.sh                   minimal stack (default)
#   scripts/localtest-up.sh --full            the default (13 container) stack with the real PDP and pdf3
#   scripts/localtest-up.sh [--full] --switch allow stopping a running stack of the other mode first
#
# Minimal mode = five containers (postgres, storage, workflow-engine, localtest, otel-files); Register, Profile,
# Authentication, a permit-all PDP, Access Management, Events, Notifications and the PDF service are emulated in the
# front door. See docs/m0-localtest-runbook.md.
#
# Environment (all optional):
#   LOCALTEST_REPO   the localtest-research checkout     (default /home/agent/code/localtest-research/localtest)
#   STUDIOCTL_HOME   short path to the studioctl dev home (default $HOME/m0-home; must be short because
#                    studioctl-server listens on a Unix socket below it, 107 character limit)
#   STUDIO_CA_BUNDLE the host CA bundle (needed for --full: pdf3's Chromium imports it; default
#                    /etc/ssl/certs/ca-certificates.crt when that file exists)
#   PLATFORM         the front door origin               (default http://local.altinn.cloud:8000)
set -euo pipefail

LOCALTEST_REPO=${LOCALTEST_REPO:-/home/agent/code/localtest-research/localtest}
STUDIOCTL_HOME=${STUDIOCTL_HOME:-$HOME/m0-home}
PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
CLI_DIR=$LOCALTEST_REPO/studioctl/src/cli
export STUDIOCTL_HOME

mode=minimal
switch=0
for arg in "$@"; do
  case $arg in
    --full) mode=full ;;
    --minimal) mode=minimal ;;
    --switch) switch=1 ;;
    *) echo "usage: $0 [--full] [--switch]" >&2; exit 2 ;;
  esac
done

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
running=$("$HERE/stack-mode.sh")
if [[ $running != down && $running != "$mode" && $switch == 0 ]]; then
  echo "a $running stack is running and $mode was asked for; switching stops every container and interrupts all" >&2
  echo "sessions using the stack. Coordinate, then repeat with --switch." >&2
  exit 1
fi
if [[ $running == "$mode" ]] && curl -fsS -m 3 -o /dev/null "$PLATFORM/health" 2>/dev/null; then
  echo "$mode stack already answers at $PLATFORM"
  exit 0
fi

if [[ $mode == full ]]; then
  # pdf3's entrypoint imports the CA bundle into Chromium; without it the render cannot reach the front door over TLS.
  if [[ -z ${STUDIO_CA_BUNDLE:-} && -r /etc/ssl/certs/ca-certificates.crt ]]; then
    export STUDIO_CA_BUNDLE=/etc/ssl/certs/ca-certificates.crt
  fi
  if [[ -z ${STUDIO_CA_BUNDLE:-} || ! -r $STUDIO_CA_BUNDLE ]]; then
    echo "STUDIO_CA_BUNDLE is not set to a readable file; --full needs it (see docs/m4-s1-notes.md)" >&2
    exit 1
  fi
fi

# Build the vendored studioctl (it has the localtest-v2 runtime; the installed one does not) when there is no binary.
if [[ ! -x "$CLI_DIR/build/dev-home/bin/studioctl" ]]; then
  echo "building studioctl (make dev-install, about 40 s) ..."
  make -C "$CLI_DIR" dev-install >/dev/null
fi
# A symlink keeps STUDIOCTL_HOME short enough for the Unix socket.
if [[ ! -e "$STUDIOCTL_HOME" ]]; then
  ln -s "$CLI_DIR/build/dev-home" "$STUDIOCTL_HOME"
fi
STUDIOCTL=$STUDIOCTL_HOME/bin/studioctl

if ! getent hosts local.altinn.cloud >/dev/null; then
  echo "local.altinn.cloud does not resolve to loopback; run: sudo $STUDIOCTL env hosts add -r localtest-v2" >&2
  exit 1
fi

start=$(date +%s)
if [[ $mode == full ]]; then
  "$STUDIOCTL" env up -r localtest-v2
else
  "$STUDIOCTL" env up -r localtest-v2 --minimal
fi
echo "$mode stack up after $(($(date +%s) - start)) s"
curl -fsS -m 5 "$PLATFORM/health"; echo
free -m | sed -n '1,2p'
docker stats --no-stream --format 'table {{.Name}}\t{{.MemUsage}}\t{{.CPUPerc}}' 2>/dev/null || true
