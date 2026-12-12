// Package workflowengine is the client of the Altinn workflow engine (the Workflow Engine App) as the process
// needs it: enqueue workflows, read a collection's heads, list and read workflows, resume and cancel one.
//
// The engine has no authentication of its own (clusters restrict it by network policy), so no token is sent.
// Every route is under the namespace "{org}/{app}", sent as one path segment with the slash encoded as %2F.
//
// Sources: design/process.md section 2; Altinn.App.Core Internal/WorkflowEngine/Http/WorkflowEngineClient.cs;
// workflow-engine WorkflowEngine.Core/Endpoints/EngineEndpoints.cs; captured in docs/m3-reference.
package workflowengine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/internal/guid"
	"altinn.studio/app-lib-go/internal/httpx"
)

const (
	// maxBodySize bounds every engine response. A list page without states is a few KB per workflow.
	maxBodySize = 16 << 20
	// maxPages bounds ListWorkflows; one instance's collection has a handful of workflows per transition.
	maxPages = 100
	// maxKeyLength is the engine's limit for namespaces and collection keys.
	maxKeyLength = 200
)

var (
	// ErrIdempotencyConflict is the engine's 409 on enqueue: the key was used with another fingerprint.
	ErrIdempotencyConflict = errors.New("workflowengine: idempotency key used with a different request")
	// ErrBackpressure is the engine's 429 on enqueue: too many active workflows.
	ErrBackpressure = errors.New("workflowengine: engine at capacity")
)

// API is what the process code uses; *Client and *Fake implement it.
type API interface {
	Enqueue(ctx context.Context, org, app, idempotencyKey, collectionKey string, r EnqueueRequest) (*Enqueued, error)
	Collection(ctx context.Context, org, app, key string) (*Collection, error)
	Workflow(ctx context.Context, org, app, id string) (*WorkflowStatus, error)
	ListWorkflows(ctx context.Context, org, app string, q ListQuery) ([]WorkflowStatus, error)
	Resume(ctx context.Context, org, app, id string, cascade bool) error
	Cancel(ctx context.Context, org, app, id string) error
}

// Options configures the client.
type Options struct {
	// BaseURL is PlatformSettings__ApiWorkflowEngineEndpoint, e.g.
	// http://workflow-engine.local.altinn.cloud:8000/api/v1/
	BaseURL string
	// HTTP are passed to httpx after the client's own (16 MiB body limit), so they can override them.
	HTTP []httpx.Option
}

// Client implements API over HTTP. Safe for concurrent use.
type Client struct {
	http *httpx.Client
}

var _ API = (*Client)(nil)

// New returns a Client.
func New(o Options) (*Client, error) {
	if o.BaseURL == "" {
		return nil, errors.New("workflowengine: BaseURL is required")
	}
	u, err := url.Parse(o.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("workflowengine: parse base URL: %w", err)
	}
	opts := append([]httpx.Option{httpx.WithMaxBodySize(maxBodySize)}, o.HTTP...)
	opts = append(opts, httpx.WithRequestHook(namespaceHook(strings.TrimSuffix(u.EscapedPath(), "/"))))
	c, err := httpx.New(o.BaseURL, opts...)
	if err != nil {
		return nil, fmt.Errorf("workflowengine: %w", err)
	}
	return &Client{http: c}, nil
}

// namespaceHook encodes the slash between org and app, the first two segments after the base path, as %2F.
// httpx refuses % in a path, so the client builds org/app as two segments and this hook joins them.
func namespaceHook(base string) httpx.RequestHook {
	return func(_ context.Context, req *http.Request) error {
		rest, ok := strings.CutPrefix(req.URL.EscapedPath(), base+"/")
		if !ok {
			return fmt.Errorf("workflowengine: request path %q is outside the base path", req.URL.Path)
		}
		org, rest, ok1 := strings.Cut(rest, "/")
		app, rest, ok2 := strings.Cut(rest, "/")
		if !ok1 || !ok2 {
			return fmt.Errorf("workflowengine: request path %q has no namespace", req.URL.Path)
		}
		raw := base + "/" + org + "%2F" + app + "/" + rest
		p, err := url.PathUnescape(raw)
		if err != nil {
			return fmt.Errorf("workflowengine: %w", err)
		}
		req.URL.Path, req.URL.RawPath = p, raw
		return nil
	}
}

