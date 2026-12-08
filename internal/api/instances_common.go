package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/httpx"
)

var guidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// extraProblemTypes are the problem type URLs problem.go has no entry for.
var extraProblemTypes = map[int]string{
	http.StatusUnprocessableEntity: "https://tools.ietf.org/html/rfc4918#section-11.2",
}

// writeTitled writes a ProblemDetails with the title and type the .NET controller sets itself (writeProblem always
// uses the standard title).
func writeTitled(w http.ResponseWriter, status int, typ, title, detail string, ext map[string]any) {
	if typ == "" {
		typ = problemTypes[status]
		if typ == "" {
			typ = extraProblemTypes[status]
		}
	}
	body, err := problem{Type: typ, Title: title, Status: status, Detail: detail, Extensions: ext}.MarshalJSON()
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "", nil)
		return
	}
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// needAuth returns the caller or answers 401 (the controllers are [Authorize]d).
func (s *Server) needAuth(w http.ResponseWriter, r *http.Request) (*auth.Principal, bool) {
	p, ok := authFrom(r)
	if !ok {
		writeProblem(w, http.StatusUnauthorized, "", nil)
		return nil, false
	}
	return p, true
}

// unavailable answers 501 when a platform client the route needs is not configured.
func (s *Server) unavailable(w http.ResponseWriter, what string) {
	s.notImplemented(w, what+" client is not configured", "M1")
}

// storageError answers for a failed Storage call: the statuses .NET passes on (ExceptionResponse), 502 for the rest.
// title is the problem title for 404 (.NET says "Instance Not Found" on the data endpoints).
func (s *Server) storageError(w http.ResponseWriter, r *http.Request, err error, what string) {
	if errors.Is(err, context.Canceled) {
		return
	}
	st := httpx.StatusOf(err)
	switch st {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusConflict:
		s.log.InfoContext(r.Context(), "storage refused", "what", what, "status", st)
		writeProblem(w, st, "", nil)
	case http.StatusNotFound:
		writeTitled(w, st, "", "Not Found", what+" was not found", nil)
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnprocessableEntity, http.StatusPreconditionFailed:
		s.log.WarnContext(r.Context(), "storage rejected the request", "what", what, "status", st, "error", err)
		writeProblem(w, st, "Storage rejected the request: "+what, nil)
	default:
		s.log.ErrorContext(r.Context(), "storage call failed", "what", what, "status", st, "error", err)
		writeProblem(w, http.StatusBadGateway, "Storage could not be reached or failed: "+what, nil)
	}
}

// instanceRef is the instance a request names, after the Storage read and the check that it is the one the path names.
// Its id is the fetched instance's, never the path's.
type instanceRef struct {
	PartyID int // the owner party of the fetched instance
	GUID    string
	Inst    *instance.Instance
}

func (ir instanceRef) id() string { return ir.Inst.ID }

// writeInstanceNotFound is the answer for an instance Storage does not return, and also for one that exists but is
// not the one the path names. The two must be indistinguishable. what is built from the path.
func writeInstanceNotFound(w http.ResponseWriter, what string) {
	writeTitled(w, http.StatusNotFound, "", "Not Found", what+" was not found", nil)
}

// loadInstance is the first step of every instance endpoint: parse the route values, read the instance from Storage
// with the user's token and map its 401/403/404. A route value that does not parse is a 404, as the .NET route
// constraints {:int} and {:guid} make it.
//
// Storage finds an instance by its guid and ignores the party in the path, and this runtime never calls the PDP, so
// the path is checked here against what Storage returned: the party must be the instance owner and the instance must
// belong to this app. A mismatch is a 404, the answer for an instance that does not exist. .NET returns the same 404
// when Storage does not know the guid; answering 403 instead would tell a caller that a guid exists under another
// party or app, which nothing needs. Everything after this call uses the fetched instance's id.
func (s *Server) loadInstance(w http.ResponseWriter, r *http.Request) (instanceRef, bool) {
	partyID, err := strconv.Atoi(r.PathValue("partyId"))
	guid := r.PathValue("instanceGuid")
	if err != nil || !guidRe.MatchString(guid) {
		writeProblem(w, http.StatusNotFound, "", nil)
		return instanceRef{}, false
	}
	pathID := strconv.Itoa(partyID) + "/" + guid
	in, err := s.storage.GetInstance(r.Context(), pathID)
	if err != nil {
		s.storageError(w, r, fmt.Errorf("reading instance %s: %w", pathID, err), "instance "+pathID)
		return instanceRef{}, false
	}
	idParty, idGUID, idErr := instance.SplitID(in.ID)
	ownerParty, ownerErr := strconv.Atoi(in.InstanceOwner.PartyID)
	if idErr != nil || ownerErr != nil || ownerParty != partyID || idParty != partyID || !strings.EqualFold(idGUID, guid) ||
		in.AppID != s.files.Org()+"/"+s.files.App() {
		s.log.InfoContext(r.Context(), "instance does not belong to the path", "path", pathID, "instance", in.ID)
		writeInstanceNotFound(w, "instance "+pathID)
		return instanceRef{}, false
	}
	return instanceRef{PartyID: ownerParty, GUID: idGUID, Inst: in}, true
}
