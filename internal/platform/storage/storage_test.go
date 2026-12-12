package storage_test

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/storage"
)

const (
	iid = "530001/7f594f26-e3c7-4334-8683-902b338a9dcd"
	did = "de09c372-b082-4aab-8d78-de26239e9c4c"
)

type recorded struct {
	method, path, query, body string
	header                    http.Header
}

type stub struct {
	status      int
	contentType string
	body        string
	respHeader  http.Header
}

func serve(t *testing.T, s stub) (*storage.Client, *[]recorded) {
	t.Helper()
	var mu sync.Mutex
	var got []recorded
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got = append(got, recorded{r.Method, r.URL.Path, r.URL.RawQuery, string(b), r.Header.Clone()})
		mu.Unlock()
		for k, v := range s.respHeader {
			w.Header()[k] = v
		}
		if s.contentType != "" {
			w.Header().Set("Content-Type", s.contentType)
		}
		w.WriteHeader(s.status)
		_, _ = w.Write([]byte(s.body))
	}))
	t.Cleanup(srv.Close)
	c, err := storage.New(storage.Options{
		BaseURL: srv.URL + "/storage/api/v1", SubscriptionKey: "subkey",
		HTTP: []httpx.Option{httpx.WithRetries(0)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return c, &got
}

const (
	instJSON = `{"id":"530001/7f594f26-e3c7-4334-8683-902b338a9dcd","org":"ttd","appId":"ttd/go-form-app","instanceOwner":{"partyId":"530001"},"data":[]}`
	elemJSON = `{"id":"de09c372-b082-4aab-8d78-de26239e9c4c","dataType":"skjema","contentType":"application/json","size":14,"isRead":true,"locked":false}`
)

func ctxWithToken() context.Context { return storage.WithUserToken(context.Background(), "USER-JWT") }

// Every call must carry the user's bearer token, the subscription key and the .NET Accept header, and no
// PlatformAccessToken (the .NET Storage clients send none).
func assertCommonHeaders(t *testing.T, r recorded) {
	t.Helper()
	if got := r.header.Get("Authorization"); got != "Bearer USER-JWT" {
		t.Errorf("Authorization = %q", got)
	}
	if got := r.header.Get("Ocp-Apim-Subscription-Key"); got != "subkey" {
		t.Errorf("subscription key = %q", got)
	}
	if got := r.header.Get("Accept"); got != "application/json, application/xml" {
		t.Errorf("Accept = %q", got)
	}
	if got := r.header.Get("PlatformAccessToken"); got != "" {
		t.Errorf("PlatformAccessToken = %q, want none", got)
	}
}

func TestCalls(t *testing.T) {
	flow := 2
	tests := []struct {
		name        string
		call        func(c *storage.Client) error
		resp        stub
		wantMethod  string
		wantPath    string
		wantQuery   string
		wantBody    string // exact JSON string, or "" for no body
		wantCT      string
		wantHeaders map[string]string
	}{
		{
			name: "create instance",
			call: func(c *storage.Client) error {
				in, err := c.CreateInstance(ctxWithToken(), "ttd", "go-form-app", instance.Instance{
					InstanceOwner: instance.InstanceOwner{PartyID: "530001"},
					Process:       &instance.ProcessState{StartEvent: "StartEvent_1", CurrentTask: &instance.ProcessElementInfo{Flow: &flow, ElementID: "Task_1"}},
				})
				if err == nil && in.ID != iid {
					t.Errorf("instance = %+v", in)
				}
				return err
			},
			resp:       stub{status: 201, contentType: "application/json", body: instJSON},
			wantMethod: "POST", wantPath: "/storage/api/v1/instances", wantQuery: "appId=ttd%2Fgo-form-app",
			wantBody: `{"instanceOwner":{"partyId":"530001"},"process":{"currentTask":{"flow":2,"elementId":"Task_1"},"startEvent":"StartEvent_1"}}`,
			wantCT:   "application/json",
		},
		{
			name: "get instance",
			call: func(c *storage.Client) error {
				in, err := c.GetInstance(ctxWithToken(), iid)
				if err == nil && in.Org != "ttd" {
					t.Errorf("instance = %+v", in)
				}
				return err
			},
			resp:       stub{status: 200, contentType: "application/json", body: instJSON},
			wantMethod: "GET", wantPath: "/storage/api/v1/instances/" + iid,
		},
		{
			name: "active instances",
			call: func(c *storage.Client) error {
				list, err := c.ActiveInstances(ctxWithToken(), "ttd", "go-form-app", 530001)
				if err == nil && len(list) != 1 {
					t.Errorf("list = %v", list)
				}
				return err
			},
			resp:       stub{status: 200, contentType: "application/json", body: `{"count":1,"next":null,"instances":[` + instJSON + `]}`},
			wantMethod: "GET", wantPath: "/storage/api/v1/instances",
			wantQuery: "appId=ttd%2Fgo-form-app&instanceOwner.partyId=530001&status.isArchived=false&status.isSoftDeleted=false",
		},
		{
			name:       "delete instance soft",
			call:       func(c *storage.Client) error { _, err := c.DeleteInstance(ctxWithToken(), iid, false); return err },
			resp:       stub{status: 200, contentType: "application/json", body: instJSON},
			wantMethod: "DELETE", wantPath: "/storage/api/v1/instances/" + iid, wantQuery: "hard=false",
		},
		{
			name:       "delete instance hard",
			call:       func(c *storage.Client) error { _, err := c.DeleteInstance(ctxWithToken(), iid, true); return err },
			resp:       stub{status: 200, contentType: "application/json", body: instJSON},
			wantMethod: "DELETE", wantPath: "/storage/api/v1/instances/" + iid, wantQuery: "hard=true",
		},
		{
			name: "update process",
			call: func(c *storage.Client) error {
				_, err := c.UpdateProcess(ctxWithToken(), iid, instance.ProcessState{StartEvent: "StartEvent_1"})
				return err
			},
			resp:       stub{status: 200, contentType: "application/json", body: instJSON},
			wantMethod: "PUT", wantPath: "/storage/api/v1/instances/" + iid + "/process", wantQuery: "deleteGeneratedElements=false",
			wantBody: `{"startEvent":"StartEvent_1"}`, wantCT: "application/json",
		},
		{
			name: "update process and events stamps instance id on events",
			call: func(c *storage.Client) error {
				_, err := c.UpdateProcessAndEvents(ctxWithToken(), iid, instance.ProcessStateUpdate{
					State:  &instance.ProcessState{StartEvent: "StartEvent_1"},
					Events: []instance.InstanceEvent{{EventType: "process_StartEvent", ProcessInfo: &instance.ProcessState{StartEvent: "StartEvent_1"}}},
				})
				return err
			},
			resp:       stub{status: 200, contentType: "application/json", body: instJSON},
			wantMethod: "PUT", wantPath: "/storage/api/v1/instances/" + iid + "/process/instanceandevents", wantQuery: "deleteGeneratedElements=false",
			wantBody: `{"state":{"startEvent":"StartEvent_1"},"events":[{"instanceId":"` + iid + `","eventType":"process_StartEvent","processInfo":{"startEvent":"StartEvent_1"}}]}`, wantCT: "application/json",
		},
		{
			name: "update data values",
			call: func(c *storage.Client) error {
				_, err := c.UpdateDataValues(ctxWithToken(), iid, map[string]string{"k": "v"})
				return err
			},
			resp:       stub{status: 200, contentType: "application/json", body: instJSON},
			wantMethod: "PUT", wantPath: "/storage/api/v1/instances/" + iid + "/datavalues", wantBody: `{"values":{"k":"v"}}`, wantCT: "application/json",
		},
		{
			name: "update presentation texts",
			call: func(c *storage.Client) error {
				_, err := c.UpdatePresentationTexts(ctxWithToken(), iid, map[string]string{"t": "x"})
				return err
			},
			resp:       stub{status: 200, contentType: "application/json", body: instJSON},
			wantMethod: "PUT", wantPath: "/storage/api/v1/instances/" + iid + "/presentationtexts", wantBody: `{"texts":{"t":"x"}}`, wantCT: "application/json",
		},
		{
			name: "create data",
			call: func(c *storage.Client) error {
				el, err := c.CreateData(ctxWithToken(), iid, "skjema", "application/json", []byte(`{"navn":"Ola"}`), storage.DataOptions{})
				if err == nil && (el.ID != did || el.Size != 14) {
					t.Errorf("element = %+v", el)
				}
				return err
			},
			resp:       stub{status: 201, contentType: "application/json", body: elemJSON},
			wantMethod: "POST", wantPath: "/storage/api/v1/instances/" + iid + "/data", wantQuery: "dataType=skjema",
			wantBody: `{"navn":"Ola"}`, wantCT: "application/json",
		},
		{
			name: "create data with file name and generating task",
			call: func(c *storage.Client) error {
				_, err := c.CreateData(ctxWithToken(), iid, "ref-data-as-pdf", "application/pdf", []byte("%PDF"),
					storage.DataOptions{Filename: "kvittering.pdf", GeneratedFromTask: "Task_1"})
				return err
			},
			resp:       stub{status: 201, contentType: "application/json", body: elemJSON},
			wantMethod: "POST", wantPath: "/storage/api/v1/instances/" + iid + "/data", wantQuery: "dataType=ref-data-as-pdf&generatedFromTask=Task_1",
			wantBody: "%PDF", wantCT: "application/pdf",
			wantHeaders: map[string]string{"Content-Disposition": `attachment; filename=kvittering.pdf`},
		},
		{
			name: "create data with non-ascii file name",
			call: func(c *storage.Client) error {
				_, err := c.CreateData(ctxWithToken(), iid, "vedlegg", "text/plain", []byte("x"), storage.DataOptions{Filename: "søknad.txt"})
				return err
			},
			resp:       stub{status: 201, contentType: "application/json", body: elemJSON},
			wantMethod: "POST", wantPath: "/storage/api/v1/instances/" + iid + "/data", wantQuery: "dataType=vedlegg",
			wantBody: "x", wantCT: "text/plain",
			wantHeaders: map[string]string{"Content-Disposition": `attachment; filename=s%C3%B8knad.txt`},
		},
		{
			name: "update data element",
			call: func(c *storage.Client) error {
				out, err := c.UpdateDataElement(ctxWithToken(), iid, instance.DataElement{
					ID: did, InstanceGUID: "7f594f26-e3c7-4334-8683-902b338a9dcd", DataType: "vedlegg", Tags: []string{"a"}, IsRead: true,
				})
				if err == nil && out.ID != did {
					t.Errorf("out = %+v", out)
				}
				return err
			},
			resp:       stub{status: 200, contentType: "application/json", body: elemJSON},
			wantMethod: "PUT", wantPath: "/storage/api/v1/instances/" + iid + "/dataelements/" + did,
			wantBody: `{"id":"` + did + `","instanceGuid":"7f594f26-e3c7-4334-8683-902b338a9dcd","dataType":"vedlegg","tags":["a"],"size":0,"locked":false,"isRead":true}`,
			wantCT:   "application/json",
		},
		{
			name: "get data",
			call: func(c *storage.Client) error {
				d, err := c.GetData(ctxWithToken(), iid, did)
				if err == nil && (string(d.Bytes) != `{"navn":"Ola"}` || d.ContentType != "application/json" || d.BlobVersionID != "AaJWH1") {
					t.Errorf("content = %+v", d)
				}
				return err
			},
			resp:       stub{status: 200, contentType: "application/json", body: `{"navn":"Ola"}`, respHeader: http.Header{"Etag": {`"AaJWH1"`}}},
			wantMethod: "GET", wantPath: "/storage/api/v1/instances/" + iid + "/data/" + did,
		},
		{
			name: "replace data",
			call: func(c *storage.Client) error {
				_, err := c.ReplaceData(ctxWithToken(), iid, did, "application/json", []byte(`{"navn":"Kari"}`), storage.DataOptions{})
				return err
			},
			resp:       stub{status: 200, contentType: "application/json", body: elemJSON},
			wantMethod: "PUT", wantPath: "/storage/api/v1/instances/" + iid + "/data/" + did,
			wantBody: `{"navn":"Kari"}`, wantCT: "application/json",
		},
		{
			name:       "delete data",
			call:       func(c *storage.Client) error { return c.DeleteData(ctxWithToken(), iid, did, false) },
			resp:       stub{status: 200, contentType: "application/json", body: elemJSON},
			wantMethod: "DELETE", wantPath: "/storage/api/v1/instances/" + iid + "/data/" + did, wantQuery: "delay=false",
		},
		{
			name:       "delete data delayed",
			call:       func(c *storage.Client) error { return c.DeleteData(ctxWithToken(), iid, did, true) },
			resp:       stub{status: 200, contentType: "application/json", body: elemJSON},
			wantMethod: "DELETE", wantPath: "/storage/api/v1/instances/" + iid + "/data/" + did, wantQuery: "delay=true",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, got := serve(t, tc.resp)
			if err := tc.call(c); err != nil {
				t.Fatal(err)
			}
			if len(*got) != 1 {
				t.Fatalf("%d requests", len(*got))
			}
			r := (*got)[0]
			if r.method != tc.wantMethod || r.path != tc.wantPath || r.query != tc.wantQuery {
				t.Errorf("request = %s %s?%s, want %s %s?%s", r.method, r.path, r.query, tc.wantMethod, tc.wantPath, tc.wantQuery)
			}
			if tc.wantBody == "" && r.body != "" {
				t.Errorf("body = %q, want none", r.body)
			}
			if tc.wantBody != "" && !sameBody(r.body, tc.wantBody) {
				t.Errorf("body = %q, want %q", r.body, tc.wantBody)
			}
			if tc.wantCT != "" && r.header.Get("Content-Type") != tc.wantCT {
				t.Errorf("Content-Type = %q, want %q", r.header.Get("Content-Type"), tc.wantCT)
			}
			for k, v := range tc.wantHeaders {
				if got := r.header.Get(k); got != v {
					t.Errorf("%s = %q, want %q", k, got, v)
				}
			}
			assertCommonHeaders(t, r)
		})
	}
}

// sameBody compares JSON bodies regardless of property order.
func sameBody(got, want string) bool {
	if got == want {
		return true
	}
	if !strings.HasPrefix(want, "{") {
		return false
	}
	return normalise(got) == normalise(want)
}

func normalise(s string) string {
	var v any
	if err := jsonUnmarshal([]byte(s), &v); err != nil {
		return s
	}
	b, _ := jsonMarshal(v)
	return string(b)
}

func TestQueryFollowsNextLinksUsingOnlyTheirQuery(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path+"?"+r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("continuationToken") == "" {
			// A public host that this client cannot reach must not be followed.
			_, _ = w.Write([]byte(`{"count":1,"next":"https://platform.example.invalid/storage/api/v1/instances?appId=ttd%2Fa&continuationToken=%7B%22t%22%3A1%7D","instances":[` + instJSON + `]}`))
			return
		}
		_, _ = w.Write([]byte(`{"count":1,"next":null,"instances":[` + instJSON + `]}`))
	}))
	defer srv.Close()
	c, _ := storage.New(storage.Options{BaseURL: srv.URL + "/storage/api/v1/"})
	got, err := c.QueryInstances(ctxWithToken(), url.Values{"appId": {"ttd/a"}})
	if err != nil || len(got) != 2 {
		t.Fatalf("got %d instances, err %v", len(got), err)
	}
	want := []string{
		"/storage/api/v1/instances?appId=ttd%2Fa",
		"/storage/api/v1/instances?appId=ttd%2Fa&continuationToken=%7B%22t%22%3A1%7D",
	}
	if strings.Join(calls, "|") != strings.Join(want, "|") {
		t.Errorf("calls = %v", calls)
	}
}