// path returns "{org}/{app}/{rest}" after checking org and app; namespaceHook makes it one segment.
func path(org, app, rest string) (string, error) {
	if org == "" || app == "" || strings.ContainsAny(org+app, "/%\\") || len(org)+1+len(app) > maxKeyLength {
		return "", fmt.Errorf("workflowengine: invalid namespace %q/%q", org, app)
	}
	return org + "/" + app + "/" + rest, nil
}

// Enqueue posts the request with the Idempotency-Key and Collection-Key headers. A 409 is ErrIdempotencyConflict,
// a 429 ErrBackpressure (both also unwrap to the *httpx.Error); other non-2xx are *httpx.Error. A failed
// transport or 5xx leaves it unknown whether the workflows exist; the same key and request joins them.
func (c *Client) Enqueue(ctx context.Context, org, app, idempotencyKey, collectionKey string, r EnqueueRequest) (*Enqueued, error) {
	if idempotencyKey == "" {
		return nil, errors.New("workflowengine: idempotency key is required")
	}
	if len(collectionKey) > maxKeyLength {
		return nil, fmt.Errorf("workflowengine: collection key longer than %d", maxKeyLength)
	}
	if len(r.Workflows) == 0 {
		return nil, errors.New("workflowengine: no workflows to enqueue")
	}
	p, err := path(org, app, "workflows")
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	h.Set("Idempotency-Key", idempotencyKey)
	if collectionKey != "" {
		h.Set("Collection-Key", collectionKey)
	}
	var out Enqueued
	// Idempotent: a retry with the same key joins the workflows of an attempt whose answer was lost.
	resp, err := c.http.DoJSON(ctx, httpx.Request{Method: http.MethodPost, Path: p, Header: h, Idempotent: true}, r, &out)
	switch {
	case httpx.IsStatus(err, http.StatusConflict):
		return nil, fmt.Errorf("%w: %w", ErrIdempotencyConflict, err)
	case httpx.IsStatus(err, http.StatusTooManyRequests):
		return nil, fmt.Errorf("%w: %w", ErrBackpressure, err)
	case err != nil:
		return nil, fmt.Errorf("workflowengine: enqueue: %w", err)
	}
	if len(out.Workflows) != len(r.Workflows) {
		return nil, fmt.Errorf("workflowengine: enqueue answered %d workflows for %d", len(out.Workflows), len(r.Workflows))
	}
	for _, w := range out.Workflows {
		if !guid.Valid(w.DatabaseID) {
			return nil, fmt.Errorf("workflowengine: enqueue answered workflow id %q", w.DatabaseID)
		}
	}
	out.Replayed = resp.Status == http.StatusOK
	return &out, nil
}

