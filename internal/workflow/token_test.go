package workflow

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	routeGUID = "36d311dc-e87e-40bf-be5d-04977d3edb73"
	otherGUID = "52ed00fa-b727-4a89-87d0-bd145e51113b"
)

func userActor() Actor {
	return Actor{UserID: ptr(30001), AuthenticationLevel: ptr(3), NationalIdentityNumber: ptr("01019050188"), Language: "nb"}
}

var primaryCommands = []string{"CommonTaskFinalization", "CommitProcessState", "CleanupGeneratedFromTask",
	"CommonTaskInitialization", "ExecuteServiceTask", "CommitProcessState"}

func mint(t *testing.T, codes Codes, now time.Time) string {
	t.Helper()
	tok, err := MintToken(codes, routeGUID, userActor(), primaryCommands, now)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

// sign builds a compact JWT from raw header and claims JSON, signed with HS256 under code.
func sign(header, claims, code string) string {
	in := base64.RawURLEncoding.EncodeToString([]byte(header)) + "." + base64.RawURLEncoding.EncodeToString([]byte(claims))
	return in + "." + base64.RawURLEncoding.EncodeToString(mac(code, []byte(in)))
}

func decodeClaims(t *testing.T, tok string) map[string]any {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(strings.Split(tok, ".")[1])
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestTokenRoundTrip(t *testing.T) {
	codes := StaticCodes(devCode)
	tok := mint(t, codes, t0)

	header, _ := base64.RawURLEncoding.DecodeString(strings.Split(tok, ".")[0])
	if string(header) != `{"alg":"HS256","typ":"JWT"}` {
		t.Errorf("header %s", header)
	}
	claims := decodeClaims(t, tok)
	want := map[string]any{
		"jti": routeGUID, "secret_id": "local-dev",
		"actor":    `{"userId":30001,"authenticationLevel":3,"nationalIdentityNumber":"01019050188","language":"nb"}`,
		"commands": []any{"CleanupGeneratedFromTask", "CommitProcessState", "CommonTaskFinalization", "CommonTaskInitialization", "ExecuteServiceTask"},
		"iat":      float64(t0.Unix()), "nbf": float64(t0.Unix()), "exp": float64(32472144000),
	}
	if b1, b2 := mustJSON(claims), mustJSON(want); b1 != b2 {
		t.Errorf("claims\n got %s\nwant %s", b1, b2)
	}

	for _, key := range []string{"CommitProcessState", "ExecuteServiceTask"} {
		got, err := ValidateToken(codes, tok, routeGUID, key, t0.Add(time.Hour))
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if got.InstanceGUID != routeGUID || *got.Actor.UserID != 30001 || got.Actor.Language != "nb" || len(got.Commands) != 5 {
			t.Errorf("claims %+v", got)
		}
	}
	// The route guid in upper case is the same instance.
	if _, err := ValidateToken(codes, tok, strings.ToUpper(routeGUID), "CommitProcessState", t0); err != nil {
		t.Errorf("upper-case route guid: %v", err)
	}
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func TestMintTokenRefuses(t *testing.T) {
	codes := StaticCodes(devCode)
	for name, call := range map[string]func() error{
		"not a guid":    func() error { _, err := MintToken(codes, "530001/x", userActor(), []string{"A"}, t0); return err },
		"no commands":   func() error { _, err := MintToken(codes, routeGUID, userActor(), nil, t0); return err },
		"empty command": func() error { _, err := MintToken(codes, routeGUID, userActor(), []string{""}, t0); return err },
		"oversized": func() error { // review PA-1: a token ValidateToken would refuse is not minted
			a := userActor()
			a.Language = strings.Repeat("<", 1300)
			_, err := MintToken(codes, routeGUID, a, []string{"A"}, t0)
			return err
		},
		"expired codes": func() error {
			_, err := MintToken(StaticCodes(AppCode{ID: "x", Code: devCode.Code, ExpiresAt: t0}), routeGUID, userActor(), []string{"A"}, t0)
			return err
		},
	} {
		if call() == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestValidateTokenRefuses(t *testing.T) {
	codes := StaticCodes(devCode)
	good := mint(t, codes, t0)
	parts := strings.Split(good, ".")
	claims := func(mut func(m map[string]any)) string {
		m := decodeClaims(t, good)
		mut(m)
		return mustJSON(m)
	}
	hs := `{"alg":"HS256","typ":"JWT"}`
	expiring := StaticCodes(AppCode{ID: "local-dev", Code: devCode.Code, ExpiresAt: t0.Add(time.Hour)})

	tests := []struct {
		name    string
		codes   Codes
		token   string
		guid    string
		command string
		now     time.Time
	}{
		{name: "wrong key", token: sign(hs, claims(func(map[string]any) {}), "another-code-of-enough-length")},
		{name: "same id, other code", codes: StaticCodes(AppCode{ID: "local-dev", Code: "a-different-code-0123456789", ExpiresAt: devCode.ExpiresAt}), token: good},
		{name: "unknown secret_id", token: sign(hs, claims(func(m map[string]any) { m["secret_id"] = "other" }), devCode.Code)},
		{name: "no secret_id", token: sign(hs, claims(func(m map[string]any) { delete(m, "secret_id") }), devCode.Code)},
		{name: "other instance", token: good, guid: otherGUID},
		{name: "route not a guid", token: good, guid: "530001"},
		{name: "jti missing", token: sign(hs, claims(func(m map[string]any) { delete(m, "jti") }), devCode.Code)},
		{name: "jti upper case", token: sign(hs, claims(func(m map[string]any) { m["jti"] = strings.ToUpper(routeGUID) }), devCode.Code)},
		{name: "command not in the claim", token: good, command: "ReleaseProcessingStatus"},
		{name: "command differs in case", token: good, command: "commitprocessstate"},
		{name: "no command", token: good, command: "-"},
		{name: "commands a string", token: sign(hs, claims(func(m map[string]any) { m["commands"] = "CommitProcessState" }), devCode.Code)},
		{name: "commands missing", token: sign(hs, claims(func(m map[string]any) { delete(m, "commands") }), devCode.Code)},
		{name: "expired token", token: sign(hs, claims(func(m map[string]any) { m["exp"] = t0.Add(-6 * time.Minute).Unix() }), devCode.Code)},
		{name: "no exp", token: sign(hs, claims(func(m map[string]any) { delete(m, "exp") }), devCode.Code)},
		{name: "exp a string", token: sign(hs, claims(func(m map[string]any) { m["exp"] = "32472144000" }), devCode.Code)},
		{name: "not yet valid", token: sign(hs, claims(func(m map[string]any) { m["nbf"] = t0.Add(6 * time.Minute).Unix() }), devCode.Code)},
		{name: "code expired more than 5 minutes ago, token exp in the future", codes: expiring, token: good, now: t0.Add(time.Hour + 6*time.Minute)},
		{name: "no actor (preview.15 actor_sha256)", token: sign(hs, claims(func(m map[string]any) { delete(m, "actor"); m["actor_sha256"] = "x" }), devCode.Code)},
		{name: "actor null", token: sign(hs, claims(func(m map[string]any) { m["actor"] = "null" }), devCode.Code)},
		{name: "actor not JSON", token: sign(hs, claims(func(m map[string]any) { m["actor"] = "{" }), devCode.Code)},
		{name: "actor an object, not a string", token: sign(hs, claims(func(m map[string]any) { m["actor"] = map[string]any{"language": "nb"} }), devCode.Code)},
		{name: "alg none", token: base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none"}`)) + "." + parts[1] + "."},
		{name: "alg HS512", token: sign(`{"alg":"HS512","typ":"JWT"}`, claims(func(map[string]any) {}), devCode.Code)},
		{name: "alg hs256", token: sign(`{"alg":"hs256"}`, claims(func(map[string]any) {}), devCode.Code)},
		{name: "alg RS256", token: sign(`{"alg":"RS256"}`, claims(func(map[string]any) {}), devCode.Code)},
		{name: "typ other", token: sign(`{"alg":"HS256","typ":"at+jwt"}`, claims(func(map[string]any) {}), devCode.Code)},
		{name: "crit", token: sign(`{"alg":"HS256","crit":["exp"]}`, claims(func(map[string]any) {}), devCode.Code)},
		{name: "header not an object", token: sign(`"HS256"`, claims(func(map[string]any) {}), devCode.Code)},
		{name: "tampered claims", token: parts[0] + "." + base64.RawURLEncoding.EncodeToString([]byte(claims(func(m map[string]any) { m["commands"] = []string{"ReleaseProcessingStatus"} }))) + "." + parts[2], command: "ReleaseProcessingStatus"},
		{name: "tampered signature", token: parts[0] + "." + parts[1] + "." + flip(parts[2])},
		{name: "signature truncated", token: parts[0] + "." + parts[1] + "." + parts[2][:20]},
		{name: "signature missing", token: parts[0] + "." + parts[1] + "."},
		{name: "two parts", token: parts[0] + "." + parts[1]},
		{name: "four parts", token: good + ".x"},
		{name: "truncated", token: good[:len(good)/2]},
		{name: "padded base64", token: parts[0] + "." + parts[1] + "." + base64.URLEncoding.EncodeToString(mac(devCode.Code, []byte(parts[0]+"."+parts[1])))},
		{name: "standard base64", token: parts[0] + "." + parts[1] + "." + strings.NewReplacer("-", "+", "_", "/").Replace(parts[2]) + "+"},
		{name: "empty", token: ""},
		{name: "oversized", token: parts[0] + "." + strings.Repeat("A", maxTokenSize) + "." + parts[2]},
		{name: "claims not JSON", token: sign(hs, "not json", devCode.Code)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			codes := cmp(tt.codes, codes)
			guid := cmp(tt.guid, routeGUID)
			command := cmp(tt.command, "CommitProcessState")
			if command == "-" {
				command = ""
			}
			now := tt.now
			if now.IsZero() {
				now = t0
			}
			_, err := ValidateToken(codes, tt.token, guid, command, now)
			if !errors.Is(err, ErrUnauthorized) {
				t.Fatalf("err = %v, want ErrUnauthorized", err)
			}
			if strings.Contains(err.Error(), devCode.Code) {
				t.Errorf("error leaks the code: %v", err)
			}
		})
	}
}

func cmp[T comparable](v, def T) T {
	var zero T
	if v == zero {
		return def
	}
	return v
}

// flip changes the first character of a base64url string to another valid one.
func flip(s string) string {
	if s[0] == 'A' {
		return "B" + s[1:]
	}
	return "A" + s[1:]
}

// TestTokenSkew: exp and nbf have 5 minutes of leeway, and a code is accepted until 5 minutes after it expired.
func TestTokenSkew(t *testing.T) {
	code := AppCode{ID: "c", Code: devCode.Code, ExpiresAt: t0.Add(time.Hour)}
	codes := StaticCodes(code)
	tok, err := MintToken(codes, routeGUID, userActor(), []string{"A"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if claims := decodeClaims(t, tok); claims["exp"] != float64(t0.Add(time.Hour).Unix()) {
		t.Fatalf("exp %v, want the code's expiry", claims["exp"])
	}
	tests := []struct {
		now  time.Time
		want bool
	}{
		{t0.Add(-5 * time.Minute), true},
		{t0.Add(-5*time.Minute - time.Second), false},
		{t0.Add(time.Hour + 5*time.Minute), true},
		{t0.Add(time.Hour + 5*time.Minute + time.Second), false},
	}
	for _, tt := range tests {
		_, err := ValidateToken(codes, tok, routeGUID, "A", tt.now)
		if (err == nil) != tt.want {
			t.Errorf("at %v: err = %v", tt.now.Sub(t0), err)
		}
	}
}

// TestCapturedTokens takes the header and claims of every callback token in the capture (signature redacted
// there) and signs them with the localtest code, as .NET did. preview.15 carries actor_sha256, which the
// source form refuses; with the source's actor claim added, every one validates for its own instance and
// commands, at the time it was issued.
func TestCapturedTokens(t *testing.T) {
	codes := StaticCodes(devCode)
	n := 0
	for _, e := range capturedLog(t) {
		if e.Proxy != "engine" || e.Method != "POST" || !strings.HasSuffix(e.URL, "/workflows") {
			continue
		}
		var body struct {
			Context struct {
				Actor         json.RawMessage `json:"actor"`
				InstanceGUID  string          `json:"instanceGuid"`
				CallbackToken string          `json:"callbackToken"`
			} `json:"context"`
		}
		if err := json.Unmarshal([]byte(e.ReqBody.Text), &body); err != nil {
			t.Fatal(err)
		}
		parts := strings.Split(body.Context.CallbackToken, ".")
		header, _ := base64.RawURLEncoding.DecodeString(parts[0])
		claimsJSON, _ := base64.RawURLEncoding.DecodeString(parts[1])
		var claims map[string]any
		if err := json.Unmarshal(claimsJSON, &claims); err != nil {
			t.Fatal(err)
		}
		at := time.Unix(int64(claims["iat"].(float64)), 0)
		var commands []string
		for _, c := range claims["commands"].([]any) {
			commands = append(commands, c.(string))
		}
		if _, err := ValidateToken(codes, sign(string(header), string(claimsJSON), devCode.Code), body.Context.InstanceGUID, commands[0], at); !errors.Is(err, ErrUnauthorized) {
			t.Errorf("seq %d: preview.15 token without actor accepted: %v", e.Seq, err)
		}
		claims["actor"] = string(body.Context.Actor)
		tok := sign(string(header), mustJSON(claims), devCode.Code)
		for _, c := range commands {
			got, err := ValidateToken(codes, tok, body.Context.InstanceGUID, c, at)
			if err != nil {
				t.Fatalf("seq %d %s: %v", e.Seq, c, err)
			}
			if *got.Actor.UserID != 30001 || got.Actor.NationalIdentityNumber == nil || !slices.Equal(got.Commands, commands) {
				t.Errorf("seq %d: %+v", e.Seq, got)
			}
		}
		if _, err := ValidateToken(codes, tok, body.Context.InstanceGUID, "MintMailbox", at); err == nil {
			t.Errorf("seq %d: a command outside the claim was accepted", e.Seq)
		}
		n++
	}
	if n < 10 {
		t.Fatalf("only %d captured tokens", n)
	}
}

func FuzzValidateToken(f *testing.F) {
	codes := StaticCodes(devCode)
	good, _ := MintToken(codes, routeGUID, userActor(), []string{"CommitProcessState"}, t0)
	f.Add(good, "CommitProcessState")
	f.Add(good[:len(good)-3], "CommitProcessState")
	f.Add("e30.e30.", "")
	f.Add("..", "x")
	f.Add(sign(`{"alg":"HS256"}`, `{"secret_id":"local-dev","exp":1e300,"nbf":-1e300,"jti":"`+routeGUID+`","commands":["A"],"actor":"{}"}`, devCode.Code), "A")
	f.Fuzz(func(t *testing.T, token, command string) {
		got, err := ValidateToken(codes, token, routeGUID, command, t0)
		if err != nil {
			if !errors.Is(err, ErrUnauthorized) {
				t.Fatalf("err %v is not ErrUnauthorized", err)
			}
			return
		}
		// Accepted only with a valid signature, for this instance and command.
		parts := strings.Split(token, ".")
		sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
		if string(sig) != string(mac(devCode.Code, []byte(parts[0]+"."+parts[1]))) ||
			got.InstanceGUID != routeGUID || !slices.Contains(got.Commands, command) {
			t.Fatalf("accepted %q: %+v", token, got)
		}
	})
}
