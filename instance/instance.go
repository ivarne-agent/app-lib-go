// Package instance holds the Altinn Storage model types that apps and their hooks see: Instance, DataElement,
// ProcessState and the types they contain. The field set and JSON names are those of Storage's own OpenAPI
// snapshot (altinn-storage test/UnitTest/OpenApi/OpenApiTests.VerifyFullSwagger.verified.json, Storage.Interface
// models) and were checked against responses from a running Storage.
//
// Conventions:
//   - Timestamps are *time.Time, nil when Storage omits them.
//   - Strings and optional values use omitempty, so a zero field is not sent. Booleans and numbers that .NET
//     always writes (Locked, IsRead, Size, the Is* flags) are always written: IsRead defaults to true in
//     the .NET model, so leaving a false out would change its meaning.
//   - Every struct keeps unknown JSON properties in Extra, see extra.go.
package instance

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Instance is a form instance in Storage.
type Instance struct {
	Extra map[string]json.RawMessage `json:"-"`
	// DueBefore is when the instance should be finished.
	DueBefore *time.Time `json:"dueBefore,omitempty"`
	// VisibleAfter is when the instance shows up for the owner. Storage sets it to the creation time if empty.
	VisibleAfter *time.Time      `json:"visibleAfter,omitempty"`
	Created      *time.Time      `json:"created,omitempty"`
	LastChanged  *time.Time      `json:"lastChanged,omitempty"`
	Process      *ProcessState   `json:"process,omitempty"`
	Status       *InstanceStatus `json:"status,omitempty"`
	SelfLinks    *ResourceLinks  `json:"selfLinks,omitempty"`
	// PresentationTexts and DataValues are keyed by name. Storage replaces them through its own endpoints; an
	// empty value removes the key.
	PresentationTexts     map[string]string      `json:"presentationTexts,omitempty"`
	DataValues            map[string]string      `json:"dataValues,omitempty"`
	ID                    string                 `json:"id,omitempty"`
	AppID                 string                 `json:"appId,omitempty"`
	Org                   string                 `json:"org,omitempty"`
	CreatedBy             string                 `json:"createdBy,omitempty"`
	LastChangedBy         string                 `json:"lastChangedBy,omitempty"`
	InstanceOwner         InstanceOwner          `json:"instanceOwner"`
	CompleteConfirmations []CompleteConfirmation `json:"completeConfirmations,omitempty"`
	Data                  []DataElement          `json:"data,omitempty"`
}

type instancePlain Instance

// UnmarshalJSON implements json.Unmarshaler.
func (i *Instance) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*instancePlain)(i), &i.Extra)
}

// MarshalJSON implements json.Marshaler.
func (i Instance) MarshalJSON() ([]byte, error) { return marshalExtra(instancePlain(i), i.Extra) }

// SplitID splits an instance id "{partyId}/{guid}" into its parts.
func SplitID(id string) (partyID int, guid string, err error) {
	p, g, ok := strings.Cut(id, "/")
	if !ok || g == "" {
		return 0, "", fmt.Errorf("instance id %q is not {partyId}/{guid}", id)
	}
	partyID, err = strconv.Atoi(p)
	if err != nil {
		return 0, "", fmt.Errorf("instance id %q: party id is not a number", id)
	}
	return partyID, g, nil
}

// GUID returns the guid part of the instance id, or "" if the id is malformed.
func (i *Instance) GUID() string {
	_, g, err := SplitID(i.ID)
	if err != nil {
		return ""
	}
	return g
}

// AppName returns the app part of AppID ("org/app"), or "" if AppID is malformed.
func (i *Instance) AppName() string {
	_, a, ok := strings.Cut(i.AppID, "/")
	if !ok {
		return ""
	}
	return a
}

// DataElementsOfType returns the data elements of a data type, in Storage's order.
func (i *Instance) DataElementsOfType(dataType string) []DataElement {
	var out []DataElement
	for _, d := range i.Data {
		if d.DataType == dataType {
			out = append(out, d)
		}
	}
	return out
}

