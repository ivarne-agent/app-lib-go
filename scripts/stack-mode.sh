#!/usr/bin/env bash
# Print the mode of the running localtest-v2 stack: "minimal", "full" or "down".
#
#   scripts/stack-mode.sh
#
# Minimal mode has no localtest-v2-authorization container (the PDP is emulated in the front door); the default
# stack has. Reads `docker ps`; touches nothing.
set -euo pipefail

names=$(docker ps --format '{{.Names}}' 2>/dev/null || true)
if ! grep -qx 'localtest-v2-localtest' <<<"$names"; then
  echo down
elif grep -qx 'localtest-v2-authorization' <<<"$names"; then
  echo full
else
  echo minimal
fi
