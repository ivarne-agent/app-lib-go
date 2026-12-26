package api

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"

	"altinn.studio/app-lib-go/internal/appfiles"
)

// OptionsProviders are the app's options providers, the counterpart of the IAppOptionsProvider implementations
// .NET resolves through AppOptionsFactory. The implementation in package app owns the registry.
type OptionsProviders interface {
	// AppOptions runs the provider registered for id (matched ignoring case, as AppOptionsFactory does). found is
	// false when no provider has that id; res.Options nil with found true means the provider has no options for
	// the request (.NET: AppOptions.Options null), which the endpoint answers with 404.
	AppOptions(ctx context.Context, id string, req OptionsRequest) (res OptionsResult, found bool, err error)
}

// OptionsRequest is what a provider gets: the language query parameter ("" when there is none) and every query
// parameter, the language included, as ASP.NET binds [FromQuery] Dictionary<string, string>.
type OptionsRequest struct {
	Language string
	Query    map[string]string
}

// OptionsResult is a provider's answer: the options, and the parameters that produced them, which go to the client
// in the Altinn-DownstreamParameters header.
type OptionsResult struct {
	Options    []appfiles.AppOption
	Parameters map[string]string
}

type noOptionsProviders struct{}

func (noOptionsProviders) AppOptions(context.Context, string, OptionsRequest) (OptionsResult, bool, error) {
	return OptionsResult{}, false, nil
}

// GET api/options/{optionsIdOrLibraryRef}: OptionsController.Get. A registered provider wins over a file
// options/<id>.json of the same id, as AppOptionsFactory only falls back to DefaultAppOptionsProvider (the file)
// when no provider has the id.
func (s *Server) handleOptions(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("optionsIdOrLibraryRef")
	if strings.HasPrefix(id, "lib**") {
		// The Altinn 3 library code lists need an outbound call to the library API.
		s.notImplemented(w, "library code lists ("+id+")", "M3")
		return
	}
	q := r.URL.Query()
	req := OptionsRequest{Language: q.Get("language"), Query: make(map[string]string, len(q))}
	for k, v := range q {
		req.Query[k] = v[0] // a repeated parameter: the first value
	}
	res, found, err := s.options.AppOptions(r.Context(), id, req)
	if err != nil {
		// OptionsController.OptionsProblem answers the status of the HttpRequestException, 500 when it has none
		// (a network failure). The provider errors here carry no status; the cause is logged, not sent.
		s.log.ErrorContext(r.Context(), "Failed to get options", "altinn.options.id", id, "error", err)
		writeTitled(w, http.StatusInternalServerError, "", "Something went wrong while getting optionsIdOrLibraryRef: "+id, "", nil)
		return
	}
	if found {
		if res.Options == nil {
			writeNotFound(w)
			return
		}
		w.Header().Set("Altinn-DownstreamParameters", encodeParameters(res.Parameters))
		writeJSON(w, http.StatusOK, res.Options)
		return
	}
	opts, ok := s.files.Options(id)
	if !ok {
		writeNotFound(w)
		return
	}
	// A static file provider has no downstream parameters, so the header is present and empty.
	w.Header().Set("Altinn-DownstreamParameters", "")
	writeJSON(w, http.StatusOK, opts)
}

// staticOptionSet is StaticOptionSet of the form bootstrap.
type staticOptionSet struct {
	Options              []appfiles.AppOption `json:"options"`
	DownstreamParameters string               `json:"downstreamParameters,omitempty"`
}

// loadStaticOptions is FormBootstrapService.LoadStaticOptions: for every referenced options id the file
// options/<id>.json when there is one, else, for an id whose components have no mapping and no queryParameters
// (and for optionLabel expressions), the provider's options in language with no query parameters. Note that this
// is the reverse of the options endpoint, where a provider wins over a file. A provider that fails is logged and
// left out, so the frontend asks the options endpoint itself. The providers run in parallel, as Task.WhenAll.
func (s *Server) loadStaticOptions(ctx context.Context, ids []string, static map[string]bool, language string) map[string]staticOptionSet {
	out := map[string]staticOptionSet{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, id := range ids {
		if opts, ok := s.files.Options(id); ok {
			out[id] = staticOptionSet{Options: opts}
			continue
		}
		if !static[id] {
			continue
		}
		wg.Go(func() {
			res, found, err := s.options.AppOptions(ctx, id, OptionsRequest{Language: language, Query: map[string]string{}})
			if err != nil {
				s.log.WarnContext(ctx, "Failed to load options", "altinn.options.id", id, "error", err)
				return
			}
			if !found || res.Options == nil {
				return
			}
			mu.Lock()
			out[id] = staticOptionSet{Options: res.Options, DownstreamParameters: encodeParameters(res.Parameters)}
			mu.Unlock()
		})
	}
	wg.Wait()
	return out
}

// encodeParameters is DictionaryExtensions.ToUrlEncodedNameValueString(','): key=value pairs, both encoded as
// WebUtility.UrlEncode does, separated by commas. .NET writes them in the order of the dictionary; a Go map has
// none, so they are sorted by key.
func encodeParameters(p map[string]string) string {
	keys := make([]string, 0, len(p))
	for k := range p {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(webURLEncode(k))
		b.WriteByte('=')
		b.WriteString(webURLEncode(p[k]))
	}
	return b.String()
}

// webURLEncode is System.Net.WebUtility.UrlEncode: letters, digits and -_.!*() stay, a space becomes +, every
// other byte of the UTF-8 encoding becomes %XX with upper case hex digits.
func webURLEncode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', strings.IndexByte("-_.!*()", c) >= 0:
			b.WriteByte(c)
		case c == ' ':
			b.WriteByte('+')
		default:
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}