// InstanceOwner identifies who owns an instance. Storage sets PartyID; the others are filled by the caller
// when known and are returned as sent.
type InstanceOwner struct {
	Extra              map[string]json.RawMessage `json:"-"`
	PartyID            string                     `json:"partyId,omitempty"`
	PersonNumber       string                     `json:"personNumber,omitempty"`
	OrganisationNumber string                     `json:"organisationNumber,omitempty"`
	Username           string                     `json:"username,omitempty"`
	ExternalIdentifier string                     `json:"externalIdentifier,omitempty"`
}

type instanceOwnerPlain InstanceOwner

// UnmarshalJSON implements json.Unmarshaler.
func (o *InstanceOwner) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*instanceOwnerPlain)(o), &o.Extra)
}

// MarshalJSON implements json.Marshaler.
func (o InstanceOwner) MarshalJSON() ([]byte, error) {
	return marshalExtra(instanceOwnerPlain(o), o.Extra)
}

// ProcessStatus is ProcessState.Status.
type ProcessStatus string

// Values of ProcessStatus.
const (
	ProcessStatusIdle       ProcessStatus = "idle"
	ProcessStatusProcessing ProcessStatus = "processing"
)

// ProcessState is where an instance is in its process. Started and StartEvent are set once the process has
// started; CurrentTask while a task is active; Ended and EndEvent when it is over.
type ProcessState struct {
	Extra       map[string]json.RawMessage `json:"-"`
	Started     *time.Time                 `json:"started,omitempty"`
	CurrentTask *ProcessElementInfo        `json:"currentTask,omitempty"`
	Ended       *time.Time                 `json:"ended,omitempty"`
	Status      ProcessStatus              `json:"status,omitempty"`
	StartEvent  string                     `json:"startEvent,omitempty"`
	EndEvent    string                     `json:"endEvent,omitempty"`
}

type processStatePlain ProcessState

// UnmarshalJSON implements json.Unmarshaler.
func (p *ProcessState) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*processStatePlain)(p), &p.Extra)
}

// MarshalJSON implements json.Marshaler.
func (p ProcessState) MarshalJSON() ([]byte, error) {
	return marshalExtra(processStatePlain(p), p.Extra)
}

// ProcessElementInfo describes the current task: ElementID is its id in process.bpmn ("Task_1"), AltinnTaskType
// its altinn:taskType ("data", "confirmation", "signing", ...), Flow how many tasks the instance has been in
// (the first task is flow 2 in apps: the start event is flow 1) and FlowType "CompleteCurrentMoveToNext" or
// "AbandonCurrentMoveToNext".
type ProcessElementInfo struct {
	Extra          map[string]json.RawMessage `json:"-"`
	Flow           *int                       `json:"flow,omitempty"`
	Started        *time.Time                 `json:"started,omitempty"`
	Ended          *time.Time                 `json:"ended,omitempty"`
	Validated      *ValidationStatus          `json:"validated,omitempty"`
	ElementID      string                     `json:"elementId,omitempty"`
	Name           string                     `json:"name,omitempty"`
	AltinnTaskType string                     `json:"altinnTaskType,omitempty"`
	FlowType       string                     `json:"flowType,omitempty"`
}

type processElementInfoPlain ProcessElementInfo

// UnmarshalJSON implements json.Unmarshaler.
func (p *ProcessElementInfo) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*processElementInfoPlain)(p), &p.Extra)
}

// MarshalJSON implements json.Marshaler.
func (p ProcessElementInfo) MarshalJSON() ([]byte, error) {
	return marshalExtra(processElementInfoPlain(p), p.Extra)
}

// ValidationStatus is the result of the last task validation Storage was told about.
type ValidationStatus struct {
	Extra           map[string]json.RawMessage `json:"-"`
	Timestamp       *time.Time                 `json:"timestamp,omitempty"`
	CanCompleteTask bool                       `json:"canCompleteTask"`
}

type validationStatusPlain ValidationStatus

