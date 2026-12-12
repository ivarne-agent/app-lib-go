package workflow

import (
	"crypto/hmac"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"altinn.studio/app-lib-go/instance"
)

// maxSealedSize bounds a sealed state before it is parsed. The state carries the instance and all form data.
const maxSealedSize = 32 << 20

// MaxEscapedStateSize bounds a sealed state as it travels inside JSON: the enqueue request (the engine's Kestrel
// limit is 30,000,000 bytes) and the callback body, where the engine writes it as a JSON string once more
// (maxCallbackBody in internal/api is 33 MiB, Open takes 32 MiB). Escaping can make the state several times
// larger than its form data (a "<" becomes \u003c in the payload, \\u003c in the envelope and more in the
// callback), so Seal measures the envelope escaped as the engine escapes it and leaves 2 MB for the rest of the
// request.
const MaxEscapedStateSize = 28_000_000

// ErrInvalidState is any failure of Open; the callback answers 422 "Invalid State".
var ErrInvalidState = errors.New("workflow: callback state could not be restored")

// ErrStateTooLarge is returned by Seal for a state over MaxEscapedStateSize. It is permanent: the same state
// never fits.
var ErrStateTooLarge = errors.New("workflow: the callback state is too large")

// FormData is one form data element as the state carries it: the model as JSON.
type FormData struct {
	ID       string          `json:"id"`
	DataType string          `json:"dataType"`
	Data     json.RawMessage `json:"data"`
}

// State is what a callback works from (WorkflowCallbackState.cs): the instance as last saved, the Storage
// versions that fence the next save, and every form data element. Go writes the instance camelCase (D3).
type State struct {
	Instance            *instance.Instance `json:"instance"`
	InstanceVersion     int                `json:"instanceVersion"`
	ProcessStateVersion int                `json:"processStateVersion"`
	FormData            []FormData         `json:"formData"`
	// Mailboxes is .NET's service task mailbox bookkeeping; not used in M3, written as null.
	Mailboxes json.RawMessage `json:"mailboxes"`
}

// envelope is SignedWorkflowState: payload is the state's JSON, signature Base64(HMAC-SHA256(code, payload)).
type envelope struct {
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
	SecretID  string `json:"secretId"`
}

// Seal returns the envelope string {payload, signature, secretId}, signed with the signing code
// (WorkflowStateSigner.cs:42-53). The state must have an instance with an id. A state whose envelope, escaped as
// a JSON string, exceeds MaxEscapedStateSize is ErrStateTooLarge, so it is refused before it is enqueued rather
// than by the engine or by the callback route later.
func Seal(codes Codes, s State, now time.Time) (string, error) {
	if s.Instance == nil || s.Instance.ID == "" {
		return "", errors.New("workflow: state has no instance")
	}
	code, err := codes.Signing(now)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(s)
	if err != nil {
		return "", fmt.Errorf("workflow: encode state: %w", err)
	}
	out, err := json.Marshal(envelope{
		Payload:   string(payload),
		Signature: base64.StdEncoding.EncodeToString(mac(code.Code, payload)),
		SecretID:  code.ID,
	})
	if err != nil {
		return "", fmt.Errorf("workflow: encode state envelope: %w", err)
	}
	if n := escapedLen(out); n > MaxEscapedStateSize {
		return "", fmt.Errorf("%w: %d bytes escaped (%d form data elements), over the limit of %d", ErrStateTooLarge, n, len(s.FormData), MaxEscapedStateSize)
	}
	return string(out), nil
}

// escapedLen is the length of s written as the contents of a JSON string by System.Text.Json's default encoder,
// the strictest of the writers on the way: '"', '&', '\”, '+', '<', '>', '`', control characters and every
// UTF-16 unit outside ASCII become \uXXXX, and a backslash and the short-escaped controls take two bytes. Go's
// encoder never writes more.
func escapedLen(s []byte) int {
	n := 0
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			switch {
			case c == '\\', c == '\n', c == '\r', c == '\t', c == '\b', c == '\f':
				n += 2
			case c < 0x20 || c == 0x7f || strings.IndexByte(`"&'+<>`+"`", c) >= 0:
				n += 6
			default:
				n++
			}
			i++
			continue
		}
		r, size := utf8.DecodeRune(s[i:])
		if r >= 0x10000 {
			n += 12 // a surrogate pair
		} else {
			n += 6
		}
		i += size
	}
	return n
}

// Open verifies the envelope and checks that the state's instance is instanceID ("{party}/{guid}", compared
// ignoring case as .NET does): the code named by secretId must not have been expired for more than 5 minutes,
// the HMAC is compared in constant time before the payload is parsed. Any failure is ErrInvalidState.
func Open(codes Codes, sealed, instanceID string, now time.Time) (State, error) {
	s, err := open(codes, sealed, instanceID, now)
	if err != nil {
		return State{}, fmt.Errorf("%w: %s", ErrInvalidState, err)
	}
	return s, nil
}

func open(codes Codes, sealed, instanceID string, now time.Time) (State, error) {
	payload, err := verify(codes, sealed, now)
	if err != nil {
		return State{}, err
	}
	// Signed by us from here on.
	var s State
	if err := json.Unmarshal([]byte(payload), &s); err != nil {
		return State{}, errors.New("payload is not a state")
	}
	if s.Instance == nil || !strings.EqualFold(s.Instance.ID, instanceID) || instanceID == "" {
		return State{}, errors.New("state is for another instance")
	}
	return s, nil
}

// verify checks the envelope (WorkflowStateSigner.cs:65-117) and returns its payload.
func verify(codes Codes, sealed string, now time.Time) (string, error) {
	if sealed == "" || len(sealed) > maxSealedSize {
		return "", errors.New("missing or oversized state")
	}
	var env struct {
		Payload   *string `json:"payload"`
		Signature *string `json:"signature"`
		SecretID  *string `json:"secretId"`
	}
	if err := json.Unmarshal([]byte(sealed), &env); err != nil {
		return "", errors.New("envelope is not JSON")
	}
	if env.Payload == nil || env.Signature == nil || env.SecretID == nil {
		return "", errors.New("envelope is incomplete")
	}
	code, ok := codes.ByID(*env.SecretID, now)
	if !ok {
		return "", errors.New("unknown or expired secretId")
	}
	sig, err := base64.StdEncoding.Strict().DecodeString(*env.Signature)
	if err != nil || !hmac.Equal(sig, mac(code.Code, []byte(*env.Payload))) {
		return "", errors.New("bad signature")
	}
	return *env.Payload, nil
}
