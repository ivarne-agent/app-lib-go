package api

import (
	"errors"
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
	d, err := s.loadDetails(r, p, false)
	switch {
	case errors.Is(err, errNoPlatform):
		s.unavailable(w, "profile, register and access management")
	case err != nil:
		if r.Context().Err() == nil {
			s.log.ErrorContext(r.Context(), "loading the user's parties failed", "user", p.UserID, "error", err)
			writeProblem(w, http.StatusInternalServerError, "The user's parties could not be loaded.", nil)
		}
	default:
		return d, true
	}
	return nil, false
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

// orgDetails is Authenticated.Org/ServiceOwner.LoadDetails for the caller of the request: the Register party of the
// organisation number in the token. A failure is answered here (.NET lets the exception through, a 500).
func (s *Server) orgDetails(w http.ResponseWriter, r *http.Request, p *auth.Principal) (*register.Party, bool) {
	party, err := s.lookupOrgParty(r.Context(), p)
	switch {
	case errors.Is(err, errNoPlatform):
		s.unavailable(w, "register")
	case err != nil:
		if r.Context().Err() == nil {
			s.log.ErrorContext(r.Context(), "looking up the party of the organisation failed", "orgNumber", p.OrgNumber, "error", err)
			writeProblem(w, http.StatusInternalServerError, "The party of the organisation could not be loaded.", nil)
		}
	default:
		return party, true
	}
	return nil, false
}

// isOrgCaller reports whether the caller acts as an organisation: an organisation token or a service owner token,
// both of which .NET answers with the organisation's own party.
func isOrgCaller(p *auth.Principal) bool {
	return p.Kind == auth.KindOrganisation || p.Kind == auth.KindServiceOwner
}

// handleParties is PartiesController.Get. Users get the parties they can represent (or those that may instantiate
// with allowedtoinstantiatefilter=true), masked. An organisation or a service owner gets its own party, with or
// without the filter (the PDF generator's browser asks this as the service owner).
func (s *Server) handleParties(w http.ResponseWriter, r *http.Request) {
	p, ok := s.needAuth(w, r)
	if !ok {
		return
	}
	if isOrgCaller(p) {
		party, ok := s.orgDetails(w, r, p)
		if ok {
			writeJSON(w, http.StatusOK, maskAll([]register.Party{*party}))
		}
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
	if isOrgCaller(p) {
		party, ok := s.orgDetails(w, r, p)
		if !ok {
			return
		}
		if party.PartyID != id {
			who := "Org " + p.OrgNumber
			if p.Kind == auth.KindServiceOwner {
				who = "Service owner " + p.Org
			}
			writeText(w, http.StatusBadRequest, fmt.Sprintf("%s cannot represent party %d.", who, id))
			return
		}
		s.setPartyCookie(w, id)
		writeText(w, http.StatusOK, "Party successfully updated")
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
	var v accessmanagement.InstantiationValidation
	switch p.Kind {
	case auth.KindServiceOwner:
		v.Valid = true // .NET does not look anything up for a service owner
	case auth.KindOrganisation:
		party, ok := s.orgDetails(w, r, p)
		if !ok {
			return
		}
		valid := []register.Party{*party}
		switch {
		case party.PartyID != id:
			v = accessmanagement.InstantiationValidation{Message: "The user does not represent the supplied party", ValidParties: valid}
		case !accessmanagement.IsPartyAllowedToInstantiate(party, partyTypes(s.files)):
			v = accessmanagement.InstantiationValidation{Message: "The supplied party is not allowed to instantiate the application", ValidParties: valid}
		default:
			v.Valid = true
		}
	case auth.KindUser:
		d, ok := s.partyDetails(w, r, p)
		if !ok {
			return
		}
		v = d.ValidateInstantiation(id)
	default:
		s.notImplemented(w, "instantiation validation for "+p.Kind.String()+" callers", "later")
		return
	}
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