// UnmarshalJSON implements json.Unmarshaler.
func (v *ValidationStatus) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*validationStatusPlain)(v), &v.Extra)
}

// MarshalJSON implements json.Marshaler.
func (v ValidationStatus) MarshalJSON() ([]byte, error) {
	return marshalExtra(validationStatusPlain(v), v.Extra)
}

// ReadStatus is InstanceStatus.ReadStatus.
type ReadStatus string

// Values of ReadStatus.
const (
	ReadStatusUnread                 ReadStatus = "Unread"
	ReadStatusRead                   ReadStatus = "Read"
	ReadStatusUpdatedSinceLastReview ReadStatus = "UpdatedSinceLastReview"
)

// InstanceStatus is the archive, delete and read state of an instance.
type InstanceStatus struct {
	Extra         map[string]json.RawMessage `json:"-"`
	Archived      *time.Time                 `json:"archived,omitempty"`
	SoftDeleted   *time.Time                 `json:"softDeleted,omitempty"`
	HardDeleted   *time.Time                 `json:"hardDeleted,omitempty"`
	Substatus     *Substatus                 `json:"substatus,omitempty"`
	ReadStatus    ReadStatus                 `json:"readStatus,omitempty"`
	IsArchived    bool                       `json:"isArchived"`
	IsSoftDeleted bool                       `json:"isSoftDeleted"`
	IsHardDeleted bool                       `json:"isHardDeleted"`
}

type instanceStatusPlain InstanceStatus

// UnmarshalJSON implements json.Unmarshaler.
func (s *InstanceStatus) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*instanceStatusPlain)(s), &s.Extra)
}

// MarshalJSON implements json.Marshaler.
func (s InstanceStatus) MarshalJSON() ([]byte, error) {
	return marshalExtra(instanceStatusPlain(s), s.Extra)
}

// Substatus is the free-form status label an app sets on an instance (PUT instances/{id}/substatus).
type Substatus struct {
	Extra       map[string]json.RawMessage `json:"-"`
	Label       string                     `json:"label,omitempty"`
	Description string                     `json:"description,omitempty"`
}

type substatusPlain Substatus

// UnmarshalJSON implements json.Unmarshaler.
func (s *Substatus) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*substatusPlain)(s), &s.Extra)
}

// MarshalJSON implements json.Marshaler.
func (s Substatus) MarshalJSON() ([]byte, error) { return marshalExtra(substatusPlain(s), s.Extra) }

// CompleteConfirmation records that a stakeholder, usually the service owner, confirmed the instance.
type CompleteConfirmation struct {
	Extra         map[string]json.RawMessage `json:"-"`
	ConfirmedOn   time.Time                  `json:"confirmedOn"`
	StakeholderID string                     `json:"stakeholderId,omitempty"`
}

type completeConfirmationPlain CompleteConfirmation

// UnmarshalJSON implements json.Unmarshaler.
func (c *CompleteConfirmation) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*completeConfirmationPlain)(c), &c.Extra)
}

// MarshalJSON implements json.Marshaler.
func (c CompleteConfirmation) MarshalJSON() ([]byte, error) {
	return marshalExtra(completeConfirmationPlain(c), c.Extra)
}

// ResourceLinks are the URLs Storage gives for an instance or data element. Apps is the app's own API
// address and is set by the app, not Storage.
type ResourceLinks struct {
	Extra    map[string]json.RawMessage `json:"-"`
	Apps     string                     `json:"apps,omitempty"`
	Platform string                     `json:"platform,omitempty"`
}

type resourceLinksPlain ResourceLinks

// UnmarshalJSON implements json.Unmarshaler.
func (r *ResourceLinks) UnmarshalJSON(b []byte) error {
	return unmarshalExtra(b, (*resourceLinksPlain)(r), &r.Extra)
}

// MarshalJSON implements json.Marshaler.
func (r ResourceLinks) MarshalJSON() ([]byte, error) {
	return marshalExtra(resourceLinksPlain(r), r.Extra)
}