// Collection is GET collections/{key}; nil, nil on 404 (no such collection, or a rolling deploy).
func (c *Client) Collection(ctx context.Context, org, app, key string) (*Collection, error) {
	if key == "" || len(key) > maxKeyLength || strings.ContainsAny(key, "/%\\?#") {
		return nil, fmt.Errorf("workflowengine: invalid collection key %q", key)
	}
	p, err := path(org, app, "collections/"+key)
	if err != nil {
		return nil, err
	}
	var out Collection
	if _, err := c.http.DoJSON(ctx, httpx.Request{Method: http.MethodGet, Path: p}, nil, &out); err != nil {
		if httpx.IsStatus(err, http.StatusNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("workflowengine: collection: %w", err)
	}
	return &out, nil
}

// Workflow is GET workflows/{id} without states; nil, nil on 404.
func (c *Client) Workflow(ctx context.Context, org, app, id string) (*WorkflowStatus, error) {
	p, err := workflowPath(org, app, id, "")
	if err != nil {
		return nil, err
	}
	var out WorkflowStatus
	r := httpx.Request{Method: http.MethodGet, Path: p, Query: url.Values{"includeState": {"false"}}}
	if _, err := c.http.DoJSON(ctx, r, nil, &out); err != nil {
		if httpx.IsStatus(err, http.StatusNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("workflowengine: workflow: %w", err)
	}
	return &out, nil
}

// ListWorkflows is GET workflows, newest first, following nextCursor through every page. No match (the engine's
// 204) is an empty result.
func (c *Client) ListWorkflows(ctx context.Context, org, app string, q ListQuery) ([]WorkflowStatus, error) {
	p, err := path(org, app, "workflows")
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	if q.CollectionKey != "" {
		query.Set("collectionKey", q.CollectionKey)
	}
	for k, v := range q.Labels {
		query.Add("label", k+":"+v)
	}
	for _, s := range q.Statuses {
		query.Add("status", s)
	}
	if q.Role != "" {
		query.Set("role", q.Role)
	}
	if q.PageSize > 0 {
		query.Set("pageSize", strconv.Itoa(q.PageSize))
	}
	query.Set("includeState", strconv.FormatBool(q.IncludeState))

	var all []WorkflowStatus
	for range maxPages {
		resp, err := c.http.Do(ctx, httpx.Request{Method: http.MethodGet, Path: p, Query: query,
			Header: http.Header{"Accept": {"application/json"}}})
		if err != nil {
			return nil, fmt.Errorf("workflowengine: list workflows: %w", err)
		}
		if resp.Status == http.StatusNoContent {
			return all, nil
		}
		var page struct {
			Data       []WorkflowStatus `json:"data"`
			NextCursor *string          `json:"nextCursor"`
		}
		if err := json.Unmarshal(resp.Body, &page); err != nil {
			return nil, fmt.Errorf("workflowengine: decode workflow list: %w", err)
		}
		all = append(all, page.Data...)
		if page.NextCursor == nil || *page.NextCursor == "" {
			return all, nil
		}
		if !guid.Valid(*page.NextCursor) || *page.NextCursor == query.Get("cursor") {
			return nil, fmt.Errorf("workflowengine: list workflows: bad next cursor %q", *page.NextCursor)
		}
		query.Set("cursor", *page.NextCursor)
	}
	return nil, fmt.Errorf("workflowengine: list workflows: more than %d pages", maxPages)
}

// Resume is POST workflows/{id}/resume?cascade=…: a terminal workflow (Failed, Canceled, DependencyFailed,
// Abandoned) goes back to Enqueued, with cascade also the workflows it left DependencyFailed. 404 (unknown) and
// 409 (not resumable) are *httpx.Error. Not retried: a second resume of a resumed workflow is a 409.
func (c *Client) Resume(ctx context.Context, org, app, id string, cascade bool) error {
	p, err := workflowPath(org, app, id, "/resume")
	if err != nil {
		return err
	}
	r := httpx.Request{Method: http.MethodPost, Path: p, NoRetry: true,
		Query: url.Values{"cascade": {strconv.FormatBool(cascade)}}}
	if _, err := c.http.Do(ctx, r); err != nil {
		return fmt.Errorf("workflowengine: resume: %w", err)
	}
	return nil
}

// Cancel is POST workflows/{id}/cancel. Idempotent on the engine side (200 when already requested); 404 and 409
// (already terminal) are *httpx.Error.
func (c *Client) Cancel(ctx context.Context, org, app, id string) error {
	p, err := workflowPath(org, app, id, "/cancel")
	if err != nil {
		return err
	}
	if _, err := c.http.Do(ctx, httpx.Request{Method: http.MethodPost, Path: p, Idempotent: true}); err != nil {
		return fmt.Errorf("workflowengine: cancel: %w", err)
	}
	return nil
}

func workflowPath(org, app, id, suffix string) (string, error) {
	if !guid.Valid(id) {
		return "", fmt.Errorf("workflowengine: workflow id %q is not a GUID", id)
	}
	return path(org, app, "workflows/"+id+suffix)
}
