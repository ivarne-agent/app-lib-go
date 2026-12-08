package api

import (
	"net/http"
	"strings"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/platform/register"
)

// The app answers with the instance in the shape the .NET app writes it (InstanceResponse, EnrichedInstanceResponse,
// docs/m1-reference/exchanges/04-06): every property present, null where Storage has no value, readStatus as a
// number, selfLinks.apps set by the app. The model in package instance omits empty properties because it is the
// Storage model, so the response has its own types here.

type wireOwner struct {
	PartyID            string     `json:"partyId"`
	PersonNumber       *string    `json:"personNumber"`
	OrganisationNumber *string    `json:"organisationNumber"`
	Username           *string    `json:"username"`
	ExternalIdentifier *string    `json:"externalIdentifier"`
	Party              *wireParty `json:"party,omitempty"`
}

// wireParty is PartyResponse: the party as the instance owner carries it. The SSN is not masked here.
type wireParty struct {
	PartyID       int     `json:"partyId"`
	PartyUUID     *string `json:"partyUuid"`
	PartyTypeName int     `json:"partyTypeName"`
	SSN           *string `json:"ssn"`
	OrgNumber     *string `json:"orgNumber"`
	UnitType      *string `json:"unitType"`
	Name          string  `json:"name"`
	IsDeleted     bool    `json:"isDeleted"`
}

func partyResponse(p *register.Party) *wireParty {
	if p == nil {
		return nil
	}
	return &wireParty{PartyID: p.PartyID, PartyUUID: p.PartyUUID, PartyTypeName: int(p.PartyTypeName), SSN: p.SSN,
		OrgNumber: p.OrgNumber, UnitType: p.UnitType, Name: p.Name, IsDeleted: p.IsDeleted}
}

type wireLinks struct {
	Apps     string `json:"apps,omitempty"`
	Platform string `json:"platform,omitempty"`
}

type wireStatus struct {
	IsArchived    bool                `json:"isArchived"`
	Archived      *time.Time          `json:"archived"`
	IsSoftDeleted bool                `json:"isSoftDeleted"`
	SoftDeleted   *time.Time          `json:"softDeleted"`
	IsHardDeleted bool                `json:"isHardDeleted"`
	HardDeleted   *time.Time          `json:"hardDeleted"`
	ReadStatus    int                 `json:"readStatus"`
	Substatus     *instance.Substatus `json:"substatus"`
}

type wireData struct {
	ID                  string                   `json:"id"`
	InstanceGUID        string                   `json:"instanceGuid"`
	DataType            string                   `json:"dataType"`
	Filename            *string                  `json:"filename"`
	ContentType         string                   `json:"contentType"`
	BlobStoragePath     string                   `json:"blobStoragePath"`
	SelfLinks           *wireLinks               `json:"selfLinks"`
	Size                int64                    `json:"size"`
	ContentHash         *string                  `json:"contentHash"`
	BlobVersionID       string                   `json:"blobVersionId"`
	Locked              bool                     `json:"locked"`
	Refs                []string                 `json:"refs"`
	IsRead              bool                     `json:"isRead"`
	Tags                []string                 `json:"tags"`
	UserDefinedMetadata []instance.KeyValueEntry `json:"userDefinedMetadata"`
	Metadata            []instance.KeyValueEntry `json:"metadata"`
	DeleteStatus        *instance.DeleteStatus   `json:"deleteStatus"`
	FileScanResult      instance.FileScanResult  `json:"fileScanResult"`
	References          []instance.Reference     `json:"references"`
	Created             *time.Time               `json:"created"`
	CreatedBy           string                   `json:"createdBy"`
	LastChanged         *time.Time               `json:"lastChanged"`
	LastChangedBy       string                   `json:"lastChangedBy"`
}

type wireTaskInfo struct {
	Actions        map[string]bool            `json:"actions,omitempty"`
	UserActions    []wireUserAction           `json:"userActions,omitempty"`
	Read           *bool                      `json:"read,omitempty"`
	Write          *bool                      `json:"write,omitempty"`
	ElementType    string                     `json:"elementType,omitempty"`
	Flow           *int                       `json:"flow"`
	Started        *time.Time                 `json:"started"`
	ElementID      string                     `json:"elementId"`
	Name           string                     `json:"name"`
	AltinnTaskType string                     `json:"altinnTaskType"`
	Ended          *time.Time                 `json:"ended"`
	Validated      *instance.ValidationStatus `json:"validated"`
	FlowType       string                     `json:"flowType"`
}

type wireUserAction struct {
	ID         string `json:"id"`
	Authorized bool   `json:"authorized"`
	Type       string `json:"type"`
}

// wireProcess is the process state without enrichment (POST and PATCH responses).
type wireProcess struct {
	Status      string        `json:"status"`
	Started     *time.Time    `json:"started"`
	StartEvent  string        `json:"startEvent"`
	CurrentTask *wireTaskInfo `json:"currentTask"`
	Ended       *time.Time    `json:"ended"`
	EndEvent    *string       `json:"endEvent"`
}

type wireProcessTask struct {
	AltinnTaskType string `json:"altinnTaskType"`
	ElementID      string `json:"elementId"`
	ElementType    string `json:"elementType"`
}

type wireWorkflow struct {
	Status string `json:"status"`
}

// wireEnrichedProcess is the process state of GET enriched. The order is the one of the capture.
type wireEnrichedProcess struct {
	CurrentTask  *wireTaskInfo     `json:"currentTask"`
	ProcessTasks []wireProcessTask `json:"processTasks"`
	Workflow     *wireWorkflow     `json:"workflow,omitempty"`
	Status       string            `json:"status"`
	Started      *time.Time        `json:"started"`
	StartEvent   string            `json:"startEvent"`
	Ended        *time.Time        `json:"ended"`
	EndEvent     *string           `json:"endEvent"`
}

