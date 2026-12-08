package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
	"altinn.studio/app-lib-go/internal/platform/register"
)

// partyDetails is Authenticated.User.LoadDetails(validateSelectedParty: false) for the caller of the request.
func (s *Server) partyDetails(w http.ResponseWriter, r *http.Request, p *auth.Principal) (*accessmanagement.Details, bool) {
	if s.profile == nil || s.register == nil || s.parties == nil {
		s.unavailable(w, "profile, register and access management")
		return nil, false
	}
	m, err := s.model()
	if err != nil {
		s.log.ErrorContext(r.Context(), "reading the app model", "error", err)
		writeProblem(w, http.StatusInternalServerError, "", nil)
		return nil, false
	}
	var cookies []string
	for _, c := range r.Cookies() {
		if c.Name == s.cfg.PartyCookieName {
			cookies = append(cookies, c.Value)
		}
	}
	selected, unusable := accessmanagement.ResolveSelectedPartyID(cookies, p.PartyID)
	d, err := accessmanagement.LoadUserDetails(r.Context(),
		accessmanagement.Deps{Profile: s.profile, Register: s.register, Parties: s.parties},
		accessmanagement.UserInput{Token: p.Token, UserID: p.UserID, TokenPartyID: p.PartyID, SelectedPartyID: selected,
			SelectionUnusable: unusable, PartyTypesAllowed: m.partyTypes}, false)
	if err != nil {
		if r.Context().Err() != nil {
			return nil, false
		}
		s.log.ErrorContext(r.Context(), "loading the user's parties failed", "user", p.UserID, "error", err)
		writeProblem(w, http.StatusInternalServerError, "The user's parties could not be loaded.", nil)
		return nil, false
	}
	return d, true
}

func maskAll(in []register.Party) []register.Party {
	out := make([]register.Party, 0, len(in))
	for _, p := range in {
		out = append(out, register.MaskParty(p))
	}
	return out
}

func queryBool(r *http.Request, name string) bool {
	for k, v := range r.URL.Query() {
		if strings.EqualFold(k, name) && len(v) > 0 {
			b, _ := strconv.ParseBool(v[0])
			return b
		}
	}
	return false
}

// handleParties is PartiesController.Get. Users get the parties they can represent (or those that may instantiate
// with allowedtoinstantiatefilter=true), masked. Other kinds of callers are not supported in M1.
func (s *Server) handleParties(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok {
		return
	}
	if p.Kind != auth.KindUser {
		s.notImplemented(w, "party list for "+p.Kind.String()+" callers", "later")
		return
	}
	d, ok := s.partyDetails(w, r, p)
	if !ok {
		return
	}
	list := d.Parties
	if queryBool(r, "allowedToInstantiateFilter") {
		list = d.PartiesAllowedToInstantiate
	}
	writeJSON(w, http.StatusOK, maskAll(list))
}

// handleSelectParty is PartiesController.UpdateSelectedParty: it sets the party cookie and answers the text the
// frontend compares with ("Party successfully updated"). It is exempt from the antiforgery check, as in .NET.
func (s *Server) handleSelectParty(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok {
		return
	}
	id, err := strconv.Atoi(r.PathValue("partyId"))
	if err != nil {
		badRequest(w, "partyId", "The value '"+r.PathValue("partyId")+"' is not valid.")
		return
	}
	if p.Kind != auth.KindUser {
		s.notImplemented(w, "party selection for "+p.Kind.String()+" callers", "later")
		return
	}
	d, ok := s.partyDetails(w, r, p)
	if !ok {
		return
	}
	if !d.CanRepresentParty(id) {
		writeText(w, http.StatusBadRequest, fmt.Sprintf("User %d cannot represent party %d.", p.UserID, id))
		return
	}
	s.setPartyCookie(w, id)
	writeText(w, http.StatusOK, "Party successfully updated")
}

// setPartyCookie is PartySelectionCookie.Set: expire the cookie for the host and its parent domains, then set it on
// the host name of the app.
func (s *Server) setPartyCookie(w http.ResponseWriter, id int) {
	name, host := s.cfg.PartyCookieName, s.cfg.HostName
	http.SetCookie(w, &http.Cookie{Name: name, Path: "/", MaxAge: -1})
	labels := strings.Split(host, ".")
	for skip := 1; len(labels)-skip >= 2; skip++ {
		http.SetCookie(w, &http.Cookie{Name: name, Path: "/", Domain: strings.Join(labels[skip:], "."), MaxAge: -1})
	}
	http.SetCookie(w, &http.Cookie{Name: name, Value: strconv.Itoa(id), Path: "/", Domain: host})
}

// handleValidateInstantiation is the obsolete PartiesController.ValidateInstantiation.
func (s *Server) handleValidateInstantiation(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok {
		return
	}
	id, err := strconv.Atoi(r.URL.Query().Get("partyId"))
	if err != nil {
		badRequest(w, "partyId", "The value is not valid.")
		return
	}
	if p.Kind != auth.KindUser {
		s.notImplemented(w, "instantiation validation for "+p.Kind.String()+" callers", "later")
		return
	}
	d, ok := s.partyDetails(w, r, p)
	if !ok {
		return
	}
	v := d.ValidateInstantiation(id)
	var msg *string
	if v.Message != "" {
		msg = &v.Message
	}
	writeJSON(w, http.StatusOK, struct {
		Valid        bool             `json:"valid"`
		Message      *string          `json:"message"`
		ValidParties []register.Party `json:"validParties"`
	}{Valid: v.Valid, Message: msg, ValidParties: maskAll(v.ValidParties)})
}
