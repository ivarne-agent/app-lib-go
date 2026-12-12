// Package storage is the client for Altinn Storage's app-facing API (instances and data), the Go counterpart of
// Altinn.App.Core/Infrastructure/Clients/Storage (InstanceClient, DataClient).
//
// Authentication, as in .NET: every call sends "Authorization: Bearer <token>" with the token of the caller
// whose request is being served (StorageAuthenticationMethod.CurrentUser). The token is read from the context,
// see WithUserToken and Options.TokenFromContext. Calls that Storage only lets the owning app make, such as
// writing a process state to an instance that has none, need a service owner token instead, which a caller
// passes the same way (WithUserToken is just "the token for this call"). The .NET Storage clients send no
// PlatformAccessToken header and neither does this one unless Options.PlatformAccessToken is set; they send
// Ocp-Apim-Subscription-Key from PlatformSettings:SubscriptionKey, as Options.SubscriptionKey does.
package storage

import (
	"altinn.studio/app-lib-go/internal/guid"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/httpx"
)

// API is what handlers code against. Client implements it against a real Storage; storagetest.Fake implements
// it in memory.
//
// Instance ids are "{partyId}/{guid}", the form of instance.Instance.ID. Data ids are the guid of the data
// element.
type API interface {
	// CreateInstance creates an instance of org/app from a template. Storage takes InstanceOwner, and also
	// Process, Status, DueBefore, VisibleAfter, DataValues and PresentationTexts from the template.
	CreateInstance(ctx context.Context, org, app string, template instance.Instance) (*instance.Instance, error)
	// GetInstance returns an instance with its data element list and process state.
	GetInstance(ctx context.Context, instanceID string) (*instance.Instance, error)
	// QueryInstances returns all instances that match the Storage query parameters (appId,
	// instanceOwner.partyId, status.isArchived, ...), following the next links to the end. It fails with *PageLimitError beyond the page limit and with
	// ErrNextLinkRepeated if Storage repeats a next link.
	QueryInstances(ctx context.Context, query url.Values) ([]instance.Instance, error)
	// ActiveInstances returns the party's instances of org/app that are neither archived nor soft deleted:
	// what GET {org}/{app}/instances/{partyId}/active needs.
	ActiveInstances(ctx context.Context, org, app string, partyID int) ([]instance.Instance, error)
	// DeleteInstance soft (hard=false) or hard deletes an instance and returns it.
	DeleteInstance(ctx context.Context, instanceID string, hard bool) (*instance.Instance, error)
	// UpdateProcess replaces the process state of an instance (PUT .../process). Storage lets only the
	// owning app (a service owner token for the org) do this when the instance has no current task.
	UpdateProcess(ctx context.Context, instanceID string, state instance.ProcessState) (*instance.Instance, error)
	// UpdateProcessAndEvents replaces the process state and records the events (PUT
	// .../process/instanceandevents?deleteGeneratedElements=false, as the .NET app does).
	UpdateProcessAndEvents(ctx context.Context, instanceID string, update instance.ProcessStateUpdate) (*instance.Instance, error)
	// UpdateDataValues sets values on the instance; an empty value removes the key.
	UpdateDataValues(ctx context.Context, instanceID string, values map[string]string) (*instance.Instance, error)
	// UpdatePresentationTexts sets the inbox texts; an empty value removes the key.
	UpdatePresentationTexts(ctx context.Context, instanceID string, texts map[string]string) (*instance.Instance, error)

	// CreateData stores body as a new data element of the data type. The data type must exist in the app's
	// metadata and allow the content type, and the instance's current task must be one of its taskIds.
	CreateData(ctx context.Context, instanceID, dataType, contentType string, body []byte, opts DataOptions) (*instance.DataElement, error)
	// GetData returns the stored bytes of a data element.
	GetData(ctx context.Context, instanceID, dataID string) (*DataContent, error)
	// ReplaceData replaces the bytes of a data element and returns its updated metadata.
	ReplaceData(ctx context.Context, instanceID, dataID, contentType string, body []byte, opts DataOptions) (*instance.DataElement, error)
	// UpdateDataElement replaces the metadata of a data element: PUT .../dataelements/{dataId} with the whole
	// element, as .NET DataClient.Update. Storage copies only locked, refs, references, tags,
	// userDefinedMetadata, metadata, deleteStatus, lastChanged and lastChangedBy from it, so a caller sends
	// the current element with the change made (a missing tags list clears the tags). The element's id and
	// instanceGuid must match the path and its dataType must be unchanged (400). Not the bytes: use ReplaceData.
	UpdateDataElement(ctx context.Context, instanceID string, el instance.DataElement) (*instance.DataElement, error)
	// DeleteData deletes a data element. delay=true asks for delayed deletion at process end, which only
	// data types with appLogic.autoDeleteOnProcessEnd support.
	DeleteData(ctx context.Context, instanceID, dataID string, delay bool) error

	// GetInstanceVersioned is GetInstance plus the Instance-Version and Process-State-Version headers.
	GetInstanceVersioned(ctx context.Context, instanceID string) (*instance.Instance, Versions, error)
	// Mutate commits a batch of changes in one call (POST instances/{id}/mutations): JSON when parts is empty,
	// multipart (first part "mutation") otherwise. It is not retried. Errors are *httpx.Error; ProblemType
	// gives the problem type ("process_status_conflict", ...).
	Mutate(ctx context.Context, instanceID string, m Mutation, parts []MutationPart, o MutationOptions) (*MutationResult, error)
	// ProcessHistory is GET instances/{id}/process/history, returned as Storage sent it.
	ProcessHistory(ctx context.Context, instanceID string) (json.RawMessage, error)
}