func TestTokenResolution(t *testing.T) {
	tests := []struct {
		name    string
		ctx     context.Context
		fromCtx func(context.Context) (string, bool)
		want    string
		wantErr error
	}{
		{"explicit token", storage.WithUserToken(context.Background(), "A"), nil, "Bearer A", nil},
		{"explicit wins over resolver", storage.WithUserToken(context.Background(), "A"), func(context.Context) (string, bool) { return "B", true }, "Bearer A", nil},
		{"resolver", context.Background(), func(context.Context) (string, bool) { return "B", true }, "Bearer B", nil},
		{"none", context.Background(), nil, "", storage.ErrNoToken},
		{"resolver without token", context.Background(), func(context.Context) (string, bool) { return "", false }, "", storage.ErrNoToken},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var seen string
			var n int
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				n++
				seen = r.Header.Get("Authorization")
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(instJSON))
			}))
			defer srv.Close()
			c, _ := storage.New(storage.Options{BaseURL: srv.URL, TokenFromContext: tc.fromCtx})
			_, err := c.GetInstance(tc.ctx, iid)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil && n != 0 {
				t.Error("request sent without a token")
			}
			if seen != tc.want {
				t.Errorf("Authorization = %q, want %q", seen, tc.want)
			}
		})
	}
}

func TestPlatformAccessTokenOption(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get("PlatformAccessToken"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(instJSON))
	}))
	defer srv.Close()
	n := 0
	c, _ := storage.New(storage.Options{BaseURL: srv.URL, PlatformAccessToken: func() (string, error) { n++; return "PAT" + string(rune('0'+n)), nil }})
	_, _ = c.GetInstance(ctxWithToken(), iid)
	_, _ = c.GetInstance(ctxWithToken(), iid)
	if strings.Join(seen, ",") != "PAT1,PAT2" {
		t.Errorf("seen = %v", seen)
	}

	bad, _ := storage.New(storage.Options{BaseURL: srv.URL, PlatformAccessToken: func() (string, error) { return "", errors.New("no cert") }})
	if _, err := bad.GetInstance(ctxWithToken(), iid); err == nil || !strings.Contains(err.Error(), "no cert") {
		t.Errorf("err = %v", err)
	}
}

