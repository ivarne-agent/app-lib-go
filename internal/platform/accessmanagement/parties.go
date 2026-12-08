// Package accessmanagement is the client of Altinn Access Management's authorized parties list and the pure logic the
// app builds on it: which parties the user can act for, which of them may instantiate this app, and whether a
// selected party may be used.
//
// Sources: Altinn.App.Core Infrastructure/Clients/Authorization/AuthorizationClient.cs (GetPartyList,
// ValidateSelectedParty), Internal/AccessManagement/Helpers/AuthorizedPartyMapper.cs, Helpers/PartyListHelper.cs,
// Helpers/InstantiationHelper.cs, Features/Auth/Authenticated.cs (User.LoadDetails, Details).
package accessmanagement

import (
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/internal/platform/register"
)

// AuthorizedParty is one entry of the Access Management answer {"data":[...]}
// (Altinn.App.Core Internal/AccessManagement/Models/AuthorizedParty.cs).
type AuthorizedParty struct {
	PartyUUID                        *string              `json:"partyUuid"`
	PartyID                          int                  `json:"partyId"`
	Name                             *string              `json:"name"`
	OrganizationNumber               *string              `json:"organizationNumber"`
	PersonID                         *string              `json:"personId"`
	Type                             *string              `json:"type"`
	UnitType                         *string              `json:"unitType"`
	IsDeleted                        bool                 `json:"isDeleted"`
	OnlyHierarchyElementWithNoAccess bool                 `json:"onlyHierarchyElementWithNoAccess"`
	AuthorizedAccessPackages         []string             `json:"authorizedAccessPackages"`
	AuthorizedResources              []string             `json:"authorizedResources"`
	AuthorizedRoles                  []string             `json:"authorizedRoles"`
	AuthorizedInstances              []AuthorizedInstance `json:"authorizedInstances"`
	Subunits                         []AuthorizedParty    `json:"subunits"`
}

// AuthorizedInstance is a delegation of a single instance.
type AuthorizedInstance struct {
	ResourceID *string `json:"resourceId"`
	InstanceID *string `json:"instanceId"`
}

// ToParties is AuthorizedPartyMapper.ToParties. A party of an unknown type ("Person", "Organization" and
// "SelfIdentified" are known) is dropped, and so is one the user cannot act for and that has no subunits to show.
// A party the user can only reach through delegated single instances (no roles, access packages or resources)
// cannot be acted for either: it stays only as a hierarchy element when it has subunits.
func ToParties(in []AuthorizedParty) []register.Party {
	var out []register.Party
	for _, ap := range in {
		if p, ok := toParty(ap); ok {
			out = append(out, p)
		}
	}
	return out
}

func toParty(ap AuthorizedParty) (register.Party, bool) {
	var typ register.PartyType
	switch deref(ap.Type) {
	case "Person":
		typ = register.PartyTypePerson
	case "Organization":
		typ = register.PartyTypeOrganisation
	case "SelfIdentified":
		typ = register.PartyTypeSelfIdentified
	default:
		return register.Party{}, false
	}
	subunits := ToParties(ap.Subunits)
	canActFor := !ap.OnlyHierarchyElementWithNoAccess && !hasOnlyInstanceAccess(ap)
	if !canActFor && len(subunits) == 0 {
		return register.Party{}, false
	}
	p := register.Party{
		PartyID:                          ap.PartyID,
		PartyUUID:                        ap.PartyUUID,
		PartyTypeName:                    typ,
		Name:                             deref(ap.Name),
		OrgNumber:                        ap.OrganizationNumber,
		SSN:                              ap.PersonID,
		UnitType:                         ap.UnitType,
		IsDeleted:                        ap.IsDeleted,
		OnlyHierarchyElementWithNoAccess: !canActFor,
	}
	if len(subunits) > 0 {
		p.ChildParties = subunits
	}
	return p, true
}

func hasOnlyInstanceAccess(ap AuthorizedParty) bool {
	return len(ap.AuthorizedInstances) > 0 && len(ap.AuthorizedRoles) == 0 &&
		len(ap.AuthorizedAccessPackages) == 0 && len(ap.AuthorizedResources) == 0
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ContainsPartyWithAccess is PartyListHelper.ContainsPartyWithAccess: whether the list, subunits included
// (breadth first), has the party with access of its own. A party that is only a parent of subunits
// (OnlyHierarchyElementWithNoAccess) does not count.
func ContainsPartyWithAccess(parties []register.Party, partyID int) bool {
	queue := append([]register.Party(nil), parties...)
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if p.PartyID == partyID && !p.OnlyHierarchyElementWithNoAccess {
			return true
		}
		queue = append(queue, p.ChildParties...)
	}
	return false
}

