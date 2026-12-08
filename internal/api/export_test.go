package api

import "net/http"

type patternRecorder []string

func (p *patternRecorder) HandleFunc(pattern string, _ func(http.ResponseWriter, *http.Request)) {
	*p = append(*p, pattern)
}

// RoutePatterns lists every pattern the server registers, so tests can derive their route tables from the real
// registrations instead of a copy that a new route could be missing from.
func RoutePatterns() []string {
	var rec patternRecorder
	(&Server{}).routes(&rec)
	return rec
}
