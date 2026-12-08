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
//   - Every struct keeps the JSON properties it has no field for in Extra (tagged `json:",embed"`: encoding/json
//     reads unknown members into it and writes them back after the known ones, sorted by name). A newer Storage can
//     add properties; an app that reads an object, changes a field and sends it back must not drop them, and Storage
//     owns the schema. Extra values are raw JSON as received; a property that has a field never ends up in Extra.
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
	Extra map[string]json.RawMessage `json:",embed"`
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

// SplitAppID splits an app id "{org}/{app}" into its parts. ok is false unless both parts are non-empty and the id
// has exactly one slash.
func SplitAppID(appID string) (org, app string, ok bool) {
	org, app, ok = strings.Cut(appID, "/")
	if !ok || org == "" || app == "" || strings.Contains(app, "/") {
		return "", "", false
	}
	return org, app, true
}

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
	_, a, _ := SplitAppID(i.AppID)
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
	Extra              map[string]json.RawMessage `json:",embed"`
	PartyID            string                     `json:"partyId,omitempty"`
	PersonNumber       string                     `json:"personNumber,omitempty"`
	OrganisationNumber string                     `json:"organisationNumber,omitempty"`
	Username           string                     `json:"username,omitempty"`
	ExternalIdentifier string                     `json:"externalIdentifier,omitempty"`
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
	Extra       map[string]json.RawMessage `json:",embed"`
	Started     *time.Time                 `json:"started,omitempty"`
	CurrentTask *ProcessElementInfo        `json:"currentTask,omitempty"`
	Ended       *time.Time                 `json:"ended,omitempty"`
	Status      ProcessStatus              `json:"status,omitempty"`
	StartEvent  string                     `json:"startEvent,omitempty"`
	EndEvent    string                     `json:"endEvent,omitempty"`
}

// ProcessElementInfo describes the current task: ElementID is its id in process.bpmn ("Task_1"), AltinnTaskType
// its altinn:taskType ("data", "confirmation", "signing", ...), Flow how many tasks the instance has been in
// (the first task is flow 2 in apps: the start event is flow 1) and FlowType "CompleteCurrentMoveToNext" or
// "AbandonCurrentMoveToNext".
type ProcessElementInfo struct {
	Extra          map[string]json.RawMessage `json:",embed"`
	Flow           *int                       `json:"flow,omitempty"`
	Started        *time.Time                 `json:"started,omitempty"`
	Ended          *time.Time                 `json:"ended,omitempty"`
	Validated      *ValidationStatus          `json:"validated,omitempty"`
	ElementID      string                     `json:"elementId,omitempty"`
	Name           string                     `json:"name,omitempty"`
	AltinnTaskType string                     `json:"altinnTaskType,omitempty"`
	FlowType       string                     `json:"flowType,omitempty"`
}

// ValidationStatus is the result of the last task validation Storage was told about.
type ValidationStatus struct {
	Extra           map[string]json.RawMessage `json:",embed"`
	Timestamp       *time.Time                 `json:"timestamp,omitempty"`
	CanCompleteTask bool                       `json:"canCompleteTask"`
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
	Extra         map[string]json.RawMessage `json:",embed"`
	Archived      *time.Time                 `json:"archived,omitempty"`
	SoftDeleted   *time.Time                 `json:"softDeleted,omitempty"`
	HardDeleted   *time.Time                 `json:"hardDeleted,omitempty"`
	Substatus     *Substatus                 `json:"substatus,omitempty"`
	ReadStatus    ReadStatus                 `json:"readStatus,omitempty"`
	IsArchived    bool                       `json:"isArchived"`
	IsSoftDeleted bool                       `json:"isSoftDeleted"`
	IsHardDeleted bool                       `json:"isHardDeleted"`
}

// Substatus is the free-form status label an app sets on an instance (PUT instances/{id}/substatus).
type Substatus struct {
	Extra       map[string]json.RawMessage `json:",embed"`
	Label       string                     `json:"label,omitempty"`
	Description string                     `json:"description,omitempty"`
}

// CompleteConfirmation records that a stakeholder, usually the service owner, confirmed the instance.
type CompleteConfirmation struct {
	Extra         map[string]json.RawMessage `json:",embed"`
	ConfirmedOn   time.Time                  `json:"confirmedOn"`
	StakeholderID string                     `json:"stakeholderId,omitempty"`
}

// ResourceLinks are the URLs Storage gives for an instance or data element. Apps is the app's own API
// address and is set by the app, not Storage.
type ResourceLinks struct {
	Extra    map[string]json.RawMessage `json:",embed"`
	Apps     string                     `json:"apps,omitempty"`
	Platform string                     `json:"platform,omitempty"`
}