type wireInstance struct {
	ID                    string                          `json:"id"`
	InstanceOwner         wireOwner                       `json:"instanceOwner"`
	AppID                 string                          `json:"appId"`
	Org                   string                          `json:"org"`
	SelfLinks             *wireLinks                      `json:"selfLinks"`
	DueBefore             *time.Time                      `json:"dueBefore"`
	VisibleAfter          *time.Time                      `json:"visibleAfter"`
	Process               any                             `json:"process"`
	Status                *wireStatus                     `json:"status"`
	CompleteConfirmations []instance.CompleteConfirmation `json:"completeConfirmations"`
	Data                  []wireData                      `json:"data"`
	PresentationTexts     map[string]string               `json:"presentationTexts"`
	DataValues            map[string]string               `json:"dataValues"`
	Created               *time.Time                      `json:"created"`
	CreatedBy             string                          `json:"createdBy"`
	LastChanged           *time.Time                      `json:"lastChanged"`
	LastChangedBy         string                          `json:"lastChangedBy"`
}

func optString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func readStatusNumber(r instance.ReadStatus) int {
	switch r {
	case instance.ReadStatusRead:
		return 1
	case instance.ReadStatusUpdatedSinceLastReview:
		return 2
	default:
		return 0
	}
}

func taskInfo(t *instance.ProcessElementInfo) *wireTaskInfo {
	if t == nil {
		return nil
	}
	return &wireTaskInfo{Flow: t.Flow, Started: t.Started, ElementID: t.ElementID, Name: t.Name,
		AltinnTaskType: t.AltinnTaskType, Ended: t.Ended, Validated: t.Validated, FlowType: t.FlowType}
}

func plainProcess(p *instance.ProcessState) *wireProcess {
	if p == nil {
		return nil
	}
	return &wireProcess{Status: string(p.Status), Started: p.Started, StartEvent: p.StartEvent,
		CurrentTask: taskInfo(p.CurrentTask), Ended: p.Ended, EndEvent: optString(p.EndEvent)}
}

// appBaseLink is SelfLinkHelper.SetInstanceAppSelfLinks: https and the request's host, the path up to /instances, then
// the instance id. The scheme is always https, as in .NET, whatever the front door used.
func appInstanceLink(r *http.Request, in *instance.Instance) string {
	link := "https://" + r.Host + r.URL.Path
	if i := strings.Index(strings.ToLower(link), "/instances"); i > 0 {
		link = link[:i] + "/instances"
	}
	link += "/" + in.ID
	if !strings.HasSuffix(strings.ToLower(link), strings.ToLower(in.ID)) {
		link += in.ID
	}
	return link
}

// instanceResponse converts a Storage instance. process is the already converted process state (plain or enriched).
func instanceResponse(r *http.Request, in *instance.Instance, process any, party *register.Party) wireInstance {
	apps := appInstanceLink(r, in)
	w := wireInstance{
		ID: in.ID, AppID: in.AppID, Org: in.Org, DueBefore: in.DueBefore, VisibleAfter: in.VisibleAfter,
		Process: process, CompleteConfirmations: in.CompleteConfirmations, PresentationTexts: in.PresentationTexts,
		DataValues: in.DataValues, Created: in.Created, CreatedBy: in.CreatedBy, LastChanged: in.LastChanged,
		LastChangedBy: in.LastChangedBy, Data: []wireData{},
		InstanceOwner: wireOwner{PartyID: in.InstanceOwner.PartyID, PersonNumber: optString(in.InstanceOwner.PersonNumber),
			OrganisationNumber: optString(in.InstanceOwner.OrganisationNumber), Username: optString(in.InstanceOwner.Username),
			ExternalIdentifier: optString(in.InstanceOwner.ExternalIdentifier), Party: partyResponse(party)},
		SelfLinks: &wireLinks{Apps: apps},
	}
	if in.SelfLinks != nil {
		w.SelfLinks.Platform = in.SelfLinks.Platform
	}
	st := in.Status
	if st == nil {
		st = &instance.InstanceStatus{}
	}
	w.Status = &wireStatus{IsArchived: st.IsArchived, Archived: st.Archived, IsSoftDeleted: st.IsSoftDeleted, SoftDeleted: st.SoftDeleted,
		IsHardDeleted: st.IsHardDeleted, HardDeleted: st.HardDeleted, ReadStatus: readStatusNumber(st.ReadStatus), Substatus: st.Substatus}
	for _, d := range in.Data {
		links := &wireLinks{Apps: apps + "/data/" + d.ID}
		if d.SelfLinks != nil {
			links.Platform = d.SelfLinks.Platform
		}
		tags, refs := d.Tags, d.References
		if tags == nil {
			tags = []string{}
		}
		if refs == nil {
			refs = []instance.Reference{}
		}
		w.Data = append(w.Data, wireData{ID: d.ID, InstanceGUID: d.InstanceGUID, DataType: d.DataType, Filename: optString(d.Filename),
			ContentType: d.ContentType, BlobStoragePath: d.BlobStoragePath, SelfLinks: links, Size: d.Size,
			ContentHash: optString(d.ContentHash), BlobVersionID: d.BlobVersionID, Locked: d.Locked, Refs: d.Refs, IsRead: d.IsRead,
			Tags: tags, UserDefinedMetadata: d.UserDefinedMetadata, Metadata: d.Metadata, DeleteStatus: d.DeleteStatus,
			FileScanResult: d.FileScanResult, References: refs, Created: d.Created, CreatedBy: d.CreatedBy,
			LastChanged: d.LastChanged, LastChangedBy: d.LastChangedBy})
	}
	return w
}