// DataOptions are the optional parts of a data upload.
type DataOptions struct {
	// Filename is sent as the Content-Disposition file name, for attachments.
	Filename string
	// GeneratedFromTask is the task whose completion produced the element (e.g. a PDF); only for CreateData.
	GeneratedFromTask string
}

// DataContent is the stored content of a data element.
type DataContent struct {
	// ContentType is what the element was stored with.
	ContentType string
	// BlobVersionID is the ETag of the content, without quotes.
	BlobVersionID string
	Bytes         []byte
}

// ErrNoToken is returned when a call is made without a token in the context.
var ErrNoToken = errors.New("storage: no user token in the request context")

type tokenKey struct{}

// WithUserToken returns a context whose Storage calls authenticate with token. Handlers call it once with the
// token of the authenticated request; code that needs another identity for one call (the service owner)
// calls it again for that call.
func WithUserToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenKey{}, token)
}

// DefaultMaxPages is how many pages QueryInstances follows when Options.MaxPages is not set.
const DefaultMaxPages = 100

// PageLimitError is returned by QueryInstances when the result has more pages than the limit. Nothing is
// returned in that case: a truncated list would look complete.
type PageLimitError struct {
	// Limit is the number of pages that was allowed.
	Limit int
}

func (e *PageLimitError) Error() string {
	return fmt.Sprintf("storage query instances: more than %d pages of instances; narrow the query or raise Options.MaxPages", e.Limit)
}

// ErrNextLinkRepeated is returned by QueryInstances when Storage answers with a next link whose query was
// already used, which would loop forever.
var ErrNextLinkRepeated = errors.New("storage query instances: next link repeats an earlier query")

// ContextToken returns the token set with WithUserToken, if any. It does not consult
// Options.TokenFromContext.
func ContextToken(ctx context.Context) (string, bool) {
	t, ok := ctx.Value(tokenKey{}).(string)
	return t, ok && t != ""
}

// Options configure a Client. Only BaseURL is required.
type Options struct {
	// PlatformAccessToken, when set, is called for each attempt and its value sent as PlatformAccessToken.
	// Storage's app endpoints do not need it (the .NET clients send none); its PlatformAccess endpoints do.
	// accesstoken.Generator.Token has this shape.
	PlatformAccessToken func() (string, error)
	// TokenFromContext finds the token when WithUserToken was not used, for example by reading the
	// authenticated principal that the auth middleware stored.
	TokenFromContext func(ctx context.Context) (string, bool)
	// BaseURL is PlatformSettings:ApiStorageEndpoint, such as "http://host/storage/api/v1/".
	BaseURL string
	// SubscriptionKey is PlatformSettings:SubscriptionKey, sent as Ocp-Apim-Subscription-Key when not empty.
	SubscriptionKey string
	// MaxPages is how many pages QueryInstances follows before it fails with *PageLimitError. Zero means
	// DefaultMaxPages.
	MaxPages int
	// HTTP are options for the underlying httpx.Client (timeout, retries, logger).
	HTTP []httpx.Option
}

// Client implements API against a Storage over HTTP. It is safe for concurrent use.
type Client struct {
	http             *httpx.Client
	tokenFromContext func(context.Context) (string, bool)
	subscriptionKey  string
	maxPages         int
}

var _ API = (*Client)(nil)

// acceptHeader is the Accept header of the .NET clients' HttpClient.
const acceptHeader = "application/json, application/xml"