// FindParty is InstantiationHelper.GetPartyByPartyId: the party or one of its direct children with the id.
// Like .NET the last match wins.
func FindParty(parties []register.Party, partyID int) *register.Party {
	var found *register.Party
	for i := range parties {
		p := &parties[i]
		if p.PartyID == partyID {
			found = p
		} else {
			for j := range p.ChildParties {
				if p.ChildParties[j].PartyID == partyID {
					found = &p.ChildParties[j]
				}
			}
		}
	}
	return found
}

// PartyTypesAllowed is the partyTypesAllowed object of the application metadata.
type PartyTypesAllowed struct {
	BankruptcyEstate bool `json:"bankruptcyEstate"`
	Organisation     bool `json:"organisation"`
	Person           bool `json:"person"`
	SubUnit          bool `json:"subUnit"`
}

func (a *PartyTypesAllowed) none() bool {
	return !a.BankruptcyEstate && !a.Organisation && !a.Person && !a.SubUnit
}

// IsPartyAllowedToInstantiate is InstantiationHelper.IsPartyAllowedToInstantiate.
//
// A nil party is not allowed. When the app sets no party types at all (nil, or every flag false) every party is
// allowed. Otherwise a person (and a self-identified user) needs Person; an organisation is a sub unit when its unit
// type is BEDR or AAFY (needs SubUnit), a bankruptcy estate when it is KBO (needs BankruptcyEstate), any other
// organisation needs Organisation. A party type of any other kind is never allowed.
func IsPartyAllowedToInstantiate(p *register.Party, allowed *PartyTypesAllowed) bool {
	if p == nil {
		return false
	}
	if allowed == nil || allowed.none() {
		return true
	}
	unit := strings.TrimSpace(deref(p.UnitType))
	isSubUnit := p.UnitType != nil && (unit == "BEDR" || unit == "AAFY")
	isKbo := p.UnitType != nil && unit == "KBO"
	switch p.PartyTypeName {
	case register.PartyTypePerson, register.PartyTypeSelfIdentified:
		return allowed.Person
	case register.PartyTypeOrganisation:
		switch {
		case !isSubUnit && allowed.Organisation:
			return true
		case isSubUnit && allowed.SubUnit:
			return true
		case isKbo && allowed.BankruptcyEstate:
			return true
		}
	}
	return false
}

// FilterByAllowedPartyTypes is InstantiationHelper.FilterPartiesByAllowedPartyTypes: the parties that may
// instantiate, each with only its allowed child parties.
//
//   - a party that is allowed and has allowed children, or is allowed and has none: kept, children replaced by the
//     allowed ones (an empty list when none);
//   - a party that is not allowed but has allowed children: kept as a hierarchy element
//     (OnlyHierarchyElementWithNoAccess = true) with the allowed children;
//   - otherwise dropped.
//
// With nil allowed the result is empty (.NET returns an empty list when the metadata has no partyTypesAllowed).
//
// As in .NET the input is modified in place: the kept parties in parties have their ChildParties and
// OnlyHierarchyElementWithNoAccess changed, and the result is a copy of them. Parties that are dropped keep their
// original children. This is observable, because the .NET user details hand out the same objects both as "parties the
// user can represent" and as "parties allowed to instantiate".
func FilterByAllowedPartyTypes(parties []register.Party, allowed *PartyTypesAllowed) []register.Party {
	out := []register.Party{}
	if parties == nil || allowed == nil {
		return out
	}
	for i := range parties {
		p := &parties[i]
		canInstantiate := IsPartyAllowedToInstantiate(p, allowed)
		var allowedChildren []register.Party
		if p.ChildParties != nil {
			allowedChildren = []register.Party{}
			for _, c := range p.ChildParties {
				c := c
				if IsPartyAllowedToInstantiate(&c, allowed) {
					allowedChildren = append(allowedChildren, c)
				}
			}
		}
		childAllowed := len(allowedChildren) > 0
		switch {
		case canInstantiate && childAllowed:
			p.ChildParties = allowedChildren
		case !canInstantiate && childAllowed:
			p.ChildParties = allowedChildren
			p.OnlyHierarchyElementWithNoAccess = true
		case canInstantiate:
			p.ChildParties = []register.Party{}
		default:
			continue
		}
		out = append(out, *p)
	}
	return out
}

// ResolveSelectedPartyID is Authenticated.ResolveSelectedPartyId: the selected party from the values of the
// AltinnPartyId cookie. No cookie: the token's own party. Copies of the cookie that agree are one selection; copies
// that disagree, or a value that is not an integer, make the selection unusable (unusable = true) and the token's
// party is used.
func ResolveSelectedPartyID(cookieValues []string, tokenPartyID int) (id int, unusable bool) {
	if len(cookieValues) == 0 {
		return tokenPartyID, false
	}
	for _, v := range cookieValues[1:] {
		if v != cookieValues[0] {
			return tokenPartyID, true
		}
	}
	n, err := strconv.Atoi(cookieValues[0])
	if err != nil {
		return tokenPartyID, true
	}
	return n, false
}
