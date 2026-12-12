package workflow

import (
	"crypto/hmac"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"altinn.studio/app-lib-go/instance"
)

// maxSealedSize bounds a sealed state before it is parsed. The state carries the instance and all form data.
const maxSealedSize = 32 << 20

// ErrInvalidState is any failure of Open; the callback answers 422 "Invalid State".
var ErrInvalidState = errors.New("workflow: callback state could not be restored")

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
// (WorkflowStateSigner.cs:42-53). The state must have an instance with an id.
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
	return string(out), nil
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
