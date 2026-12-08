package instance

import (
	"encoding/json"
	"time"
)

// QueryResponse is Storage's answer to GET instances. Next is the full URL of the next page, empty on the last.
type QueryResponse struct {
	Extra     map[string]json.RawMessage `json:"-"`
	Self      string                     `json:"self,omitempty"`
	Next      string                     `json:"next,omitempty"`
	Instances []Instance                 `json:"instances,omitempty"`
	Count     int64                      `json:"count"`
}

type queryResponsePlain QueryResponse

// UnmarshalJSON implements json.Unmarshaler.
func (q *QueryResponse) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*queryResponsePlain)(q), &q.Extra)
}

// MarshalJSON implements json.Marshaler.
func (q QueryResponse) MarshalJSON() ([]byte, error) {
	return marshalExtra(queryResponsePlain(q), q.Extra)
}

// ProcessStateUpdate is the body of PUT instances/{id}/process/instanceandevents: the new state and the
// events that describe the transition.
type ProcessStateUpdate struct {
	Extra  map[string]json.RawMessage `json:"-"`
	State  *ProcessState              `json:"state"`
	Events []InstanceEvent            `json:"events,omitempty"`
}

type processStateUpdatePlain ProcessStateUpdate

// UnmarshalJSON implements json.Unmarshaler.
func (p *ProcessStateUpdate) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*processStateUpdatePlain)(p), &p.Extra)
}

// MarshalJSON implements json.Marshaler.
func (p ProcessStateUpdate) MarshalJSON() ([]byte, error) {
	return marshalExtra(processStateUpdatePlain(p), p.Extra)
}

// InstanceEvent is an entry in an instance's event log, such as process_StartEvent or process_StartTask.
type InstanceEvent struct {
	Extra                map[string]json.RawMessage `json:"-"`
	Created              *time.Time                 `json:"created,omitempty"`
	User                 *PlatformUser              `json:"user,omitempty"`
	RelatedUser          *PlatformUser              `json:"relatedUser,omitempty"`
	ProcessInfo          *ProcessState              `json:"processInfo,omitempty"`
	ID                   string                     `json:"id,omitempty"`
	InstanceID           string                     `json:"instanceId,omitempty"`
	DataID               string                     `json:"dataId,omitempty"`
	EventType            string                     `json:"eventType,omitempty"`
	InstanceOwnerPartyID string                     `json:"instanceOwnerPartyId,omitempty"`
	AdditionalInfo       string                     `json:"additionalInfo,omitempty"`
}

type instanceEventPlain InstanceEvent

// UnmarshalJSON implements json.Unmarshaler.
func (e *InstanceEvent) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*instanceEventPlain)(e), &e.Extra)
}

// MarshalJSON implements json.Marshaler.
func (e InstanceEvent) MarshalJSON() ([]byte, error) {
	return marshalExtra(instanceEventPlain(e), e.Extra)
}

// PlatformUser is who performed an event: an end user, a service owner or a system user.
type PlatformUser struct {
	Extra                  map[string]json.RawMessage `json:"-"`
	UserID                 *int                       `json:"userId,omitempty"`
	EndUserSystemID        *int                       `json:"endUserSystemId,omitempty"`
	OrgID                  string                     `json:"orgId,omitempty"`
	NationalIdentityNumber string                     `json:"nationalIdentityNumber,omitempty"`
	SystemUserID           string                     `json:"systemUserId,omitempty"`
	SystemUserOwnerOrgNo   string                     `json:"systemUserOwnerOrgNo,omitempty"`
	SystemUserName         string                     `json:"systemUserName,omitempty"`
	AuthenticationLevel    int                        `json:"authenticationLevel"`
}

type platformUserPlain PlatformUser

// UnmarshalJSON implements json.Unmarshaler.
func (u *PlatformUser) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*platformUserPlain)(u), &u.Extra)
}

// MarshalJSON implements json.Marshaler.
func (u PlatformUser) MarshalJSON() ([]byte, error) {
	return marshalExtra(platformUserPlain(u), u.Extra)
}

// DataValues is the body of PUT instances/{id}/datavalues: values the app wants searchable and shown in
// the inbox. An empty value removes the key.
type DataValues struct {
	Values map[string]string `json:"values"`
}

// PresentationTexts is the body of PUT instances/{id}/presentationtexts: the texts shown in the inbox. An
// empty value removes the key.
type PresentationTexts struct {
	Texts map[string]string `json:"texts"`
}