// New returns a client.
func New(o Options) (*Client, error) {
	opts := append([]httpx.Option(nil), o.HTTP...)
	if o.PlatformAccessToken != nil {
		opts = append(opts, httpx.WithRequestHook(func(_ context.Context, req *http.Request) error {
			tok, err := o.PlatformAccessToken()
			if err != nil {
				return fmt.Errorf("platform access token: %w", err)
			}
			req.Header.Set(httpx.HeaderPlatformAccessToken, tok)
			return nil
		}))
	}
	base := o.BaseURL
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	hc, err := httpx.New(base, opts...)
	if err != nil {
		return nil, fmt.Errorf("storage client: %w", err)
	}
	maxPages := o.MaxPages
	if maxPages <= 0 {
		maxPages = DefaultMaxPages
	}
	return &Client{http: hc, tokenFromContext: o.TokenFromContext, subscriptionKey: o.SubscriptionKey, maxPages: maxPages}, nil
}

func (c *Client) token(ctx context.Context) (string, error) {
	if t, ok := ctx.Value(tokenKey{}).(string); ok && t != "" {
		return t, nil
	}
	if c.tokenFromContext != nil {
		if t, ok := c.tokenFromContext(ctx); ok && t != "" {
			return t, nil
		}
	}
	return "", ErrNoToken
}

// header returns the headers every call carries.
func (c *Client) header(ctx context.Context) (http.Header, error) {
	tok, err := c.token(ctx)
	if err != nil {
		return nil, err
	}
	h := http.Header{}
	h.Set("Authorization", "Bearer "+tok)
	h.Set("Accept", acceptHeader)
	if c.subscriptionKey != "" {
		h.Set(httpx.HeaderSubscriptionKey, c.subscriptionKey)
	}
	return h, nil
}

// instanceJSON sends a JSON request that is answered with an instance.
func (c *Client) instanceJSON(ctx context.Context, what string, r httpx.Request, in any) (*instance.Instance, error) {
	h, err := c.header(ctx)
	if err != nil {
		return nil, err
	}
	r.Header = h
	var out instance.Instance
	if _, err := c.http.DoJSON(ctx, r, in, &out); err != nil {
		return nil, fmt.Errorf("storage %s: %w", what, err)
	}
	return &out, nil
}

// CreateInstance implements API: POST instances?appId={org}/{app}, JSON Instance template, 201 Instance.
// The call is not retried: a repeat after a lost response would create a second instance.
func (c *Client) CreateInstance(ctx context.Context, org, app string, template instance.Instance) (*instance.Instance, error) {
	if org == "" || app == "" {
		return nil, errors.New("storage create instance: org and app are required")
	}
	return c.instanceJSON(ctx, "create instance", httpx.Request{
		Method: http.MethodPost, Path: "instances", Query: url.Values{"appId": {org + "/" + app}},
	}, template)
}

// GetInstance implements API: GET instances/{partyId}/{guid}.
func (c *Client) GetInstance(ctx context.Context, instanceID string) (*instance.Instance, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return nil, err
	}
	return c.instanceJSON(ctx, "get instance", httpx.Request{Method: http.MethodGet, Path: p}, nil)
}

// QueryInstances implements API: GET instances?{query}, then the query of each next link.
// Only the query of a next link is used, against the configured base URL: Storage builds the link from its public
// host name, which need not be the address this client reaches it at.
func (c *Client) QueryInstances(ctx context.Context, query url.Values) ([]instance.Instance, error) {
	h, err := c.header(ctx)
	if err != nil {
		return nil, err
	}
	var all []instance.Instance
	seen := map[string]bool{}
	for pages := 1; ; pages++ {
		seen[query.Encode()] = true
		var page instance.QueryResponse
		if _, err := c.http.DoJSON(ctx, httpx.Request{Method: http.MethodGet, Path: "instances", Query: query, Header: h}, nil, &page); err != nil {
			return nil, fmt.Errorf("storage query instances: %w", err)
		}
		all = append(all, page.Instances...)
		if page.Next == "" {
			return all, nil
		}
		next, err := url.Parse(page.Next)
		if err != nil {
			return nil, fmt.Errorf("storage query instances: bad next link: %w", err)
		}
		query = next.Query()
		if seen[query.Encode()] {
			return nil, ErrNextLinkRepeated
		}
		if pages >= c.maxPages {
			return nil, &PageLimitError{Limit: c.maxPages}
		}
	}
}

