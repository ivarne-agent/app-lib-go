package api

import (
	"net/http"
	"strings"
)

// The endpoints that are answered from app files alone. Source of truth for each is named in
// docs/m0-runtime-notes.md.

const metadataCacheControl = "public,max-age=60"

// contentTypeText is what the controllers that return JSON held in a string (ContentResult) answer with: the app
// files layouts, layoutsettings, footer and jsonschema are text/plain in .NET, although their body is JSON.
const contentTypeText = "text/plain; charset=utf-8"

// checkOrgApp mirrors the 409 the metadata controller returns when the URL names another app.
func (s *Server) checkOrgApp(w http.ResponseWriter, r *http.Request) bool {
	org, app := r.PathValue("org"), r.PathValue("app")
	if want := org + "/" + app; want != s.files.Org()+"/"+s.files.App() {
		writeText(w, http.StatusConflict, "This is "+s.files.Org()+"/"+s.files.App()+", and not the app you are looking for: "+want+"!")
		return false
	}
	return true
}

// GET api/v1/applicationmetadata?checkOrgApp=
func (s *Server) handleApplicationMetadata(w http.ResponseWriter, r *http.Request) {
	check := true
	if v := r.URL.Query().Get("checkOrgApp"); v != "" {
		// ASP.NET binds bool with true/false, case-insensitive; anything else is a 400 from [ApiController].
		switch strings.ToLower(v) {
		case "true":
		case "false":
			check = false
		default:
			writeValidationProblem(w, map[string][]string{"checkOrgApp": {"The value '" + v + "' is not valid."}})
			return
		}
	}
	if check && !s.checkOrgApp(w, r) {
		return
	}
	w.Header().Set("Cache-Control", metadataCacheControl)
	writeJSON(w, http.StatusOK, s.files.ApplicationMetadata(s.cfg.FeatureToggles, true))
}

// GET api/v1/meta/authorizationpolicy and api/v1/meta/process
func (s *Server) xmlFile(content func() []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.checkOrgApp(w, r) {
			return
		}
		b := content()
		if b == nil {
			writeNotFound(w)
			return
		}
		writeBytes(w, http.StatusOK, "text/xml; charset=utf-8", b)
	}
}

// GET api/v1/applicationlanguages
func (s *Server) handleApplicationLanguages(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.files.Languages())
}

// GET api/v1/texts/{language}
func (s *Server) handleTexts(w http.ResponseWriter, r *http.Request) {
	lang := r.PathValue("language")
	if len(lang) != 2 {
		writeText(w, http.StatusBadRequest, "Provided language "+lang+" is invalid. Language code should consists of two characters.")
		return
	}
	text, err := s.files.Text(r.PathValue("org"), r.PathValue("app"), lang, true)
	if err == nil && text == nil && lang != "nb" {
		text, err = s.files.Text(r.PathValue("org"), r.PathValue("app"), "nb", true)
	}
	if err != nil {
		s.fail(w, r, "reading text resource", err)
		return
	}
	if text == nil {
		writeNotFound(w)
		return
	}
	writeJSON(w, http.StatusOK, text)
}

// GET api/v1/applicationsettings
func (s *Server) handleApplicationSettings(w http.ResponseWriter, r *http.Request) {
	out := map[string]string{}
	for k, v := range s.cfg.FrontEndSettings {
		out[camel(k)] = v // this endpoint, unlike the global data, camel-cases the keys
	}
	if _, ok := out["appOidcProvider"]; !ok && s.cfg.AppOIDCProvider != "" {
		out["appOidcProvider"] = s.cfg.AppOIDCProvider
	}
	writeJSON(w, http.StatusOK, out)
}

func camel(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// GET api/jsonschema/{id}
func (s *Server) handleJSONSchema(w http.ResponseWriter, r *http.Request) {
	m := s.files.Model(r.PathValue("id"))
	if m == nil || m.JSONSchema == nil {
		// .NET throws FileNotFoundException here, which surfaces as a 500. A 404 is the useful answer.
		writeProblem(w, http.StatusNotFound, "Could not find the json schema for data type '"+r.PathValue("id")+"'", nil)
		return
	}
	writeBytes(w, http.StatusOK, contentTypeText, m.JSONSchema)
}

// GET api/xsdschema/{id}
func (s *Server) handleXSDSchema(w http.ResponseWriter, r *http.Request) {
	m := s.files.Model(r.PathValue("id"))
	if m == nil || m.XSD == nil {
		writeNotFound(w)
		return
	}
	writeBytes(w, http.StatusOK, "application/xml; charset=utf-8", m.XSD)
}

// GET api/validationconfig/{dataTypeId}: Ok(null) in .NET, which MVC turns into 204.
func (s *Server) handleValidationConfig(w http.ResponseWriter, r *http.Request) {
	m := s.files.Model(r.PathValue("dataTypeId"))
	if m == nil || m.Validation == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeBytes(w, http.StatusOK, "application/json; charset=utf-8", m.Validation)
}

// GET api/layouts/{id}
func (s *Server) handleLayouts(w http.ResponseWriter, r *http.Request) {
	writeBytes(w, http.StatusOK, contentTypeText, s.files.Layouts(r.PathValue("id")))
}

// GET api/layoutsettings/{id}: 204 for an unknown folder, as Ok(null) gives.
func (s *Server) handleLayoutSettings(w http.ResponseWriter, r *http.Request) {
	b := s.files.FolderSettings(r.PathValue("id"))
	if b == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeBytes(w, http.StatusOK, contentTypeText, b)
}

// GET api/layoutsets: obsolete in .NET, always 400.
func (s *Server) handleLayoutSets(w http.ResponseWriter, r *http.Request) {
	writeText(w, http.StatusBadRequest, "Layout-sets no longer exist, folders are named the same as taskIds now, there are no mapping between layoutsets and taskIds. The default data type can now be read from layoutsettings.")
}

// GET api/v1/footer
func (s *Server) handleFooter(w http.ResponseWriter, r *http.Request) {
	b := s.files.Footer()
	if b == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeBytes(w, http.StatusOK, contentTypeText, b)
}

// GET api/options/{optionsIdOrLibraryRef}: options from options/<id>.json only.
func (s *Server) handleOptions(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("optionsIdOrLibraryRef")
	if strings.HasPrefix(id, "lib**") {
		// The Altinn 3 library code lists need an outbound call to the library API.
		s.notImplemented(w, "library code lists ("+id+")", "M3")
		return
	}
	opts, err := s.files.Options(id)
	if err != nil {
		s.fail(w, r, "reading options", err)
		return
	}
	if opts == nil {
		writeNotFound(w)
		return
	}
	// A static file provider has no downstream parameters, so the header is present and empty.
	w.Header().Set("Altinn-DownstreamParameters", "")
	writeJSON(w, http.StatusOK, opts)
}

// fail logs and answers 500 with a problem body that does not leak the cause.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, what string, err error) {
	s.log.ErrorContext(r.Context(), what, "error", err)
	writeProblem(w, http.StatusInternalServerError, "An error occurred while "+what+".", nil)
}
