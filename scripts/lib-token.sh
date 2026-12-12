# shellcheck shell=bash
# Sourced by the smoke scripts: fetch a test user token at authentication level 3 (the example app's policy requires
# level 3; a real PDP denies level 2, and GetTestUserToken defaults to 2).
#
#   . "$(dirname "${BASH_SOURCE[0]}")/lib-token.sh"
#   TOKEN=$(test_user_token "$PLATFORM" "$USER_ID") || { echo "FAIL token ..."; exit 1; }
#
# AUTH_LEVEL (default 3) overrides the level.
test_user_token() {
  curl -fsS -m 10 "$1/Home/GetTestUserToken/$2?authenticationLevel=${AUTH_LEVEL:-3}"
}
