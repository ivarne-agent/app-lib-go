#!/usr/bin/env bash
# M4 smoke test of the Maskinporten service owner token source (design/m4.md WP T2) against LOCALTEST'S FAKE
# Maskinporten and the full stack's real Authentication exchange.
#
#   scripts/smoke-m4-token.sh        # skips (exit 0) unless the stack runs in full mode
#
# NEVER RUN AGAINST REAL MASKINPORTEN. The fake (localtest/api/maskinporten, LT/localtest/Maskinporten/MaskinportenApi.cs)
# does NOT verify the assertion's signature: this proves the call shape (grant form, discovery, exchange, the Altinn
# token Storage accepts), not that real Maskinporten accepts the assertion. The script shows that by also sending a
# grant with a broken signature, which the fake answers with a token.
#
# Steps: a throw-away RSA key (openssl) as a JWK in scripts/.run/secrets/maskinporten-settings.json (client
# ttd-localtest, authority {front door}/localtest/api/maskinporten/); go-form-app restarted with
# RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME and a host name other than local.altinn.cloud, so the localtest short cut
# (/Home/GetTestOrgToken) is not taken; the app log must name source=maskinporten; smoke-m3.sh (runs A and B, every
# workflow callback acting as the service owner with the exchanged token); the app log has the source's
# "service owner token from Maskinporten and the exchange" line. At the end the key file is removed and the app restarted as before (scripts/run-example.sh).
# Environment: PLATFORM (default http://local.altinn.cloud:8000), RUN_DIR (default scripts/.run).
# shellcheck disable=SC2015  # "A && pass || bad" is intended: pass never fails
set -euo pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
PLATFORM=${PLATFORM:-http://local.altinn.cloud:8000}
RUN_DIR=${RUN_DIR:-$here/.run}
mode=$("$here/stack-mode.sh")
if [[ $mode != full ]]; then
  echo "SKIP smoke-m4-token: the stack is in $mode mode; the Maskinporten exchange needs the full stack's Authentication"
  exit 0
fi

fail=0
pass() { echo "PASS $1"; }
bad() { echo "FAIL $1"; fail=1; }
SECRETS=$RUN_DIR/secrets
FILE=maskinporten-settings.json
APPLOG=$RUN_DIR/ttd-go-form-app.log
tmp=$(mktemp -d)
restore() {
  rm -f "$SECRETS/$FILE"
  rm -rf "$tmp"
  echo "--- restoring go-form-app with the localtest token source"
  "$here/run-example.sh" >/dev/null 2>&1 && echo "     restarted" || echo "WARN run-example.sh failed; restart go-form-app by hand"
}
trap restore EXIT

# A throw-away 2048-bit key as a JWK with all twelve members .NET requires (MaskinportenSettings.cs).
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$tmp/key.pem" 2>/dev/null
openssl rsa -in "$tmp/key.pem" -noout -text 2>/dev/null >"$tmp/key.txt"
mkdir -p "$SECRETS"
( umask 077; python3 -I - "$tmp/key.txt" "$PLATFORM" >"$SECRETS/$FILE" <<'PY'
import base64, json, re, sys, uuid
text = open(sys.argv[1]).read()
def num(name):
    m = re.search(name + r":\s*((?:\s*[0-9a-f]{2}:?)+)", text)
    return int(m.group(1).replace(":", "").replace("\n", "").replace(" ", ""), 16)
def b64(n):
    return base64.urlsafe_b64encode(n.to_bytes((n.bit_length() + 7) // 8, "big")).rstrip(b"=").decode()
e = int(re.search(r"publicExponent: (\d+)", text).group(1))
jwk = {"kty": "RSA", "use": "sig", "alg": "RS256", "kid": "go-t2-" + uuid.uuid4().hex[:8], "e": b64(e),
       "n": b64(num("modulus")), "d": b64(num("privateExponent")), "p": b64(num("prime1")), "q": b64(num("prime2")),
       "dp": b64(num("exponent1")), "dq": b64(num("exponent2")), "qi": b64(num("coefficient"))}
print(json.dumps({"MaskinportenSettings": {"authority": sys.argv[2] + "/localtest/api/maskinporten/",
                                           "clientId": "ttd-localtest", "jwk": jwk}}))
PY
)
pass "throw-away key and $FILE written (owner-only)"

echo "--- 0. the fake does not check signatures"
assert=$(python3 -I -c '
import base64,json,time,uuid
e=lambda o: base64.urlsafe_b64encode(json.dumps(o).encode()).rstrip(b"=").decode()
now=int(time.time())
print(e({"alg":"RS256","typ":"JWT","kid":"nobody"})+"."+e({"iss":"ttd-localtest","aud":"x","scope":"altinn:serviceowner","iat":now,"exp":now+60,"jti":str(uuid.uuid4())})+".bm90LWEtc2lnbmF0dXJl")')
code=$(curl -s -o "$tmp/forged" -w '%{http_code}' -X POST "$PLATFORM/localtest/api/maskinporten/token" \
  --data-urlencode 'grant_type=urn:ietf:params:oauth:grant-type:jwt-bearer' --data-urlencode "assertion=$assert")
if [[ $code == 200 ]] && grep -q access_token "$tmp/forged"; then
  pass "a grant with a broken signature gets a token from the fake ($code): the fake proves the call shape only"
else bad "forged grant -> $code (the fake now checks signatures? update the docs)"; fi

echo "--- 1. go-form-app with the Maskinporten source"
lines=$( (wc -l <"$APPLOG") 2>/dev/null || echo 0)
APP_HOSTNAME=go-t2.local.altinn.cloud RUNTIME_APP_SECRETS_MASKINPORTEN_FILENAME=$FILE "$here/run-example.sh" >"$tmp/run.log" 2>&1 ||
  { bad "run-example.sh failed"; tail -5 "$tmp/run.log"; exit 1; }
src=$(grep -h 'msg="service owner token source"' "$APPLOG" | tail -1)
[[ $src == *source=maskinporten* && $src == *ttd-localtest* ]] && pass "app log: ${src#*msg=}" | cut -c1-220 || bad "token source: $src"

echo "--- 2. smoke-m3 with that source"
if "$here/smoke-m3.sh" >"$tmp/m3.log" 2>&1; then pass "smoke-m3: $(grep -c '^PASS' "$tmp/m3.log") checks PASS"
else bad "smoke-m3 failed"; grep '^FAIL' "$tmp/m3.log" | head -10; fi

# The front door's image does not log the fake's grants at the default level; the app logs every new token it gets.
got=$(tail -n +"$((lines + 1))" "$APPLOG" | grep -c 'msg="service owner token from Maskinporten and the exchange" client=ttd-localtest' || true)
((got >= 1)) && pass "app: $got service owner token(s) from the fake Maskinporten and the real exchange" ||
  bad "app: no token from the Maskinporten source in its log"
tail -n +"$((lines + 1))" "$APPLOG" | grep -iE 'level=(ERROR|WARN).*(token|maskinporten|exchange)' >"$tmp/err" || true
[[ ! -s $tmp/err ]] && pass "app: no token error" || { bad "app: token errors"; head -3 "$tmp/err" | cut -c1-250; }

if ((fail)); then echo "SMOKE M4 TOKEN: FAIL"; exit 1; fi
echo "SMOKE M4 TOKEN: PASS (against localtest's fake Maskinporten, which does not check signatures)"
