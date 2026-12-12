package workflow

import (
	"errors"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/auth"
)

// Actor is who a workflow runs for: it rides in the callback token and stamps the events of the transition
// (Internal/WorkflowEngine/Models/AppCommand/Actor.cs:13-65).
type Actor struct {
	UserID                 *int    `json:"userId,omitempty"`
	OrgID                  *string `json:"orgId,omitempty"`
	AuthenticationLevel    *int    `json:"authenticationLevel,omitempty"`
	NationalIdentityNumber *string `json:"nationalIdentityNumber,omitempty"`
	SystemUserID           *string `json:"systemUserId,omitempty"`
	SystemUserOwnerOrgNo   *string `json:"systemUserOwnerOrgNo,omitempty"`
	SystemUserName         *string `json:"systemUserName,omitempty"`
	Language               string  `json:"language"`
}

// ErrActorForbidden is ActorFrom's refusal of an organisation that is not a service owner (.NET answers 403).
var ErrActorForbidden = errors.New(
	"workflow: an organization that is not a service owner cannot create instances or move the process")

// ActorFrom builds the actor of a request principal (ProcessNextRequestFactory.cs:631-667): a user, or a
// service owner (urn:altinn:org). An organisation token without urn:altinn:org is ErrActorForbidden. An empty
// language is "nb", .NET's fallback for anyone but a user; for a user the caller passes the profile language
// when the request has none.
//
// NationalIdentityNumber is not in the token: .NET reads it from the user's profile, and the caller sets it
// (it is the event user's nationalIdentityNumber). System users are not supported by internal/auth yet.
func ActorFrom(p *auth.Principal, language string) (Actor, error) {
	if language == "" {
		language = "nb"
	}
	if p == nil {
		return Actor{}, errors.New("workflow: no principal")
	}
	switch p.Kind {
	case auth.KindUser:
		return Actor{UserID: ptr(p.UserID), AuthenticationLevel: ptr(p.AuthLevel), Language: language}, nil
	case auth.KindServiceOwner:
		return Actor{OrgID: ptr(p.Org), AuthenticationLevel: ptr(p.AuthLevel), Language: language}, nil
	case auth.KindOrganisation:
		return Actor{}, ErrActorForbidden
	}
	return Actor{}, errors.New("workflow: unknown principal kind")
}

// PlatformUser is the user of the transition's instance events (ProcessEngine.cs:984-1021): a user with id and
// national identity number, else a system user, else the org.
func (a Actor) PlatformUser() instance.PlatformUser {
	var u instance.PlatformUser
	switch {
	case a.UserID != nil:
		u.UserID = ptr(*a.UserID)
		u.NationalIdentityNumber = deref(a.NationalIdentityNumber)
	case a.SystemUserID != nil:
		u.SystemUserID = *a.SystemUserID
		u.SystemUserOwnerOrgNo = deref(a.SystemUserOwnerOrgNo)
		u.SystemUserName = deref(a.SystemUserName)
	default:
		u.OrgID = deref(a.OrgID)
	}
	if a.AuthenticationLevel != nil {
		u.AuthenticationLevel = *a.AuthenticationLevel
	}
	return u
}

func ptr[T any](v T) *T { return &v }

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
