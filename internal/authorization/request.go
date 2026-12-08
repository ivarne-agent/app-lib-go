package authorization

import (
	"errors"
	"strconv"
	"strings"
)

// Request is one question to the PDP: may the principal perform Action on the app, an instance owner party or an
// instance (DecisionHelper.CreateDecisionRequest(org, app, user, action, partyId, instanceGuid, taskId)).
type Request struct {
	// Org and App identify the app resource ("ttd", "my-app").
	Org, App string
	// Action is the XACML action id: read, write, instantiate, delete, complete, confirm, sign, reject, ...
	Action string
	// PartyID is the instance owner party. It is always sent, also when 0, as .NET does.
	PartyID int
	// InstanceGUID is the instance guid without the party prefix. Empty for actions on the party, such as instantiate.
	InstanceGUID string
	// Task is the current process task id. Empty when the check is not task specific (instance level policies,
	// instantiate, data type read/write actions).
	Task string
}

// BuildRequest builds the single decision request body for the claims of the caller.
func BuildRequest(claims []Claim, r Request) (RequestRoot, error) {
	if strings.TrimSpace(r.Action) == "" {
		return RequestRoot{}, errors.New("authorization: action is required")
	}
	return RequestRoot{Request: XacmlRequest{
		AccessSubject: []Category{{Attribute: SubjectAttributes(claims)}},
		Action:        []Category{actionCategory(r.Action, false)},
		Resource:      []Category{resourceCategory(r)},
	}}, nil
}

// resourceCategory is DecisionHelper.CreateResourceCategory: attributes whose value is blank are left out.
func resourceCategory(r Request) Category {
	var attrs []Attribute
	party := strconv.Itoa(r.PartyID)
	add := func(id, value string) {
		if strings.TrimSpace(value) != "" {
			attrs = append(attrs, attribute(id, value, defaultDataType, defaultIssuer, false))
		}
	}
	add(attrPartyID, party)
	if strings.TrimSpace(r.InstanceGUID) != "" {
		add(attrInstanceID, party+"/"+r.InstanceGUID)
	}
	add(attrOrg, r.Org)
	add(attrApp, r.App)
	add(attrTask, r.Task)
	return Category{Attribute: attrs}
}

// InstanceRef is what the multi decision request needs to know about an instance (the fields of
// Altinn.Platform.Storage.Interface.Models.Instance that MultiDecisionHelper reads).
type InstanceRef struct {
	// ID is the instance id, "{partyId}/{guid}", or only the guid.
	ID string
	// AppID is "{org}/{app}" (Instance.AppId).
	AppID string
	// OwnerPartyID is Instance.InstanceOwner.PartyId.
	OwnerPartyID string
	// Task is Process.CurrentTask.ElementId, empty when the process has no current task.
	Task string
	// EndEvent is Process.EndEvent, used in place of the task when the process has ended.
	EndEvent string
}

// BuildMultiRequest is MultiDecisionHelper.CreateMultiDecisionRequest: one subject (s1), one resource (r1) and one
// action category per action (a1..aN, includeInResult so the PDP echoes which actions were permitted), combined
// by one request reference per action.
func BuildMultiRequest(claims []Claim, inst InstanceRef, actions []string) (RequestRoot, error) {
	org, app, ok := strings.Cut(inst.AppID, "/")
	if !ok || org == "" || app == "" || strings.Contains(app, "/") {
		return RequestRoot{}, errors.New("authorization: instance app id must be {org}/{app}")
	}

	subject := Category{ID: str("s1"), Attribute: SubjectAttributes(claims)}

	var actionCats []Category
	var refs []RequestReference
	for i, a := range actions {
		id := "a" + strconv.Itoa(i+1)
		c := actionCategory(a, true)
		c.ID = str(id)
		actionCats = append(actionCats, c)
		refs = append(refs, RequestReference{ReferenceID: []string{"s1", id, "r1"}})
	}

	return RequestRoot{Request: XacmlRequest{
		AccessSubject: []Category{subject},
		Action:        actionCats,
		Resource:      []Category{multiResource(inst, org, app)},
		MultiRequests: &MultiRequests{RequestReference: refs},
	}}, nil
}

// multiResource is MultiDecisionHelper.CreateMultipleResourceCategory. The attribute order is task or end event,
// instance id (includeInResult), party id, org, app.
func multiResource(inst InstanceRef, org, app string) Category {
	var attrs []Attribute
	switch {
	case inst.Task != "":
		attrs = append(attrs, attribute(attrTask, inst.Task, defaultDataType, defaultIssuer, false))
	case inst.EndEvent != "":
		attrs = append(attrs, attribute(attrEndEvent, inst.EndEvent, defaultDataType, defaultIssuer, false))
	}

	guid := inst.ID
	instanceID := ""
	if i := strings.Index(inst.ID, "/"); i >= 0 {
		instanceID = inst.ID
		guid = strings.Split(inst.ID, "/")[1]
	}
	switch {
	case strings.TrimSpace(instanceID) != "":
		attrs = append(attrs, attribute(attrInstanceID, instanceID, defaultDataType, defaultIssuer, true))
	case guid != "":
		attrs = append(attrs, attribute(attrInstanceID, inst.OwnerPartyID+"/"+guid, defaultDataType, defaultIssuer, true))
	}

	attrs = append(attrs,
		attribute(attrPartyID, inst.OwnerPartyID, defaultDataType, defaultIssuer, false),
		attribute(attrOrg, org, defaultDataType, defaultIssuer, false),
		attribute(attrApp, app, defaultDataType, defaultIssuer, false),
	)
	return Category{ID: str("r1"), Attribute: attrs}
}
