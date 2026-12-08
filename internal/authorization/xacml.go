// Package authorization builds XACML JSON decision requests, calls the platform policy decision point (PDP) and
// interprets its answer exactly as the .NET app library does.
//
// Sources of truth (Altinn/altinn-studio c2519eb667 and Altinn/altinn-auth, tag Altinn.Authorization.PEP-v5.0.0):
//   - Altinn.Common.PEP 5.0.0: Helpers/DecisionHelper.cs (single request, subject attributes, response validation),
//     Clients/AuthorizationApiClient.cs (the HTTP call)
//   - Altinn.App.Core: Helpers/MultiDecisionHelper.cs, Infrastructure/Clients/Authorization/AuthorizationClient.cs
//
// The request JSON must equal the .NET output byte for byte, see testdata/golden and docs/m1-authorization-notes.md.
package authorization

// The types below mirror Altinn.Authorization.ABAC.Xacml.JsonProfile. The .NET client serialises with
// System.Text.Json web defaults: camelCase names, nulls written, property order as declared in the C# classes.
// Hence no omitempty anywhere and pointers or nil slices where .NET has null.

// RequestRoot is XacmlJsonRequestRoot.
type RequestRoot struct {
	Request XacmlRequest `json:"request"`
}

// XacmlRequest is XacmlJsonRequest. Fields the app never sets stay nil and are written as null, like .NET.
type XacmlRequest struct {
	ReturnPolicyIdList  bool           `json:"returnPolicyIdList"`
	CombinedDecision    bool           `json:"combinedDecision"`
	XPathVersion        *string        `json:"xPathVersion"`
	Category            []Category     `json:"category"`
	Resource            []Category     `json:"resource"`
	Action              []Category     `json:"action"`
	AccessSubject       []Category     `json:"accessSubject"`
	RecipientSubject    []Category     `json:"recipientSubject"`
	IntermediarySubject []Category     `json:"intermediarySubject"`
	RequestingMachine   []Category     `json:"requestingMachine"`
	MultiRequests       *MultiRequests `json:"multiRequests"`
}

// Category is XacmlJsonCategory.
type Category struct {
	CategoryID *string     `json:"categoryId"`
	ID         *string     `json:"id"`
	Content    *string     `json:"content"`
	Attribute  []Attribute `json:"attribute"`
}

// Attribute is XacmlJsonAttribute. Value is a pointer because .NET can produce null (a malformed consumer claim).
type Attribute struct {
	AttributeID     string  `json:"attributeId"`
	Value           *string `json:"value"`
	Issuer          string  `json:"issuer"`
	DataType        string  `json:"dataType"`
	IncludeInResult bool    `json:"includeInResult"`
}

// MultiRequests is XacmlJsonMultiRequests.
type MultiRequests struct {
	RequestReference []RequestReference `json:"requestReference"`
}

// RequestReference is XacmlJsonRequestReference: the ids of the subject, action and resource categories to combine.
type RequestReference struct {
	ReferenceID []string `json:"referenceId"`
}

// Response is XacmlJsonResponse. Decoding is case-insensitive, so the PDP's camelCase and PascalCase both work.
type Response struct {
	Response []Result `json:"response"`
}

// Result is XacmlJsonResult, reduced to the fields the app reads.
type Result struct {
	Decision    string       `json:"decision"`
	Status      *Status      `json:"status"`
	Obligations []Obligation `json:"obligations"`
	Category    []Category   `json:"category"`
}

// Status is XacmlJsonStatus, reduced to the code.
type Status struct {
	StatusMessage string `json:"statusMessage"`
	StatusCode    *struct {
		Value string `json:"value"`
	} `json:"statusCode"`
}

// Obligation is XacmlJsonObligationOrAdvice.
type Obligation struct {
	ID                  string                `json:"id"`
	AttributeAssignment []AttributeAssignment `json:"attributeAssignment"`
}

// AttributeAssignment is XacmlJsonAttributeAssignment. The app matches obligations on Category, not on AttributeID.
type AttributeAssignment struct {
	AttributeID string `json:"attributeId"`
	Value       string `json:"value"`
	Category    string `json:"category"`
	DataType    string `json:"dataType"`
	Issuer      string `json:"issuer"`
}

// Attribute ids and values used by the app (Altinn.Common.PEP AltinnXacmlUrns, Altinn.App.Core AltinnUrns).
const (
	attrPartyID           = "urn:altinn:partyid"
	attrPartyUUID         = "urn:altinn:party:uuid"
	attrInstanceID        = "urn:altinn:instance-id"
	attrOrg               = "urn:altinn:org"
	attrApp               = "urn:altinn:app"
	attrTask              = "urn:altinn:task"
	attrEndEvent          = "urn:altinn:end-event"
	attrResource          = "urn:altinn:resource"
	attrScope             = "urn:scope"
	attrSessionID         = "urn:altinn:sessionid"
	attrSystemUserUUID    = "urn:altinn:systemuser:uuid"
	attrUserID            = "urn:altinn:userid"
	attrPersonUUID        = "urn:altinn:person:uuid"
	attrOrgNumberLegacy   = "urn:altinn:organizationnumber"
	attrOrgNumber         = "urn:altinn:organization:identifier-no"
	attrActionID          = "urn:oasis:names:tc:xacml:1.0:action:action-id"
	claimOrgNumberCamel   = "urn:altinn:orgNumber"
	claimAuthLevel        = "urn:altinn:authlevel"
	claimOrg              = "urn:altinn:org"
	defaultIssuer         = "Altinn"
	defaultDataType       = "string"
	localAuthority        = "LOCAL AUTHORITY"
	obligationMinLevel    = "urn:altinn:minimum-authenticationlevel"
	obligationMinLevelOrg = "urn:altinn:minimum-authenticationlevel-org"
	obligationMinLevelSys = "urn:altinn:minimum-authenticationlevel-systemuser"
	systemUserType        = "urn:altinn:systemuser"
	systemUserLevel       = 3
	decisionPermit        = "Permit"
	requiredLevelKey      = "RequiredAuthenticationLevel"
)

func str(s string) *string { return &s }

// attribute is DecisionHelper.CreateXacmlJsonAttribute.
func attribute(id, value, dataType, issuer string, includeInResult bool) Attribute {
	return Attribute{AttributeID: id, Value: str(value), Issuer: issuer, DataType: dataType, IncludeInResult: includeInResult}
}

// actionCategory is DecisionHelper.CreateActionCategory.
func actionCategory(action string, includeInResult bool) Category {
	return Category{Attribute: []Attribute{attribute(attrActionID, action, defaultDataType, defaultIssuer, includeInResult)}}
}
