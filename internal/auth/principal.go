// Package auth validates the Altinn JWT that arrives in the runtime cookie or a bearer header and puts the
// authenticated principal in the request context.
//
// Mirrors JwtCookieHandler in altinn-auth (signature and expiry only, no issuer or audience check) and the claim
// handling in Altinn.App.Core/Features/Auth/Authenticated.cs, reduced to what the runtime reads.
package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Kind classifies the caller by claims, in the order Authenticated.cs checks them.
type Kind int

const (
	KindUnknown      Kind = iota
	KindUser              // urn:altinn:userid
	KindOrganisation      // urn:altinn:orgNumber
	KindServiceOwner      // urn:altinn:org
)

func (k Kind) String() string {
	switch k {
	case KindUser:
		return "user"
	case KindOrganisation:
		return "organisation"
	case KindServiceOwner:
		return "service-owner"
	default:
		return "unknown"
	}
}

// Principal is the authenticated caller.
type Principal struct {
	Kind      Kind
	UserID    int
	PartyID   int
	AuthLevel int
	Username  string
	// Org is the service owner short name, OrgNumber the organisation number.
	Org       string
	OrgNumber string
	// Token is the raw JWT, for calls made on the caller's behalf.
	Token string
	// FromCookie is true when the token came from a cookie. Only then is CSRF protection needed.
	FromCookie bool
}

// Claim names, from AltinnCoreClaimTypes.
const (
	claimUserID    = "urn:altinn:userid"
	claimUsername  = "urn:altinn:username"
	claimPartyID   = "urn:altinn:partyid"
	claimAuthLevel = "urn:altinn:authlevel"
	claimOrg       = "urn:altinn:org"
	claimOrgNumber = "urn:altinn:orgNumber"
)

func principalFromClaims(claims map[string]any, token string) (*Principal, error) {
	p := &Principal{Token: token}
	var err error
	if p.UserID, err = intClaim(claims, claimUserID); err != nil {
		return nil, err
	}
	if p.PartyID, err = intClaim(claims, claimPartyID); err != nil {
		return nil, err
	}
	if p.AuthLevel, err = intClaim(claims, claimAuthLevel); err != nil {
		return nil, err
	}
	p.Username = stringClaim(claims, claimUsername)
	p.Org = stringClaim(claims, claimOrg)
	p.OrgNumber = stringClaim(claims, claimOrgNumber)

	switch {
	case p.Org != "":
		p.Kind = KindServiceOwner
	case p.OrgNumber != "":
		p.Kind = KindOrganisation
	case p.UserID != 0:
		p.Kind = KindUser
	}
	return p, nil
}

// intClaim accepts a JSON number or a numeric string; Altinn tokens use strings. A missing claim is 0.
func intClaim(claims map[string]any, name string) (int, error) {
	switch v := claims[name].(type) {
	case nil:
		return 0, nil
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return 0, fmt.Errorf("claim %s is not a number", name)
		}
		return n, nil
	case float64:
		return int(v), nil
	case json.Number:
		n, err := v.Int64()
		return int(n), err
	default:
		return 0, fmt.Errorf("claim %s has unexpected type %T", name, v)
	}
}

func stringClaim(claims map[string]any, name string) string {
	s, _ := claims[name].(string)
	return s
}

type ctxKey struct{}

// NewContext returns ctx carrying p.
func NewContext(ctx context.Context, p *Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

// TokenFromContext is the user token of the request a Storage call acts for: the token of the principal in the
// context. The real Storage client and the fake in storagetest both use it, so a test fails where the real client
// would refuse the call.
func TokenFromContext(ctx context.Context) (string, bool) {
	if p, ok := FromContext(ctx); ok {
		return p.Token, true
	}
	return "", false
}

// FromContext returns the authenticated principal, if any.
func FromContext(ctx context.Context) (*Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(*Principal)
	return p, ok && p != nil
}
