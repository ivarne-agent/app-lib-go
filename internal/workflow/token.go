package workflow

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"altinn.studio/app-lib-go/internal/guid"
)

// maxTokenSize bounds the callback token before it is parsed; a real one is well under 1 KB.
const maxTokenSize = 8 << 10

// ErrUnauthorized is any failure of ValidateToken; the callback answers 401.
var ErrUnauthorized = errors.New("workflow: callback token refused")

// Claim names (JwtClaimTypes in .NET).
const (
	claimJTI      = "jti"
	claimSecretID = "secret_id"
	claimActor    = "actor"
	claimCommands = "commands"
)

// tokenHeader is the only header MintToken writes; ValidateToken accepts alg HS256 with an optional typ JWT.
var tokenHeader = base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))

// MintToken returns the callback token for one enqueue (WorkflowCallbackTokenGenerator.cs:44-91): an HS256 JWT
// keyed by the signing code, jti the instance guid, secret_id the code's id, actor the actor as a JSON string,
// commands the distinct command keys sorted ordinally, iat and nbf now, exp the code's expiry.
func MintToken(codes Codes, instanceGUID string, actor Actor, commands []string, now time.Time) (string, error) {
	if !guid.Valid(instanceGUID) {
		return "", fmt.Errorf("workflow: instance guid %q is not a GUID", instanceGUID)
	}
	keys := slices.Clone(commands)
	slices.Sort(keys)
	keys = slices.Compact(keys)
	if len(keys) == 0 || keys[0] == "" {
		return "", errors.New("workflow: a callback token needs at least one non-empty command key")
	}
	code, err := codes.Signing(now)
	if err != nil {
		return "", err
	}
	actorJSON, err := json.Marshal(actor)
	if err != nil {
		return "", fmt.Errorf("workflow: encode actor: %w", err)
	}
	claims, err := json.Marshal(map[string]any{
		claimJTI:      strings.ToLower(instanceGUID),
		claimSecretID: code.ID,
		claimActor:    string(actorJSON),
		claimCommands: keys,
		"iat":         now.Unix(),
		"nbf":         now.Unix(),
		"exp":         code.ExpiresAt.Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("workflow: encode claims: %w", err)
	}
	input := tokenHeader + "." + base64.RawURLEncoding.EncodeToString(claims)
	token := input + "." + base64.RawURLEncoding.EncodeToString(mac(code.Code, []byte(input)))
	if len(token) > maxTokenSize {
		// ValidateToken would refuse it, and every callback of the enqueue would fail for good.
		return "", fmt.Errorf("workflow: the callback token is %d bytes, over the limit of %d", len(token), maxTokenSize)
	}
	return token, nil
}

// TokenClaims is what a valid callback token says.
type TokenClaims struct {
	InstanceGUID string
	Actor        Actor
	Commands     []string
}

// ValidateToken checks a callback token for the route's instance and command (WorkflowCallbackTokenValidator.cs
// :50-211): compact JWT with alg HS256 and no crit; secret_id names a code that has not been expired for more
// than 5 minutes; the HMAC matches (constant time); exp present and now <= exp + 5 min; nbf, if present,
// now >= nbf - 5 min; jti equals the route guid; commandKey is in commands (exact); actor is a JSON object.
// Any failure is ErrUnauthorized.
func ValidateToken(codes Codes, token, instanceGUID, commandKey string, now time.Time) (TokenClaims, error) {
	c, err := validateToken(codes, token, instanceGUID, commandKey, now)
	if err != nil {
		return TokenClaims{}, fmt.Errorf("%w: %s", ErrUnauthorized, err)
	}
	return c, nil
}

func validateToken(codes Codes, token, instanceGUID, commandKey string, now time.Time) (TokenClaims, error) {
	if token == "" || len(token) > maxTokenSize {
		return TokenClaims{}, errors.New("missing or oversized token")
	}
	if !guid.Valid(instanceGUID) {
		return TokenClaims{}, errors.New("route instance is not a GUID")
	}
	if commandKey == "" {
		return TokenClaims{}, errors.New("no command key")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return TokenClaims{}, errors.New("not a compact JWS")
	}
	headerJSON, err1 := b64url(parts[0])
	claimsJSON, err2 := b64url(parts[1])
	sig, err3 := b64url(parts[2])
	if err := errors.Join(err1, err2, err3); err != nil {
		return TokenClaims{}, errors.New("bad base64url")
	}

	var header map[string]json.RawMessage
	if err := json.Unmarshal(headerJSON, &header); err != nil || header == nil {
		return TokenClaims{}, errors.New("bad header")
	}
	if !jsonStringIs(header["alg"], "HS256") {
		return TokenClaims{}, errors.New("algorithm is not HS256")
	}
	if typ, ok := header["typ"]; ok && !jsonStringIs(typ, "JWT") {
		return TokenClaims{}, errors.New("type is not JWT")
	}
	if _, ok := header["crit"]; ok {
		return TokenClaims{}, errors.New("crit header not supported")
	}

	var claims struct {
		JTI      *string         `json:"jti"`
		SecretID *string         `json:"secret_id"`
		Actor    *string         `json:"actor"`
		Commands []string        `json:"commands"`
		Exp      json.RawMessage `json:"exp"`
		Nbf      json.RawMessage `json:"nbf"`
	}
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		return TokenClaims{}, errors.New("bad claims")
	}
	if claims.SecretID == nil {
		return TokenClaims{}, errors.New("no secret_id")
	}
	code, ok := codes.ByID(*claims.SecretID, now)
	if !ok {
		return TokenClaims{}, errors.New("unknown or expired secret_id")
	}
	if !hmac.Equal(sig, mac(code.Code, []byte(parts[0]+"."+parts[1]))) {
		return TokenClaims{}, errors.New("bad signature")
	}

	// Signed by us from here on; the remaining checks bind it to this callback.
	exp, ok := unixTime(claims.Exp)
	if !ok {
		return TokenClaims{}, errors.New("no exp")
	}
	if now.After(exp.Add(clockSkew)) {
		return TokenClaims{}, errors.New("expired")
	}
	if claims.Nbf != nil {
		nbf, ok := unixTime(claims.Nbf)
		if !ok || now.Before(nbf.Add(-clockSkew)) {
			return TokenClaims{}, errors.New("not yet valid")
		}
	}
	if claims.JTI == nil || *claims.JTI != strings.ToLower(instanceGUID) {
		return TokenClaims{}, errors.New("issued for another instance")
	}
	if !slices.Contains(claims.Commands, commandKey) {
		return TokenClaims{}, fmt.Errorf("command %q not authorized by the token", commandKey)
	}
	if claims.Actor == nil || !strings.HasPrefix(strings.TrimSpace(*claims.Actor), "{") {
		return TokenClaims{}, errors.New("no actor")
	}
	var actor Actor
	if err := json.Unmarshal([]byte(*claims.Actor), &actor); err != nil {
		return TokenClaims{}, errors.New("bad actor")
	}
	return TokenClaims{InstanceGUID: *claims.JTI, Actor: actor, Commands: claims.Commands}, nil
}

func mac(code string, data []byte) []byte {
	h := hmac.New(sha256.New, []byte(code))
	h.Write(data)
	return h.Sum(nil)
}

// b64url decodes unpadded base64url, refusing padding and non-canonical trailing bits.
func b64url(s string) ([]byte, error) {
	return base64.RawURLEncoding.Strict().DecodeString(s)
}

func jsonStringIs(raw json.RawMessage, want string) bool {
	var s string
	return raw != nil && json.Unmarshal(raw, &s) == nil && s == want
}

// unixTime reads a NumericDate: a JSON number of seconds, possibly fractional. A string or null is refused.
func unixTime(raw json.RawMessage) (time.Time, bool) {
	if len(raw) == 0 || !(raw[0] == '-' || raw[0] >= '0' && raw[0] <= '9') {
		return time.Time{}, false
	}
	n := json.Number(raw)
	if i, err := n.Int64(); err == nil {
		return time.Unix(i, 0), true
	}
	f, err := n.Float64()
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) || math.Abs(f) > 1e15 {
		return time.Time{}, false
	}
	sec, frac := math.Modf(f)
	return time.Unix(int64(sec), int64(frac*1e9)), true
}