func TestErrorsCarryStatusAndBody(t *testing.T) {
	tests := []struct {
		name   string
		stub   stub
		status int
		want   string
	}{
		{"not found text", stub{status: 404, contentType: "text/plain", body: "Unable to find instance"}, 404, "Unable to find instance"},
		{"forbidden empty", stub{status: 403}, 403, "403 Forbidden"},
		{"problem", stub{status: 409, contentType: "application/problem+json", body: `{"title":"Conflict","detail":"Process is already started"}`}, 409, "Process is already started"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := serve(t, tc.stub)
			_, err := c.GetInstance(ctxWithToken(), iid)
			if httpx.StatusOf(err) != tc.status || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "storage get instance") {
				t.Errorf("err = %v (status %d)", err, httpx.StatusOf(err))
			}
		})
	}
}

func TestInvalidIDsNeverReachTheServer(t *testing.T) {
	c, got := serve(t, stub{status: 200, contentType: "application/json", body: instJSON})
	ctx := ctxWithToken()
	bad := []struct {
		name string
		call func() error
	}{
		{"no slash", func() error { _, err := c.GetInstance(ctx, "abc"); return err }},
		{"party not a number", func() error { _, err := c.GetInstance(ctx, "x/"+did); return err }},
		{"guid with path", func() error { _, err := c.GetInstance(ctx, "1/../../etc"); return err }},
		{"data id with path", func() error { _, err := c.GetData(ctx, iid, "../x"); return err }},
		{"delete data bad id", func() error { return c.DeleteData(ctx, iid, "x", false) }},
		{"update data element bad id", func() error { _, err := c.UpdateDataElement(ctx, iid, instance.DataElement{ID: "../x"}); return err }},
		{"create without org", func() error { _, err := c.CreateInstance(ctx, "", "a", instance.Instance{}); return err }},
		{"create data without type", func() error {
			_, err := c.CreateData(ctx, iid, "", "application/json", nil, storage.DataOptions{})
			return err
		}},
		{"replace data without content type", func() error { _, err := c.ReplaceData(ctx, iid, did, "", nil, storage.DataOptions{}); return err }},
	}
	for _, tc := range bad {
		if err := tc.call(); err == nil {
			t.Errorf("%s: want error", tc.name)
		}
	}
	if len(*got) != 0 {
		t.Errorf("%d requests reached the server", len(*got))
	}
}

