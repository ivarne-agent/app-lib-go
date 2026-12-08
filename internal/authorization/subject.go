package authorization

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Claim is one System.Security.Claims.Claim of the authenticated principal: what the .NET JWT handler produces from
// the token payload. The XACML subject is built from the ordered list of claims, and the order matters.
type Claim struct {
	Type   string
	Value  string
	Issuer string
}

// ClaimsFromToken decodes the payload of a JWT, without verifying it (the auth middleware already did), into the
// claims the .NET JwtSecurityTokenHandler would produce, in payload order:
//
//   - a string, number or boolean property is one claim (booleans as "true"/"false", numbers as written);
//   - an array property is one claim per element;
//   - an object property is one claim whose value is the object's JSON text;
//   - null properties give no claim;
//   - the issuer of every claim is the "iss" claim, or "LOCAL AUTHORITY" when the token has none.
//
// The .NET handler also maps a few short claim names to long URIs ("sub", "role", "email", ...). None of those are
// URNs or used by the request builder, so they are kept under their short names here.
func ClaimsFromToken(jwt string) ([]Claim, error) {
	parts := strings.Split(jwt, ".")
	if len(parts) < 2 {
		return nil, errors.New("token is not a JWT")
	}
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return nil, fmt.Errorf("decode token payload: %w", err)
	}
	return ClaimsFromPayload(payload)
}

// ClaimsFromPayload is ClaimsFromToken for an already decoded JSON payload.
func ClaimsFromPayload(payload []byte) ([]Claim, error) {
	type prop struct {
		name  string
		value json.RawMessage
	}
	dec := json.NewDecoder(bytes.NewReader(payload))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, errors.New("token payload is not a JSON object")
	}
	var props []prop
	issuer := localAuthority
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("token payload: %w", err)
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, fmt.Errorf("token payload: %w", err)
		}
		name := keyTok.(string)
		props = append(props, prop{name, raw})
		if name == "iss" {
			var s string
			if json.Unmarshal(raw, &s) == nil {
				issuer = s
			}
		}
	}

	var claims []Claim
	for _, p := range props {
		for _, v := range claimValues(p.value) {
			claims = append(claims, Claim{Type: p.name, Value: v, Issuer: issuer})
		}
	}
	return claims, nil
}

// claimValues returns the claim values one payload property gives.
func claimValues(raw json.RawMessage) []string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil
	}
	switch raw[0] {
	case '"':
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return nil
		}
		return []string{s}
	case '[':
		var items []json.RawMessage
		if json.Unmarshal(raw, &items) != nil {
			return nil
		}
		var out []string
		for _, it := range items {
			out = append(out, claimValues(it)...)
		}
		return out
	case 'n':
		return nil
	default: // number, boolean, object: the literal text, which for an object is its JSON
		var compact bytes.Buffer
		if json.Compact(&compact, raw) != nil {
			return nil
		}
		return []string{compact.String()}
	}
}

// ClaimValue returns the first claim of the given type, like ClaimsPrincipal.FindFirst(type)?.Value.
func ClaimValue(claims []Claim, claimType string) (string, bool) {
	for _, c := range claims {
		if c.Type == claimType {
			return c.Value, true
		}
	}
	return "", false
}