// ActiveInstances implements API with the query of InstancesController.GetActiveInstances.
func (c *Client) ActiveInstances(ctx context.Context, org, app string, partyID int) ([]instance.Instance, error) {
	return c.QueryInstances(ctx, url.Values{
		"appId":                 {org + "/" + app},
		"instanceOwner.partyId": {strconv.Itoa(partyID)},
		"status.isArchived":     {"false"},
		"status.isSoftDeleted":  {"false"},
	})
}

// DeleteInstance implements API: DELETE instances/{id}?hard={bool}. Not retried.
func (c *Client) DeleteInstance(ctx context.Context, instanceID string, hard bool) (*instance.Instance, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return nil, err
	}
	return c.instanceJSON(ctx, "delete instance", httpx.Request{
		Method: http.MethodDelete, Path: p, Query: url.Values{"hard": {strconv.FormatBool(hard)}}, NoRetry: true,
	}, nil)
}

// UpdateProcess implements API: PUT instances/{id}/process with a ProcessState body.
func (c *Client) UpdateProcess(ctx context.Context, instanceID string, state instance.ProcessState) (*instance.Instance, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return nil, err
	}
	return c.instanceJSON(ctx, "update process", httpx.Request{
		Method: http.MethodPut, Path: p + "/process", Query: url.Values{"deleteGeneratedElements": {"false"}},
	}, state)
}

// UpdateProcessAndEvents implements API: PUT instances/{id}/process/instanceandevents?deleteGeneratedElements=false.
// Every event gets the instance id, as the .NET client does.
func (c *Client) UpdateProcessAndEvents(ctx context.Context, instanceID string, update instance.ProcessStateUpdate) (*instance.Instance, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return nil, err
	}
	if err := CheckProcessEvents(update.Events); err != nil {
		return nil, err
	}
	update.Events = append([]instance.InstanceEvent(nil), update.Events...)
	for i := range update.Events {
		update.Events[i].InstanceID = instanceID
	}
	return c.instanceJSON(ctx, "update process and events", httpx.Request{
		Method: http.MethodPut, Path: p + "/process/instanceandevents", Query: url.Values{"deleteGeneratedElements": {"false"}},
	}, update)
}

// UpdateDataValues implements API: PUT instances/{id}/datavalues with {"values":{...}}.
func (c *Client) UpdateDataValues(ctx context.Context, instanceID string, values map[string]string) (*instance.Instance, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return nil, err
	}
	return c.instanceJSON(ctx, "update data values", httpx.Request{Method: http.MethodPut, Path: p + "/datavalues"},
		instance.DataValues{Values: values})
}

// UpdatePresentationTexts implements API: PUT instances/{id}/presentationtexts with {"texts":{...}}.
func (c *Client) UpdatePresentationTexts(ctx context.Context, instanceID string, texts map[string]string) (*instance.Instance, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return nil, err
	}
	return c.instanceJSON(ctx, "update presentation texts", httpx.Request{Method: http.MethodPut, Path: p + "/presentationtexts"},
		instance.PresentationTexts{Texts: texts})
}

// CreateData implements API: POST instances/{id}/data?dataType={t}[&generatedFromTask={task}], body = the bytes,
// Content-Type = contentType, Content-Disposition when a file name is given. 201 DataElement. Not retried.
func (c *Client) CreateData(ctx context.Context, instanceID, dataType, contentType string, body []byte, opts DataOptions) (*instance.DataElement, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return nil, err
	}
	if dataType == "" || contentType == "" {
		return nil, errors.New("storage create data: data type and content type are required")
	}
	q := url.Values{"dataType": {dataType}}
	if opts.GeneratedFromTask != "" {
		q.Set("generatedFromTask", opts.GeneratedFromTask)
	}
	return c.sendData(ctx, "create data", http.MethodPost, p+"/data", q, contentType, body, opts)
}

// ReplaceData implements API: PUT instances/{id}/data/{dataId}, body = the bytes. 200 DataElement.
func (c *Client) ReplaceData(ctx context.Context, instanceID, dataID, contentType string, body []byte, opts DataOptions) (*instance.DataElement, error) {
	p, err := dataPath(instanceID, dataID)
	if err != nil {
		return nil, err
	}
	if contentType == "" {
		return nil, errors.New("storage replace data: content type is required")
	}
	return c.sendData(ctx, "replace data", http.MethodPut, p, nil, contentType, body, opts)
}