// Storage URL-decodes the file name once after reading the header, so the name must survive that: '+', '%',
// quotes, spaces and non-ASCII are percent-encoded and nothing else is.
func TestContentDispositionRoundTripsThroughStorageDecoding(t *testing.T) {
	tests := []struct{ name, want string }{
		{"kvittering.pdf", "attachment; filename=kvittering.pdf"},
		{"a+b.pdf", "attachment; filename=a%2Bb.pdf"},
		{"100%.pdf", "attachment; filename=100%25.pdf"},
		{"a%41.pdf", "attachment; filename=a%2541.pdf"},
		{"my file.pdf", "attachment; filename=my%20file.pdf"},
		{"æøå.pdf", "attachment; filename=%C3%A6%C3%B8%C3%A5.pdf"},
		{`say "hi"\.txt`, "attachment; filename=say%20%22hi%22%5C.txt"},
		{"a;b=c\r\n.txt", "attachment; filename=a%3Bb%3Dc%0D%0A.txt"},
	}
	for _, tc := range tests {
		got := storage.ContentDisposition(tc.name)
		if got != tc.want {
			t.Errorf("ContentDisposition(%q) = %q, want %q", tc.name, got, tc.want)
		}
		_, params, err := mime.ParseMediaType(got)
		if err != nil {
			t.Errorf("%q: %v", got, err)
			continue
		}
		if dec, err := url.QueryUnescape(params["filename"]); err != nil || dec != tc.name {
			t.Errorf("%q: Storage would store %q (%v), want %q", got, dec, err, tc.name)
		}
	}
}

