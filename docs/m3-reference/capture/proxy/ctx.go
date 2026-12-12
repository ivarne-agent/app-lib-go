package main

import (
	"context"
	"net/http"
)

func contextWith(r *http.Request, p *pending) context.Context {
	return context.WithValue(r.Context(), ctxKey{}, p)
}
