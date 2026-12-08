package accessmanagement

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"

	"altinn.studio/app-lib-go/internal/platform/profile"
	"altinn.studio/app-lib-go/internal/platform/register"
)

func atoi(s string) (int, error) { return strconv.Atoi(s) }

// Details is Authenticated.User.Details: everything the app knows about a logged-in user's parties.
type Details struct {
	// UserParty is the user's own party (from the profile).
	UserParty register.Party
	// SelectedParty is the selected party, or UserParty as a stand-in when the selection was unusable.
	SelectedParty register.Party
	Profile       *profile.UserProfile
	// RepresentsSelf is true when the user selected their own party (or made no selection).
	RepresentsSelf bool
	// Parties are the parties the user can represent (after FilterByAllowedPartyTypes has been applied to them, as in .NET).
	Parties []register.Party
	// PartiesAllowedToInstantiate are the parties that may instantiate this app.
	PartiesAllowedToInstantiate []register.Party
	// CanRepresent is nil when the selection was not validated, false when it was unusable or the user may not act
	// for the selected party, and true otherwise.
	CanRepresent *bool
}

// CanRepresentParty is Details.CanRepresentParty: the user's own and the selected party always, otherwise any party
// with access in Parties (subunits included).
func (d *Details) CanRepresentParty(partyID int) bool {
	if partyID == d.UserParty.PartyID || partyID == d.SelectedParty.PartyID {
		return true
	}
	return ContainsPartyWithAccess(d.Parties, partyID)
}

// CanInstantiateAsParty is Details.CanInstantiateAsParty.
func (d *Details) CanInstantiateAsParty(partyID int) bool {
	return ContainsPartyWithAccess(d.PartiesAllowedToInstantiate, partyID)
}

// InstantiationValidation is the body of POST api/v1/parties/validateInstantiation (InstantiationValidationResult).
// ValidParties are to be masked with register.MaskParty before they are sent.
type InstantiationValidation struct {
	Valid        bool
	Message      string
	ValidParties []register.Party
}

// ValidateInstantiation is PartiesController.ValidateInstantiation for a logged-in user.
func (d *Details) ValidateInstantiation(partyID int) InstantiationValidation {
	switch {
	case !d.CanRepresentParty(partyID):
		return InstantiationValidation{Message: "The user does not represent the supplied party", ValidParties: d.PartiesAllowedToInstantiate}
	case !d.CanInstantiateAsParty(partyID):
		return InstantiationValidation{Message: "The supplied party is not allowed to instantiate the application", ValidParties: d.PartiesAllowedToInstantiate}
	default:
		return InstantiationValidation{Valid: true}
	}
}

// Deps are the clients LoadUserDetails calls.
type Deps struct {
	Profile  profile.Client
	Register register.Client
	Parties  Client
}

// UserInput is what LoadUserDetails needs to know about the request.
type UserInput struct {
	// Token is the user's JWT, used for all three platform calls.
	Token string
	// UserID and TokenPartyID are the token's urn:altinn:userid and urn:altinn:partyid.
	UserID, TokenPartyID int
	// SelectedPartyID and SelectionUnusable come from ResolveSelectedPartyID.
	SelectedPartyID   int
	SelectionUnusable bool
	// PartyTypesAllowed is the application metadata's partyTypesAllowed (nil when absent).
	PartyTypesAllowed *PartyTypesAllowed
}

// ErrNoUserDetails wraps failures to load the profile or its party (AuthenticationContextException in .NET).
var ErrNoUserDetails = errors.New("accessmanagement: cannot load user details")

// LoadUserDetails is Authenticated.User.LoadDetails(validateSelectedParty).
//
// It reads the profile (required, and it must hold the user's party), then in parallel the selected party (taken from
// the profile when it is the user's own, otherwise from the Register) and the authorized parties. A selected party
// the Register does not have makes the selection unusable (SelectedParty = UserParty, CanRepresent = false). An
// authorized party list that cannot be read leaves the list as just the user's party and the selection unvalidated.
func LoadUserDetails(ctx context.Context, d Deps, in UserInput, validateSelectedParty bool) (*Details, error) {
	prof, err := d.Profile.GetUserProfile(ctx, in.Token, in.UserID)
	if err != nil {
		return nil, fmt.Errorf("%w: profile of user %d: %w", ErrNoUserDetails, in.UserID, err)
	}
	if prof.Party == nil {
		return nil, fmt.Errorf("%w: profile of user %d has no party", ErrNoUserDetails, in.UserID)
	}

	var (
		wg           sync.WaitGroup
		selected     *register.Party
		selectedErr  error
		partyList    []register.Party
		partyListErr error
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		if in.SelectedPartyID == prof.PartyID {
			selected = prof.Party
			return
		}
		selected, selectedErr = d.Register.GetParty(ctx, in.Token, in.SelectedPartyID)
	}()
	go func() {
		defer wg.Done()
		partyList, partyListErr = d.Parties.GetAuthorizedParties(ctx, in.Token)
	}()
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if selectedErr != nil && !errors.Is(selectedErr, register.ErrPartyNotFound) {
		return nil, fmt.Errorf("%w: selected party %d: %w", ErrNoUserDetails, in.SelectedPartyID, selectedErr)
	}

	// A list that could not be read is .NET's null: nothing to validate against, and the list is only the user's party.
	listLoaded := partyListErr == nil
	parties := partyList
	if len(parties) == 0 {
		parties = []register.Party{*prof.Party}
	}

	selectionUnusable := in.SelectionUnusable || selected == nil
	if selected == nil {
		selected = prof.Party
	}
	representsSelf := !selectionUnusable && in.SelectedPartyID == prof.PartyID

	var canRepresent *bool
	switch {
	case selectionUnusable:
		canRepresent = boolPtr(false)
	case representsSelf:
		canRepresent = boolPtr(true)
	case validateSelectedParty && listLoaded:
		canRepresent = boolPtr(ContainsPartyWithAccess(partyList, in.SelectedPartyID))
	}

	allowed := FilterByAllowedPartyTypes(parties, in.PartyTypesAllowed)
	return &Details{
		UserParty:                   *prof.Party,
		SelectedParty:               *selected,
		Profile:                     prof,
		RepresentsSelf:              representsSelf,
		Parties:                     parties,
		PartiesAllowedToInstantiate: allowed,
		CanRepresent:                canRepresent,
	}, nil
}

func boolPtr(b bool) *bool { return &b }