// SubjectAttributes is DecisionHelper.CreateSubjectAttributes: it maps the claims to XACML access-subject attributes.
//
// Claims of special types are held back and only one identity attribute is finally kept, in the priority person uuid,
// user id, party id, system user (which discards everything else), legacy organisation number (with the new format),
// organisation number. Every other claim whose type starts with "urn:" is passed through in claim order.
//
// Two quirks of the .NET code are reproduced on purpose: a "urn:altinn:resource" claim is stored in the party id
// slot, and the resource id slot is never filled, so it never contributes.
func SubjectAttributes(claims []Claim) []Attribute {
	var attrs []Attribute
	var userID, personUUID, partyID, legacyOrgNo, orgNo, systemUser *Attribute

	newAttr := func(id string, value *string, c Claim) *Attribute {
		return &Attribute{AttributeID: id, Value: value, Issuer: c.Issuer, DataType: defaultDataType}
	}
	hasSessionID := func() bool {
		for _, a := range attrs {
			if a.AttributeID == attrSessionID {
				return true
			}
		}
		return false
	}

	for _, c := range claims {
		switch {
		case c.Type == claimOrgNumberCamel:
			legacyOrgNo = newAttr(attrOrgNumberLegacy, str(c.Value), c)
			orgNo = newAttr(attrOrgNumber, str(c.Value), c)
		case c.Type == "consumer":
			orgNo = newAttr(attrOrgNumber, consumerOrgNumber(c.Value), c)
		case c.Type == "scope":
			attrs = append(attrs, *newAttr(attrScope, str(c.Value), c))
		case c.Type == "sid" || c.Type == "jti":
			if !hasSessionID() {
				attrs = append(attrs, *newAttr(attrSessionID, str(c.Value), c))
			}
		case c.Type == "authorization_details" && systemUserID(c.Value) != "":
			systemUser = newAttr(attrSystemUserUUID, str(systemUserID(c.Value)), c)
		case c.Type == attrUserID:
			userID = newAttr(attrUserID, str(c.Value), c)
		case c.Type == attrPersonUUID:
			personUUID = newAttr(attrPersonUUID, str(c.Value), c)
		case c.Type == attrPartyID:
			partyID = newAttr(attrPartyID, str(c.Value), c)
		case c.Type == attrResource:
			partyID = newAttr(attrResource, str(c.Value), c) // .NET quirk, see the doc comment
		case c.Type == attrOrgNumber:
			// The new format resets the legacy one so the two cannot disagree.
			orgNo = newAttr(attrOrgNumber, str(c.Value), c)
			legacyOrgNo = nil
		case strings.HasPrefix(c.Type, "urn:"):
			attrs = append(attrs, *newAttr(c.Type, str(c.Value), c))
		}
	}

	switch {
	case personUUID != nil:
		attrs = append(attrs, *personUUID)
	case userID != nil:
		attrs = append(attrs, *userID)
	case partyID != nil:
		attrs = append(attrs, *partyID)
	case systemUser != nil:
		// The PDP accepts nothing but the system user id for a system user.
		attrs = []Attribute{*systemUser}
	case legacyOrgNo != nil:
		attrs = append(attrs, *legacyOrgNo, *orgNo)
	case orgNo != nil:
		attrs = append(attrs, *orgNo)
	}
	return attrs
}

// systemUserID returns the first systemuser_id of an "authorization_details" claim of type urn:altinn:systemuser
// (DecisionHelper.IsSystemUserClaim), or "" when the claim is of another kind.
func systemUserID(value string) string {
	var d struct {
		Type         string   `json:"type"`
		SystemUserID []string `json:"systemuser_id"`
	}
	if json.Unmarshal([]byte(value), &d) != nil || d.Type != systemUserType || len(d.SystemUserID) == 0 {
		return ""
	}
	return d.SystemUserID[0]
}

// IsSystemUser reports whether any claim is a system user authorization_details claim.
func IsSystemUser(claims []Claim) bool {
	for _, c := range claims {
		if c.Type == "authorization_details" && systemUserID(c.Value) != "" {
			return true
		}
	}
	return false
}

// consumerOrgNumber is DecisionHelper.GetConsumerParty: the organisation number of a Maskinporten "consumer" claim
// {"authority":"iso6523-actorid-upis","ID":"0192:991825827"}, or nil (JSON null) when the claim has another shape.
func consumerOrgNumber(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	var c struct {
		ID        *string `json:"ID"`
		Authority *string `json:"authority"`
	}
	dec := json.NewDecoder(strings.NewReader(value))
	if err := dec.Decode(&c); err != nil || c.ID == nil || c.Authority == nil {
		return nil
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil
	}
	if *c.Authority != "iso6523-actorid-upis" || !strings.Contains(*c.ID, ":") {
		return nil
	}
	parts := strings.Split(*c.ID, ":")
	if len(parts) != 2 || strings.TrimSpace(parts[1]) == "" {
		return nil
	}
	return str(parts[1])
}
