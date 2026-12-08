package register

import (
	"strconv"
	"strings"
)

// Owner holds the instance owner identity fields that InstantiationHelper.PartyToInstanceOwner derives from a party.
// The instantiate handler copies them into the Storage instance owner.
type Owner struct {
	PartyID            string
	PersonNumber       string
	OrganisationNumber string
	Username           string
	ExternalIdentifier string
}

const (
	urnSelfIdentifiedEmail  = "urn:altinn:person:idporten-email"
	urnLegacySelfIdentified = "urn:altinn:person:legacy-selfidentified"
)

// OwnerOf is InstantiationHelper.PartyToInstanceOwner (the async overload that takes the authentication context).
//
// A party with an SSN is a person, one with an organisation number an organisation, a self-identified user is
// identified by name. externalIdentity is the user profile's ExternalIdentity of the logged-in user and is only used
// for a self-identified party; pass nil when unknown (not a user, no profile), then the identifier is derived from the
// name
// ("epost:x" gives urn:altinn:person:idporten-email:x, any other name urn:altinn:person:legacy-selfidentified:name).
// Any other party gets only its id (instanceOwnerPartyType "unknown").
func OwnerOf(p *Party, externalIdentity *string) Owner {
	o := Owner{PartyID: strconv.Itoa(p.PartyID)}
	switch {
	case deref(p.SSN) != "":
		o.PersonNumber = *p.SSN
	case deref(p.OrgNumber) != "":
		o.OrganisationNumber = *p.OrgNumber
	case p.PartyTypeName == PartyTypeSelfIdentified:
		o.Username = p.Name
		if externalIdentity != nil {
			o.ExternalIdentifier = *externalIdentity // may be "": .NET only derives when the profile gave null
		} else if p.Name != "" {
			if email, ok := strings.CutPrefix(p.Name, "epost:"); ok {
				o.ExternalIdentifier = urnSelfIdentifiedEmail + ":" + email
			} else {
				o.ExternalIdentifier = urnLegacySelfIdentified + ":" + p.Name
			}
		}
	}
	return o
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// MaskSSN is NationalIdentityNumberExtensions.Mask: the first six digits stay visible, the rest become '*'. Values
// of six characters or fewer are masked completely; null and empty stay as they are.
func MaskSSN(s string) string {
	const visible = 6
	switch {
	case s == "":
		return s
	case len(s) <= visible:
		return strings.Repeat("*", len(s))
	default:
		return s[:visible] + strings.Repeat("*", len(s)-visible)
	}
}

// MaskParty is PartySsnMasking.MaskParty: a copy of the party (children included) with every SSN masked. The
// frontend only ever gets masked parties from the parties endpoint.
func MaskParty(p Party) Party {
	if p.SSN != nil {
		m := MaskSSN(*p.SSN)
		p.SSN = &m
	}
	if p.Person != nil {
		person := *p.Person
		person.SSN = MaskSSN(person.SSN)
		p.Person = &person
	}
	if p.ChildParties != nil {
		children := make([]Party, len(p.ChildParties))
		for i, c := range p.ChildParties {
			children[i] = MaskParty(c)
		}
		p.ChildParties = children
	}
	return p
}