func TestRetriesGetButNotPost(t *testing.T) {
	var gets, posts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			gets++
			if gets == 1 {
				w.WriteHeader(503)
				return
			}
		} else {
			posts++
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(instJSON))
	}))
	defer srv.Close()
	c, _ := storage.New(storage.Options{BaseURL: srv.URL, HTTP: []httpx.Option{httpx.WithBackoff(time.Millisecond)}})
	if _, err := c.GetInstance(ctxWithToken(), iid); err != nil || gets != 2 {
		t.Errorf("GET: err %v after %d attempts", err, gets)
	}
	if _, err := c.CreateInstance(ctxWithToken(), "ttd", "a", instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: "1"}}); err == nil || posts != 1 {
		t.Errorf("POST: err %v after %d attempts", err, posts)
	}
}

func TestNewRejectsBadBaseURL(t *testing.T) {
	if _, err := storage.New(storage.Options{BaseURL: "not a url"}); err == nil {
		t.Error("want error")
	}
}

func TestQueryStopsAtPageLimitWithTypedError(t *testing.T) {
	var pages int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":1,"next":"http://x/instances?continuationToken=` + strconv.Itoa(pages) + `","instances":[` + instJSON + `]}`))
	}))
	defer srv.Close()
	c, _ := storage.New(storage.Options{BaseURL: srv.URL + "/storage/api/v1/", MaxPages: 3})
	got, err := c.QueryInstances(ctxWithToken(), url.Values{"appId": {"ttd/a"}})
	var limit *storage.PageLimitError
	if !errors.As(err, &limit) || limit.Limit != 3 || got != nil || pages != 3 {
		t.Fatalf("got %d instances, %d pages, err %v", len(got), pages, err)
	}
}

func TestQueryDefaultPageLimitIsHundred(t *testing.T) {
	var pages int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":0,"next":"http://x/instances?continuationToken=` + strconv.Itoa(pages) + `","instances":[]}`))
	}))
	defer srv.Close()
	c, _ := storage.New(storage.Options{BaseURL: srv.URL + "/storage/api/v1/"})
	_, err := c.QueryInstances(ctxWithToken(), nil)
	if err == nil || pages != storage.DefaultMaxPages {
		t.Fatalf("pages %d, err %v", pages, err)
	}
}

func TestQueryStopsWhenNextLinkRepeats(t *testing.T) {
	var pages int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pages++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":0,"next":"http://x/instances?continuationToken=same","instances":[]}`))
	}))
	defer srv.Close()
	c, _ := storage.New(storage.Options{BaseURL: srv.URL + "/storage/api/v1/"})
	_, err := c.QueryInstances(ctxWithToken(), nil)
	if !errors.Is(err, storage.ErrNextLinkRepeated) || pages != 2 {
		t.Fatalf("pages %d, err %v", pages, err)
	}
}
