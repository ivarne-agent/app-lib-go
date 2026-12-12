package workflow

import (
	"bufio"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
)

const instanceID = "530001/" + routeGUID

func testState() State {
	return State{
		Instance: &instance.Instance{ID: instanceID, AppID: "ttd/go-form-app", Org: "ttd",
			InstanceOwner: instance.InstanceOwner{PartyID: "530001"},
			Process:       &instance.ProcessState{CurrentTask: &instance.ProcessElementInfo{ElementID: "Task_1"}}},
		InstanceVersion:     9,
		ProcessStateVersion: 4,
		FormData:            []FormData{{ID: "2c8eaf96-1cac-499f-80a4-42bbba315ed4", DataType: "skjema", Data: json.RawMessage(`{"navn":"Kari <&>"}`)}},
	}
}

func TestStateRoundTrip(t *testing.T) {
	codes := StaticCodes(devCode)
	sealed, err := Seal(codes, testState(), t0)
	if err != nil {
		t.Fatal(err)
	}
	var env map[string]string
	if err := json.Unmarshal([]byte(sealed), &env); err != nil || len(env) != 3 || env["secretId"] != "local-dev" || len(env["signature"]) != 44 {
		t.Fatalf("envelope %v, %v", env, err)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal([]byte(env["payload"]), &payload); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"instance", "instanceVersion", "processStateVersion", "formData", "mailboxes"} {
		if _, ok := payload[k]; !ok {
			t.Errorf("payload has no %s", k)
		}
	}

	for _, id := range []string{instanceID, strings.ToUpper(instanceID)} {
		got, err := Open(codes, sealed, id, t0.Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		if got.Instance.ID != instanceID || got.InstanceVersion != 9 || got.ProcessStateVersion != 4 ||
			got.Instance.Process.CurrentTask.ElementID != "Task_1" || !sameValue(got.FormData[0].Data, `{"navn":"Kari <&>"}`) {
			t.Errorf("opened %+v", got)
		}
	}
}

func sameValue(a json.RawMessage, b string) bool {
	var x, y any
	return json.Unmarshal(a, &x) == nil && json.Unmarshal([]byte(b), &y) == nil && mustJSON(x) == mustJSON(y)
}

func TestSealRefuses(t *testing.T) {
	if _, err := Seal(StaticCodes(devCode), State{}, t0); err == nil {
		t.Error("state without instance sealed")
	}
	expired := StaticCodes(AppCode{ID: "x", Code: devCode.Code, ExpiresAt: t0})
	if _, err := Seal(expired, testState(), t0); err == nil {
		t.Error("sealed with an expired code")
	}
}

func TestOpenRefuses(t *testing.T) {
	codes := StaticCodes(devCode)
	sealed, err := Seal(codes, testState(), t0)
	if err != nil {
		t.Fatal(err)
	}
	var env envelope
	if err := json.Unmarshal([]byte(sealed), &env); err != nil {
		t.Fatal(err)
	}
	with := func(mut func(e *envelope)) string {
		e := env
		mut(&e)
		return mustJSON(e)
	}
	signed := func(payload string) string {
		return with(func(e *envelope) {
			e.Payload = payload
			e.Signature = base64.StdEncoding.EncodeToString(mac(devCode.Code, []byte(payload)))
		})
	}
	other := testState()
	other.Instance.ID = "530001/" + otherGUID
	otherPayload, _ := json.Marshal(other)
	expiring := StaticCodes(AppCode{ID: "local-dev", Code: devCode.Code, ExpiresAt: t0.Add(time.Hour)})

	tests := []struct {
		name   string
		codes  Codes
		sealed string
		id     string
		now    time.Time
	}{
		{name: "tampered payload", sealed: with(func(e *envelope) {
			e.Payload = strings.Replace(e.Payload, `"instanceVersion":9`, `"instanceVersion":10`, 1)
		})},
		{name: "tampered signature", sealed: with(func(e *envelope) { e.Signature = flip(e.Signature) })},
		{name: "signature not base64", sealed: with(func(e *envelope) { e.Signature = "!!" })},
		{name: "signature truncated", sealed: with(func(e *envelope) { e.Signature = e.Signature[:40] })},
		{name: "signature empty", sealed: with(func(e *envelope) { e.Signature = "" })},
		{name: "other code", codes: StaticCodes(AppCode{ID: "local-dev", Code: "a-different-code-0123456789", ExpiresAt: devCode.ExpiresAt})},
		{name: "unknown secretId", sealed: with(func(e *envelope) { e.SecretID = "other" })},
		{name: "code expired more than 5 minutes ago", codes: expiring, now: t0.Add(time.Hour + 6*time.Minute)},
		{name: "other instance in the route", id: "530001/" + otherGUID},
		{name: "other party in the route", id: "530002/" + routeGUID},
		{name: "empty route", id: "-"},
		{name: "signed state for another instance", sealed: signed(string(otherPayload))},
		{name: "signed state without instance", sealed: signed(`{"instanceVersion":1}`)},
		{name: "signed payload not JSON", sealed: signed(`{"instance":`)},
		{name: "envelope without signature", sealed: `{"payload":"{}","secretId":"local-dev"}`},
		{name: "envelope without secretId", sealed: `{"payload":"{}","signature":"x"}`},
		{name: "envelope not JSON", sealed: sealed[:len(sealed)/2]},
		{name: "envelope an array", sealed: `[]`},
		{name: "empty", sealed: "-"},
		{name: "oversized", sealed: strings.Repeat(" ", maxSealedSize+1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := cmp(tt.sealed, sealed)
			if s == "-" {
				s = ""
			}
			id := cmp(tt.id, instanceID)
			if id == "-" {
				id = ""
			}
			now := tt.now
			if now.IsZero() {
				now = t0
			}
			_, err := Open(cmp(tt.codes, codes), s, id, now)
			if !errors.Is(err, ErrInvalidState) {
				t.Fatalf("err = %v, want ErrInvalidState", err)
			}
			if strings.Contains(err.Error(), devCode.Code) {
				t.Errorf("error leaks the code: %v", err)
			}
		})
	}
}

// TestCapturedStatesVerify checks every sealed state the engine sent to the .NET app in the capture (their HMAC
// is not redacted there): Go's signature check accepts .NET's envelope byte for byte. Open still refuses them:
// .NET's instance is PascalCase with enums as numbers ("ReadStatus":2), which instance.Instance does not read
// (D3: the state is Go's own format).
func TestCapturedStatesVerify(t *testing.T) {
	codes := StaticCodes(devCode)
	n := 0
	for _, e := range capturedLog(t) {
		if !strings.Contains(e.URL, "/workflow-engine-callbacks/") || e.ReqBody.Text == "" {
			continue
		}
		var cb struct {
			State string `json:"state"`
		}
		if err := json.Unmarshal([]byte(e.ReqBody.Text), &cb); err != nil {
			t.Fatal(err)
		}
		payload, err := verify(codes, cb.State, t0)
		if err != nil {
			t.Fatalf("seq %d: %v", e.Seq, err)
		}
		var p struct {
			Instance struct {
				ID string `json:"Id"`
			} `json:"instance"`
			InstanceVersion int `json:"instanceVersion"`
		}
		// The route is /{org}/{app}/instances/{party}/{guid}/workflow-engine-callbacks/{key}.
		seg := strings.Split(e.URL, "/")
		if err := json.Unmarshal([]byte(payload), &p); err != nil || p.Instance.ID != seg[4]+"/"+seg[5] || p.InstanceVersion == 0 {
			t.Errorf("seq %d: payload %+v, %v", e.Seq, p, err)
		}
		if _, err := verify(StaticCodes(AppCode{ID: "local-dev", Code: "a-different-code-0123456789", ExpiresAt: devCode.ExpiresAt}), cb.State, t0); err == nil {
			t.Errorf("seq %d: verified with another code", e.Seq)
		}
		if _, err := Open(codes, cb.State, p.Instance.ID, t0); !errors.Is(err, ErrInvalidState) || !strings.Contains(err.Error(), "not a state") {
			t.Errorf("seq %d: Open = %v", e.Seq, err)
		}
		n++
	}
	if n < 100 {
		t.Fatalf("only %d captured states", n)
	}
}

func FuzzOpen(f *testing.F) {
	codes := StaticCodes(devCode)
	good, _ := Seal(codes, testState(), t0)
	f.Add(good)
	f.Add(good[:len(good)/2])
	f.Add(`{"payload":"{}","signature":"","secretId":"local-dev"}`)
	f.Add(`{"payload":null}`)
	f.Fuzz(func(t *testing.T, sealed string) {
		s, err := Open(codes, sealed, instanceID, t0)
		if err != nil {
			if !errors.Is(err, ErrInvalidState) {
				t.Fatalf("err %v is not ErrInvalidState", err)
			}
			return
		}
		var env envelope
		if json.Unmarshal([]byte(sealed), &env) != nil {
			t.Fatalf("accepted %q", sealed)
		}
		sig, _ := base64.StdEncoding.DecodeString(env.Signature)
		if string(sig) != string(mac(devCode.Code, []byte(env.Payload))) || !strings.EqualFold(s.Instance.ID, instanceID) {
			t.Fatalf("accepted %q", sealed)
		}
	})
}

// The captured .NET run (docs/m3-reference/raw).

type capturedEntry struct {
	Seq     int    `json:"seq"`
	Proxy   string `json:"proxy"`
	Method  string `json:"method"`
	URL     string `json:"url"`
	ReqBody struct {
		Text string `json:"text"`
	} `json:"reqBody"`
}

var (
	captureOnce sync.Once
	captureLog  []capturedEntry
	captureErr  error
)

func capturedLog(t *testing.T) []capturedEntry {
	t.Helper()
	captureOnce.Do(func() {
		f, err := os.Open("../../docs/m3-reference/raw/proxy-logs.jsonl.gz")
		if err != nil {
			captureErr = err
			return
		}
		defer f.Close()
		zr, err := gzip.NewReader(f)
		if err != nil {
			captureErr = err
			return
		}
		sc := bufio.NewScanner(zr)
		sc.Buffer(nil, 64<<20)
		for sc.Scan() {
			var e capturedEntry
			if captureErr = json.Unmarshal(sc.Bytes(), &e); captureErr != nil {
				return
			}
			captureLog = append(captureLog, e)
		}
		captureErr = sc.Err()
	})
	if captureErr != nil {
		t.Fatal(captureErr)
	}
	return captureLog
}

// PP-7: a state of "<" grows about ninefold on its way into a callback body, so 4.5 MB of form data sealed to
// 31.5 MB (accepted by Open) but arrived as a 40.5 MB callback body (413). Seal refuses it, and the escaped
// envelope of whatever it accepts stays under the callback route's 33 MiB and the engine's 30,000,000 bytes.
func TestSealRefusesStateTooLargeWhenEscaped(t *testing.T) {
	codes := StaticCodes(devCode)
	big := func(n int, c string) State {
		s := testState()
		s.FormData[0].Data = json.RawMessage(`{"navn":"` + strings.Repeat(c, n) + `"}`)
		return s
	}
	if _, err := Seal(codes, big(4_500_000, "<"), t0); !errors.Is(err, ErrStateTooLarge) {
		t.Errorf("4.5 MB of <: %v, want ErrStateTooLarge", err)
	}
	if _, err := Seal(codes, big(5_000_000, "ø"), t0); !errors.Is(err, ErrStateTooLarge) {
		t.Errorf("5M ø: %v, want ErrStateTooLarge", err)
	}
	for _, c := range []string{"<", "a", "ø", `\"`} {
		s := big(2_500_000/len(c), c)
		sealed, err := Seal(codes, s, t0)
		if err != nil {
			t.Fatalf("%q: %v", c, err)
		}
		body, _ := json.Marshal(map[string]string{"state": sealed})
		if n := escapedLen([]byte(sealed)); n > MaxEscapedStateSize || len(body) > n+20 || len(sealed) > maxSealedSize {
			t.Errorf("%q: escaped %d, Go body %d", c, n, len(body))
		}
		if _, err := Open(codes, sealed, instanceID, t0); err != nil {
			t.Errorf("%q: %v", c, err)
		}
	}
}

func TestEscapedLen(t *testing.T) {
	for in, want := range map[string]int{"a": 1, `"`: 6, `\`: 2, "\n": 2, "\x01": 6, "<": 6, "ø": 6, "😀": 12, "a+b": 8} {
		if got := escapedLen([]byte(in)); got != want {
			t.Errorf("escapedLen(%q) = %d, want %d", in, got, want)
		}
	}
}
