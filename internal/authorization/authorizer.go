package authorization

import (
	"context"
	"errors"
	"fmt"

	"altinn.studio/app-lib-go/internal/auth"
)

// Authorizer is what the HTTP handlers code against.
type Authorizer interface {
	// Authorize asks whether p may perform req.Action (AuthorizationClient.AuthorizeAction plus the detail of
	// ValidatePdpDecisionDetailed). A PDP failure returns a denied Decision and an error wrapping ErrPDPUnavailable;
	// .NET answers 403 for that.
	Authorize(ctx context.Context, p *auth.Principal, req Request) (Decision, error)

	// AuthorizeActions asks for all actions at once (AuthorizationClient.AuthorizeActions, used to compute the
	// task's actions, read and write for the process state). The map has an entry for every requested action.
	// On a PDP failure all are false and the error wraps ErrPDPUnavailable (.NET returns an empty map there, which
	// makes its caller fail with KeyNotFoundException, i.e. a 500).
	AuthorizeActions(ctx context.Context, p *auth.Principal, inst InstanceRef, actions []string) (map[string]bool, error)
}

// Decider is the part of Client the Service needs; tests can replace it.
type Decider interface {
	Decide(ctx context.Context, req RequestRoot) ([]Result, error)
}

// Service is the Authorizer backed by a PDP.
type Service struct {
	pdp Decider
}

// NewService returns an Authorizer that asks pdp.
func NewService(pdp Decider) *Service { return &Service{pdp: pdp} }

var _ Authorizer = (*Service)(nil)

func claimsOf(p *auth.Principal) ([]Claim, error) {
	if p == nil || p.Token == "" {
		return nil, errors.New("authorization: no authenticated principal with a token")
	}
	claims, err := ClaimsFromToken(p.Token)
	if err != nil {
		return nil, fmt.Errorf("authorization: read claims: %w", err)
	}
	return claims, nil
}

// Authorize implements Authorizer.
func (s *Service) Authorize(ctx context.Context, p *auth.Principal, req Request) (Decision, error) {
	claims, err := claimsOf(p)
	if err != nil {
		return Decision{}, err
	}
	root, err := BuildRequest(claims, req)
	if err != nil {
		return Decision{}, err
	}
	results, err := s.pdp.Decide(ctx, root)
	if err != nil {
		return Decision{}, err
	}
	return Evaluate(results, claims), nil
}

// AuthorizeActions implements Authorizer.
func (s *Service) AuthorizeActions(ctx context.Context, p *auth.Principal, inst InstanceRef, actions []string) (map[string]bool, error) {
	out := make(map[string]bool, len(actions))
	for _, a := range actions {
		out[a] = false
	}
	claims, err := claimsOf(p)
	if err != nil {
		return out, err
	}
	root, err := BuildMultiRequest(claims, inst, actions)
	if err != nil {
		return out, err
	}
	results, err := s.pdp.Decide(ctx, root)
	if err != nil {
		return out, err
	}
	return EvaluateMulti(out, results, claims), nil
}
