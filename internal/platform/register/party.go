package register

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// PartyType is Altinn.Platform.Register.Enums.PartyType. The frontend reads it as a number
// (src/types/shared.ts PartyType: Person = 1, Organization = 2, SelfIdentified = 3).
type PartyType int

// Party types.
const (
	PartyTypeUnknown PartyType = iota
	PartyTypePerson
	PartyTypeOrganisation
	PartyTypeSelfIdentified
	PartyTypeSubUnit
	PartyTypeBankruptcyEstate
)

var partyTypeNames = map[string]PartyType{
	"person": PartyTypePerson, "organisation": PartyTypeOrganisation, "organization": PartyTypeOrganisation,
	"selfidentified": PartyTypeSelfIdentified, "subunit": PartyTypeSubUnit, "bankruptcyestate": PartyTypeBankruptcyEstate,
}

// UnmarshalJSON accepts the number or the name, as the .NET reader with JsonStringEnumConverter does.
func (t *PartyType) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		if n, err := strconv.Atoi(s); err == nil {
			*t = PartyType(n)
			return nil
		}
		v, ok := partyTypeNames[strings.ToLower(s)]
		if !ok {
			return fmt.Errorf("unknown party type %q", s)
		}
		*t = v
		return nil
	}
	var n int
	if err := json.Unmarshal(b, &n); err != nil {
		return err
	}
	*t = PartyType(n)
	return nil
}

// Party is Altinn.Platform.Register.Models.Party, as the Register returns it and as the frontend's IParty reads it.
// Nullable strings are written as null, like .NET does.
type Party struct {
	PartyID                          int           `json:"partyId"`
	PartyUUID                        *string       `json:"partyUuid"`
	PartyTypeName                    PartyType     `json:"partyTypeName"`
	OrgNumber                        *string       `json:"orgNumber"`
	SSN                              *string       `json:"ssn"`
	UnitType                         *string       `json:"unitType"`
	Name                             string        `json:"name"`
	IsDeleted                        bool          `json:"isDeleted"`
	OnlyHierarchyElementWithNoAccess bool          `json:"onlyHierarchyElementWithNoAccess"`
	Person                           *Person       `json:"person"`
	Organization                     *Organization `json:"organization"`
	ChildParties                     []Party       `json:"childParties"`
}

// Person is Altinn.Platform.Register.Models.Person (the fields the frontend declares).
type Person struct {
	SSN                string  `json:"ssn"`
	Name               string  `json:"name"`
	FirstName          *string `json:"firstName"`
	MiddleName         *string `json:"middleName"`
	LastName           string  `json:"lastName"`
	TelephoneNumber    *string `json:"telephoneNumber"`
	MobileNumber       *string `json:"mobileNumber"`
	MailingAddress     *string `json:"mailingAddress"`
	MailingPostalCode  *string `json:"mailingPostalCode"`
	MailingPostalCity  *string `json:"mailingPostalCity"`
	AddressMunicipalNo *string `json:"addressMunicipalNumber"`
	AddressMunicipalNm *string `json:"addressMunicipalName"`
	AddressStreetName  *string `json:"addressStreetName"`
	AddressHouseNumber *string `json:"addressHouseNumber"`
	AddressHouseLetter *string `json:"addressHouseLetter"`
	AddressPostalCode  *string `json:"addressPostalCode"`
	AddressCity        *string `json:"addressCity"`
	DateOfDeath        *string `json:"dateOfDeath"`
}

// Organization is Altinn.Platform.Register.Models.Organization.
type Organization struct {
	OrgNumber          string  `json:"orgNumber"`
	Name               string  `json:"name"`
	UnitType           *string `json:"unitType"`
	TelephoneNumber    *string `json:"telephoneNumber"`
	MobileNumber       *string `json:"mobileNumber"`
	FaxNumber          *string `json:"faxNumber"`
	EMailAddress       *string `json:"eMailAddress"`
	InternetAddress    *string `json:"internetAddress"`
	MailingAddress     *string `json:"mailingAddress"`
	MailingPostalCode  *string `json:"mailingPostalCode"`
	MailingPostalCity  *string `json:"mailingPostalCity"`
	BusinessAddress    *string `json:"businessAddress"`
	BusinessPostalCode *string `json:"businessPostalCode"`
	BusinessPostalCity *string `json:"businessPostalCity"`
	UnitStatus         *string `json:"unitStatus"`
}

// Lookup is Altinn.Platform.Register.Models.PartyLookup: exactly one of SSN or OrgNo should be set.
type Lookup struct {
	SSN   string
	OrgNo string
}

// MarshalJSON writes {"ssn":..,"orgNo":..} with null for the unset one, as System.Text.Json web defaults do.
func (l Lookup) MarshalJSON() ([]byte, error) {
	opt := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	return json.Marshal(struct {
		SSN   *string `json:"ssn"`
		OrgNo *string `json:"orgNo"`
	}{opt(l.SSN), opt(l.OrgNo)})
}