func (c *Client) sendData(ctx context.Context, what, method, path string, q url.Values, contentType string, body []byte, opts DataOptions) (*instance.DataElement, error) {
	h, err := c.header(ctx)
	if err != nil {
		return nil, err
	}
	h.Set("Content-Type", contentType)
	if opts.Filename != "" {
		h.Set("Content-Disposition", ContentDisposition(opts.Filename))
	}
	if body == nil {
		body = []byte{}
	}
	var out instance.DataElement
	if _, err := c.http.DoJSON(ctx, httpx.Request{Method: method, Path: path, Query: q, Header: h, Body: body}, nil, &out); err != nil {
		return nil, fmt.Errorf("storage %s: %w", what, err)
	}
	return &out, nil
}

// ContentDisposition returns the Content-Disposition header value that makes Storage store name as the file
// name of a data element.
//
// Storage URL-decodes the name it reads from the header (DataElementHelper.GetStream and DataController,
// HttpUtility.UrlDecode, which also turns '+' into a space), after Microsoft.Net.Http.Headers has read it from
// filename*= (RFC 5987, percent-decoded once) or filename= (taken as written, quotes stripped but backslash
// escapes kept). So the plain RFC 6266 form that mime.FormatMediaType produces is lossy for names with '+',
// '%' sequences or quotes ("a+b.pdf" is stored as "a b.pdf", "100%25.pdf" as "100%.pdf", a quote as \"). The
// name is therefore percent-encoded here, everything but the unreserved characters A-Z a-z 0-9 - _ . ~ (so
// non-ASCII as UTF-8 bytes), which is a plain token that needs no quoting or escaping, and one UrlDecode
// restores the name exactly.
func ContentDisposition(name string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	b.WriteString("attachment; filename=")
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_', c == '.', c == '~':
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}

// GetData implements API: GET instances/{id}/data/{dataId}.
func (c *Client) GetData(ctx context.Context, instanceID, dataID string) (*DataContent, error) {
	p, err := dataPath(instanceID, dataID)
	if err != nil {
		return nil, err
	}
	h, err := c.header(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(ctx, httpx.Request{Method: http.MethodGet, Path: p, Header: h})
	if err != nil {
		return nil, fmt.Errorf("storage get data: %w", err)
	}
	return &DataContent{
		Bytes:         resp.Body,
		ContentType:   resp.Header.Get("Content-Type"),
		BlobVersionID: strings.Trim(resp.Header.Get("ETag"), `"`),
	}, nil
}

// UpdateDataElement implements API: PUT instances/{id}/dataelements/{dataId} with the element as JSON. Like
// ReplaceData it is a PUT and may be retried: repeating it sets the same values.
func (c *Client) UpdateDataElement(ctx context.Context, instanceID string, el instance.DataElement) (*instance.DataElement, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return nil, err
	}
	if !guid.Valid(el.ID) {
		return nil, fmt.Errorf("storage update data element: data element id %q is not a guid", el.ID)
	}
	h, err := c.header(ctx)
	if err != nil {
		return nil, err
	}
	var out instance.DataElement
	if _, err := c.http.DoJSON(ctx, httpx.Request{Method: http.MethodPut, Path: p + "/dataelements/" + el.ID, Header: h}, el, &out); err != nil {
		return nil, fmt.Errorf("storage update data element: %w", err)
	}
	return &out, nil
}

// DeleteData implements API: DELETE instances/{id}/data/{dataId}?delay={bool}. Not retried.
func (c *Client) DeleteData(ctx context.Context, instanceID, dataID string, delay bool) error {
	p, err := dataPath(instanceID, dataID)
	if err != nil {
		return err
	}
	h, err := c.header(ctx)
	if err != nil {
		return err
	}
	_, err = c.http.Do(ctx, httpx.Request{
		Method: http.MethodDelete, Path: p, Query: url.Values{"delay": {strconv.FormatBool(delay)}}, Header: h, NoRetry: true,
	})
	if err != nil {
		return fmt.Errorf("storage delete data: %w", err)
	}
	return nil
}

// instancePath returns "instances/{partyId}/{guid}" after checking the id has that shape, so that an id built
// from request input cannot add path segments.
func instancePath(instanceID string) (string, error) {
	party, id, err := instance.SplitID(instanceID)
	if err != nil {
		return "", fmt.Errorf("storage: %w", err)
	}
	if !guid.Valid(id) {
		return "", fmt.Errorf("storage: instance id %q does not end in a guid", instanceID)
	}
	return "instances/" + strconv.Itoa(party) + "/" + id, nil
}

func dataPath(instanceID, dataID string) (string, error) {
	p, err := instancePath(instanceID)
	if err != nil {
		return "", err
	}
	if !guid.Valid(dataID) {
		return "", fmt.Errorf("storage: data id %q is not a guid", dataID)
	}
	return p + "/data/" + dataID, nil
}
