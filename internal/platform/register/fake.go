package register

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// Fake is an in-memory Client for handler tests. Parties are served by id, by organisation number and by SSN.
type Fake struct {
	mu      sync.Mutex
	Parties map[int]*Party // by party id
	// Err, when set, is returned by every call.
	Err error

	// GetCalls and LookupCalls record the arguments of every call.
	GetCalls []int
	// UncheckedCalls records GetPartyUnchecked; Checked lists the parties GetParty refuses (401 in a real Register,
	// ErrPartyNotFound here) while GetPartyUnchecked still serves them.
	UncheckedCalls []int
	Checked        map[int]bool
	LookupCalls    []Lookup
	Tokens         []string // the token of every call
}

var _ Client = (*Fake)(nil)

// NewFake returns a Fake serving the given parties.
func NewFake(parties ...*Party) *Fake {
	f := &Fake{Parties: map[int]*Party{}}
	for _, p := range parties {
		f.Parties[p.PartyID] = p
	}
	return f
}

// GetParty implements Client. Unknown ids give ErrPartyNotFound.
func (f *Fake) GetParty(_ context.Context, token string, partyID int) (*Party, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.GetCalls = append(f.GetCalls, partyID)
	f.Tokens = append(f.Tokens, token)
	if f.Err != nil {
		return nil, f.Err
	}
	if p, ok := f.Parties[partyID]; ok && !f.Checked[partyID] {
		return cloneParty(p), nil
	}
	return nil, fmt.Errorf("%w: party %d", ErrPartyNotFound, partyID)
}

// GetPartyUnchecked implements Client. Unknown ids give ErrPartyNotFound.
func (f *Fake) GetPartyUnchecked(_ context.Context, token string, partyID int) (*Party, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.UncheckedCalls = append(f.UncheckedCalls, partyID)
	f.Tokens = append(f.Tokens, token)
	if f.Err != nil {
		return nil, f.Err
	}
	if p, ok := f.Parties[partyID]; ok {
		return cloneParty(p), nil
	}
	return nil, fmt.Errorf("%w: party %d", ErrPartyNotFound, partyID)
}

// LookupParty implements Client. Unknown identifiers give a *StatusError with status 404, as a real Register answers.
func (f *Fake) LookupParty(_ context.Context, token string, l Lookup) (*Party, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.LookupCalls = append(f.LookupCalls, l)
	f.Tokens = append(f.Tokens, token)
	if f.Err != nil {
		return nil, f.Err
	}
	for _, p := range f.Parties {
		if (l.OrgNo != "" && deref(p.OrgNumber) == l.OrgNo) || (l.SSN != "" && deref(p.SSN) == l.SSN) {
			return cloneParty(p), nil
		}
	}
	return nil, &StatusError{Status: 404, Body: "no such party"}
}

// cloneParty returns a deep copy, so a caller that edits what it got cannot change what the next caller reads.
func cloneParty(p *Party) *Party {
	b, err := json.Marshal(p)
	if err != nil {
		panic(err) // a Party always marshals
	}
	var c Party
	if err := json.Unmarshal(b, &c); err != nil {
		panic(err)
	}
	return &c
}
