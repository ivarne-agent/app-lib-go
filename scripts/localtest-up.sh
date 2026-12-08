#!/usr/bin/env bash
# Start the localtest-v2 platform stack in minimal mode (idempotent) and wait until the front door answers.
#
#   scripts/localtest-up.sh
#
# Minimal mode = five containers (postgres, storage, workflow-engine, localtest, otel-files); Register, Profile,
# Authentication, a permit-all PDP, Access Management, Events, Notifications and the PDF service are emulated in the
# front door. See docs/m0-localtest-runbook.md.
#
# Environment (all optional):
#   LOCALTEST_REPO   the localtest-research checkout     (default /home/agent/code/localtest-research/localtest)
#   STUDIOCTL_HOME   short path to the studioctl dev home (default $HOME/m0-home; must be short because
#                    studioctl-server listens on a Unix socket below it, 107 character limit)
#   PLATFORM         the front door origin               (default http://local.altinn.cloud:8000)
set -euo pipefail

LOCALTEST_REPO=${LOCALTEST_REPO:-/home/agent/code/localtest-research/localtest}
STUDIOCTL_HOME=${STUDIOCTL_HOME:-$HOME/m0-home}
PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
CLI_DIR=$LOCALTEST_REPO/studioctl/src/cli
export STUDIOCTL_HOME

if curl -fsS -m 3 -o /dev/null "$PLATFORM/health" 2>/dev/null; then
  echo "front door already answers at $PLATFORM"
  exit 0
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
"$STUDIOCTL" env up -r localtest-v2 --minimal
echo "stack up after $(($(date +%s) - start)) s"
curl -fsS -m 5 "$PLATFORM/health"; echo
free -m | sed -n '1,2p'
