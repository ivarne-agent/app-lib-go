package api_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/auth"
	"altinn.studio/app-lib-go/internal/auth/authtest"
	"altinn.studio/app-lib-go/internal/authorization"
	"altinn.studio/app-lib-go/internal/config"
	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
	"altinn.studio/app-lib-go/internal/platform/pdf"
	"altinn.studio/app-lib-go/internal/platform/profile"
	"altinn.studio/app-lib-go/internal/platform/register"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/platform/storage/storagetest"
	"altinn.studio/app-lib-go/internal/platform/workflowengine"
	"altinn.studio/app-lib-go/internal/workflow"
)

// procBase is the path of the process fixture app (testdata/process-app, metadata id ttd/go-process-app).
const procBase = "/ttd/go-process-app"

// orgToken is what the fake service owner token source hands out: distinctive, so that the recorded Storage calls
// show which ones acted as the service owner.
const orgToken = "ORG-TOKEN-service-owner-ttd-991825827"

// testCodes is the localtest WorkflowEngineCallback code (design/process.md 2.6).
var testCodes = workflow.StaticCodes(workflow.AppCode{ID: "local-dev", Code: "LOCAL-DEV-ONLY-workflow-engine-callback-secret",
	IssuedAt: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), ExpiresAt: time.Date(2999, 1, 1, 0, 0, 0, 0, time.UTC)})

type fakeOrgToken struct{}

func (fakeOrgToken) Token(context.Context) (string, error) { return orgToken, nil }

// fakePDF records the generator requests and answers a tiny PDF, or err when set.
type fakePDF struct {
	mu   sync.Mutex
	reqs []pdf.Request
	err  error
}

func (f *fakePDF) Generate(_ context.Context, r pdf.Request) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reqs = append(f.reqs, r)
	if f.err != nil {
		return nil, f.err
	}
	return []byte("%PDF-1.4 fake receipt"), nil
}

func (f *fakePDF) requests() []pdf.Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.reqs)
}

func (f *fakePDF) fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// engineSpy is the fake engine with Resume handed on to the driver, which runs the resumed workflow again.
type engineSpy struct {
	*workflowengine.Fake
	d *driver
}

func (e engineSpy) Resume(ctx context.Context, org, app, id string, cascade bool) error {
	if err := e.Fake.Resume(ctx, org, app, id, cascade); err != nil {
		return err
	}
	e.d.resume(id)
	return nil
}

// procEnv is the process fixture app with fake Storage, engine (driven in process by driver), PDP, PDF generator
// and service owner token.
type procEnv struct {
	t       *testing.T
	handler http.Handler
	store   *storagetest.Fake
	eng     *workflowengine.Fake
	authz   *authorization.Fake
	reg     *register.Fake
	pdf     *fakePDF
	drv     *driver
	files   *appfiles.Files
	userTok string
	// soTok is a service owner token (serviceOwnerClaims) the app accepts: what the PDF generator's browser sends.
	soTok string

	xsrfOnce    sync.Once
	xsrfCookies []*http.Cookie
	xsrfHeader  string

	// loose relaxes the token check to "the user's or the org's" while requests run concurrently.
	loose atomic.Bool
}

type procOpts struct {
	environ []string
	// metadata changes the application metadata before the app is loaded; files replace or add files in App/.
	metadata func(map[string]any)
	files    map[string]string
	// log receives the app's log at debug level; nil discards it.
	log         io.Writer
	waitTimeout time.Duration
	// noAuthorizer starts the app without a PDP.
	noAuthorizer bool
	// stepOverride is Deps.StepOverride.
	stepOverride func(instanceGUID, commandKey string) (json.RawMessage, time.Duration)
}

// processFS is testdata/process-app with the metadata patched and files replaced.
func processFS(t *testing.T, patch func(map[string]any), files map[string]string) fs.FS {
	t.Helper()
	base := os.DirFS("testdata/process-app")
	replaced := map[string][]byte{}
	for name, content := range files {
		replaced["App/"+name] = []byte(content)
	}
	if patch != nil {
		raw, err := fs.ReadFile(base, metadataPath)
		if err != nil {
			t.Fatal(err)
		}
		var meta map[string]any
		if err := json.Unmarshal(raw, &meta); err != nil {
			t.Fatal(err)
		}
		patch(meta)
		raw, _ = json.Marshal(meta)
		replaced[metadataPath] = raw
	}
	return overlay{FS: base, files: replaced}
}

func newProcEnv(t *testing.T, o procOpts) *procEnv {
	t.Helper()
	idp := authtest.New(t)
	e := &procEnv{t: t, store: storagetest.New(), eng: workflowengine.NewFake(), authz: authorization.NewFake(), pdf: &fakePDF{}}
	e.store.RequireToken = true
	e.store.TokenFromContext = auth.TokenFromContext
	cfg, err := config.FromEnv(append([]string{
		"ASPNETCORE_ENVIRONMENT=Development",
		"AppSettings__OpenIdWellKnownEndpoint=" + idp.WellKnown(),
		"PlatformSettings__ApiAuthenticationEndpoint=http://platform.test/authentication/api/v1/",
		"GeneralSettings__HostName=local.altinn.cloud",
		"GeneralSettings__ExternalAppBaseUrl=http://local.altinn.cloud:8000/{org}/{app}/",
	}, o.environ...))
	if err != nil {
		t.Fatal(err)
	}
	if e.files, err = appfiles.Load(processFS(t, o.metadata, o.files), "App"); err != nil {
		t.Fatal(err)
	}
	e.userTok = idp.Token(t, authtest.UserClaims(time.Now().Add(time.Hour), map[string]any{
		"urn:altinn:userid": "30001", "urn:altinn:partyid": "530001", "urn:altinn:username": "gunnar"}))
	e.soTok = idp.Token(t, authtest.UserClaims(time.Now().Add(time.Hour), serviceOwnerClaims))

	// The test user of the capture: Gunnar Skjema, user 30001, party 530001.
	owner := &register.Party{PartyID: 530001, PartyUUID: new("00000000-0000-0000-0000-000000530001"), PartyTypeName: register.PartyTypePerson,
		SSN: new("01019050188"), Name: "Gunnar Skjema", ChildParties: []register.Party{}}
	logOut := io.Discard
	if o.log != nil {
		logOut = o.log
	}
	e.drv = newDriver(e)
	e.eng.OnEnqueue = e.drv.onEnqueue
	wait := o.waitTimeout
	if wait == 0 {
		wait = 5 * time.Second
	}
	// 530002 (Gro Tester) is someone else's party: a real Register refuses it on GET parties/{id} (401) and serves it on
	// the unchecked party list, which is what the app must use.
	other := &register.Party{PartyID: 530002, PartyUUID: new("00000000-0000-0000-0000-000000530002"), PartyTypeName: register.PartyTypePerson,
		SSN: new("01019050269"), Name: "Gro Tester", ChildParties: []register.Party{}}
	e.reg = register.NewFake(owner, new(digdirParty()), other)
	e.reg.Checked = map[int]bool{530002: true}
	var authz authorization.Authorizer = e.authz
	if o.noAuthorizer {
		authz = nil
	}
	h, err := api.New(api.Deps{Config: cfg, Files: e.files, Validator: auth.NewValidator(cfg.OpenIDWellKnownEndpoint),
		Log: slog.New(slog.NewTextHandler(logOut, &slog.HandlerOptions{Level: slog.LevelDebug})), Storage: e.store,
		Register: e.reg, Parties: accessmanagement.NewFake(*owner),
		Profile: profile.NewFake(&profile.UserProfile{UserID: 30001, PartyID: 530001, Party: owner,
			ProfileSettingPreference: &profile.ProfileSettingPreference{Language: new("nb")}}),
		Engine: engineSpy{e.eng, e.drv}, Codes: testCodes, OrgToken: fakeOrgToken{}, PDF: e.pdf, Authorizer: authz,
		WaitTimeout: wait, StepOverride: o.stepOverride})
	if err != nil {
		t.Fatal(err)
	}
	e.handler = h
	e.drv.start()
	t.Cleanup(e.drv.stop)
	return e
}

// ctx is a context for the test's own Storage calls, as the user.
func (e *procEnv) ctx() context.Context {
	return storage.WithUserToken(context.Background(), e.userTok)
}

// orgCtx is a context for the test's own Storage calls, as the service owner.
func (e *procEnv) orgCtx() context.Context {
	return storage.WithUserToken(context.Background(), orgToken)
}

// do sends a browser request (cookie and XSRF pair) as the test user and checks the tokens of the Storage calls
// the request made itself (not those of the callbacks it caused, which the driver checks): the user's token, or
// the service owner's for the data reads of process/next (gateways and the callback state).
func (e *procEnv) do(method, path, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	r := httptest.NewRequest(method, procBase+path, rd)
	r.Host = "local.altinn.cloud:8000"
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: e.userTok})
	if method != http.MethodGet {
		cookies, header := e.xsrf()
		for _, c := range cookies {
			r.AddCookie(c)
		}
		r.Header.Set("X-XSRF-TOKEN", header)
	}
	w := httptest.NewRecorder()
	before := len(e.store.Record())
	e.handler.ServeHTTP(w, r)
	e.checkRequestTokens(method+" "+path, before, strings.Contains(path, "/process/next"))
	return w
}

func (e *procEnv) checkRequestTokens(what string, before int, processNext bool) {
	e.t.Helper()
	for i, c := range e.store.Record()[before:] {
		if e.drv.byCallback(before + i) {
			continue
		}
		switch {
		case c.Token == e.userTok:
		case c.Token == orgToken && (e.loose.Load() || processNext && c.Op == "GetData"):
		default:
			who := "none"
			if c.Token == orgToken {
				who = "the service owner's"
			} else if c.Token != "" {
				who = "another"
			}
			e.t.Errorf("%s: Storage call %s carried %s token", what, c.Op, who)
		}
	}
}

func (e *procEnv) xsrf() ([]*http.Cookie, string) {
	e.xsrfOnce.Do(func() {
		r := httptest.NewRequest(http.MethodGet, procBase+"/", nil)
		r.Host = "local.altinn.cloud:8000"
		r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: e.userTok})
		w := httptest.NewRecorder()
		e.handler.ServeHTTP(w, r)
		for _, ck := range w.Result().Cookies() {
			if ck.Name == "AS-XSRF-TOKEN" || ck.Name == "XSRF-TOKEN" {
				e.xsrfCookies = append(e.xsrfCookies, ck)
			}
			if ck.Name == "XSRF-TOKEN" {
				e.xsrfHeader = ck.Value
			}
		}
	})
	if e.xsrfHeader == "" {
		e.t.Error("the index page set no XSRF cookies")
	}
	return e.xsrfCookies, e.xsrfHeader
}

// instantiate creates an instance through the API and returns its guid and the id of its skjema element.
func (e *procEnv) instantiate() (string, string) {
	e.t.Helper()
	w := e.do(http.MethodPost, "/instances?instanceOwnerPartyId=530001&language=nb", "")
	if w.Code != http.StatusCreated {
		e.t.Fatalf("instantiate: %d %s", w.Code, w.Body)
	}
	resp := decode(e.t, w.Body.Bytes())
	return strings.TrimPrefix(resp["id"].(string), "530001/"), dataElementID(e.t, resp)
}

// fill replaces the stored form data of an element, as the user.
func (e *procEnv) fill(guid, el, content string) {
	e.t.Helper()
	if _, err := e.store.ReplaceData(e.ctx(), "530001/"+guid, el, "application/json", []byte(content), storage.DataOptions{}); err != nil {
		e.t.Fatal(err)
	}
}

// next is PUT process/next with returnInstance=true and the body ("" for none).
func (e *procEnv) next(guid, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	return e.do(http.MethodPut, "/instances/530001/"+guid+"/process/next?language=nb&returnInstance=true", body)
}

// mustNext is next that must answer 200; it returns the enriched instance.
func (e *procEnv) mustNext(guid, body string) map[string]any {
	e.t.Helper()
	w := e.next(guid, body)
	if w.Code != http.StatusOK {
		e.t.Fatalf("process/next %s: %d %s", body, w.Code, w.Body)
	}
	return decode(e.t, w.Body.Bytes())
}

// instance reads the stored instance and its versions as the service owner.
func (e *procEnv) instance(guid string) (*instance.Instance, storage.Versions) {
	e.t.Helper()
	in, v, err := e.store.GetInstanceVersioned(e.orgCtx(), "530001/"+guid)
	if err != nil {
		e.t.Fatal(err)
	}
	return in, v
}

// storedJSON is the stored content of a form data element, decoded.
func (e *procEnv) storedJSON(guid, el string) map[string]any {
	e.t.Helper()
	c, err := e.store.GetData(e.orgCtx(), "530001/"+guid, el)
	if err != nil {
		e.t.Fatal(err)
	}
	return decode(e.t, c.Bytes)
}

// captured loads a body from testdata/process-app/captured with the .NET app renamed to the Go app.
func captured(t *testing.T, name string) any {
	t.Helper()
	b, err := os.ReadFile("testdata/process-app/captured/" + name)
	if err != nil {
		t.Fatal(err)
	}
	b = bytes.ReplaceAll(b, []byte("dotnet-process-app"), []byte("go-process-app"))
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// tokenClaims decodes the claims of a JWT without verifying it.
func tokenClaims(t *testing.T, tok string) map[string]any {
	t.Helper()
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		t.Fatalf("not a JWT: %q", tok)
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	return decode(t, raw)
}

// --- the engine driver ---

// driverBase is the first executionReferenceTime the driver hands out; every enqueued workflow gets the next
// second, so that the stamps a test sees say which workflow made them.
var driverBase = time.Date(2026, 12, 12, 21, 27, 0, 0, time.UTC)

// wfRun is one enqueued workflow as the driver runs it.
type wfRun struct {
	id, collection string
	ctx            workflowengine.AppContext
	wf             workflowengine.Workflow
	stepIDs        []string // one per step, stable for retries
	ert            time.Time
	state          string // the input of the next step
	next           int    // the next step to run
	during         string // the callback in flight when it was enqueued ("" for a request)
}

// stepCall is one callback the driver made.
type stepCall struct {
	Workflow, WorkflowID, Key, StepID string
	Index, Status                     int
	StateIn                           string
	Body                              []byte
	Ops                               []string // the Storage calls it made
}

// stepAction is what a hook asks for before a step: wait for a channel to close, send the callback twice (a retry
// whose first answer was lost), or answer a status without calling the app.
type stepAction struct {
	Wait   <-chan struct{}
	Twice  bool
	Answer int
}

// stepInfo is what a hook sees.
type stepInfo struct {
	Workflow, Key string
	Index         int
}

// driver plays the workflow engine: it runs every enqueued workflow's steps in order, one workflow at a time in
// enqueue order (each workflow is enqueued by the step before it), by calling the app's callback route, and keeps
// the fake's collection heads and workflow statuses truthful so the request side's polling settles. A callback that
// answers anything but 200 fails its workflow for good (no retries); a resume runs it again from the failed step.
type driver struct {
	e     *procEnv
	queue chan string
	quit  chan struct{}
	done  chan struct{}
	clock int

	mu      sync.Mutex
	runs    map[string]*wfRun
	order   []string
	calls   []stepCall
	ranges  [][2]int // Storage record index ranges made by callbacks
	current string   // the callback in flight
	hook    func(stepInfo) stepAction
	failOK  bool
}

func newDriver(e *procEnv) *driver {
	return &driver{e: e, queue: make(chan string, 64), quit: make(chan struct{}), done: make(chan struct{}), runs: map[string]*wfRun{}}
}

func (d *driver) start() { go d.loop() }

func (d *driver) stop() {
	close(d.quit)
	<-d.done
}

// setHook sets the function asked before every step; nil removes it.
func (d *driver) setHook(h func(stepInfo) stepAction) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.hook = h
}

// allowFailures stops the driver from failing the test on a callback that does not answer 200.
func (d *driver) allowFailures() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.failOK = true
}

// onEnqueue is the fake's OnEnqueue, called under its lock: record and queue, never call back.
func (d *driver) onEnqueue(f *workflowengine.Fake, _, _, collectionKey string, r workflowengine.EnqueueRequest, ids []string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, id := range ids {
		ert := driverBase.Add(time.Duration(d.clock) * time.Second)
		d.clock++
		ws := f.Workflows[id]
		ws.CreatedAt = &ert
		wf := r.Workflows[i]
		if len(wf.DependsOn) > 0 {
			ws.Dependencies = map[string]string{}
			for _, dep := range wf.DependsOn {
				ws.Dependencies[dep] = workflowengine.StatusCompleted
			}
		}
		run := &wfRun{id: id, collection: collectionKey, ctx: r.Context, wf: wf, ert: ert, during: d.current}
		if wf.State != nil {
			run.state = *wf.State
		}
		for range wf.Steps {
			run.stepIDs = append(run.stepIDs, newGUID())
		}
		d.runs[id] = run
		d.order = append(d.order, id)
		// The newest workflow of a chain is the collection's head.
		zero, total := 0, len(wf.Steps)
		f.Collections[collectionKey] = &workflowengine.Collection{Key: collectionKey, Namespace: ws.Namespace, CurrentTime: &ert,
			Heads: []workflowengine.Head{{DatabaseID: id, Status: workflowengine.StatusEnqueued, Labels: r.Labels,
				StepsCompleted: &zero, StepsTotal: &total, CreatedAt: &ert}}}
		d.queue <- id
	}
}

func (d *driver) loop() {
	defer close(d.done)
	for {
		select {
		case <-d.quit:
			return
		case id := <-d.queue:
			d.run(id)
		}
	}
}

// update changes the workflow, and its head if it still is one, under the fake's lock.
func (d *driver) update(r *wfRun, fn func(ws *workflowengine.WorkflowStatus, h *workflowengine.Head)) {
	d.e.eng.Lock()
	defer d.e.eng.Unlock()
	ws := d.e.eng.Workflows[r.id]
	var head *workflowengine.Head
	if c := d.e.eng.Collections[r.collection]; c != nil {
		for i := range c.Heads {
			if c.Heads[i].DatabaseID == r.id {
				head = &c.Heads[i]
			}
		}
	}
	if head == nil {
		head = &workflowengine.Head{}
	}
	fn(ws, head)
}

func (d *driver) run(id string) {
	d.mu.Lock()
	r := d.runs[id]
	d.mu.Unlock()
	d.update(r, func(ws *workflowengine.WorkflowStatus, h *workflowengine.Head) {
		ws.OverallStatus, h.Status = workflowengine.StatusProcessing, workflowengine.StatusProcessing
	})
	for r.next < len(r.wf.Steps) {
		i := r.next
		key := r.wf.Steps[i].Command.Data.CommandKey
		d.mu.Lock()
		hook, failOK := d.hook, d.failOK
		d.mu.Unlock()
		var act stepAction
		if hook != nil {
			act = hook(stepInfo{Workflow: r.wf.OperationID, Key: key, Index: i})
		}
		if act.Wait != nil {
			select {
			case <-act.Wait:
			case <-d.quit:
				return
			}
		}
		d.update(r, func(ws *workflowengine.WorkflowStatus, _ *workflowengine.Head) {
			ws.Steps[i].Status = workflowengine.StatusProcessing
		})
		status, body := act.Answer, []byte(nil)
		if status == 0 {
			status, body = d.post(r, i)
			if act.Twice && status == http.StatusOK {
				status, body = d.post(r, i)
			}
		}
		if status != http.StatusOK {
			if !failOK {
				d.e.t.Errorf("callback %s of %q answered %d: %s", key, r.wf.OperationID, status, body)
			}
			now := time.Now().UTC()
			d.update(r, func(ws *workflowengine.WorkflowStatus, h *workflowengine.Head) {
				st := &ws.Steps[i]
				st.Status, st.FirstFailedAt = workflowengine.StatusFailed, &now
				st.ErrorHistory = append(st.ErrorHistory, workflowengine.ErrorEntry{Timestamp: &now, Message: string(body), HTTPStatusCode: &status})
				ws.OverallStatus, h.Status = workflowengine.StatusFailed, workflowengine.StatusFailed
				one := 1
				h.FailedAttempts, h.FirstFailedAt = &one, &now
			})
			return
		}
		var resp workflowengine.CallbackResponse
		if err := json.Unmarshal(body, &resp); err != nil {
			d.e.t.Errorf("callback %s answered 200 with a body the engine fails for good: %s", key, body)
			return
		}
		if resp.State != nil {
			r.state = *resp.State
		}
		r.next++
		d.update(r, func(ws *workflowengine.WorkflowStatus, h *workflowengine.Head) {
			ws.Steps[i].Status = workflowengine.StatusCompleted
			if h.StepsCompleted != nil {
				n := i + 1
				h.StepsCompleted = &n
			}
		})
	}
	d.update(r, func(ws *workflowengine.WorkflowStatus, h *workflowengine.Head) {
		ws.OverallStatus, h.Status = workflowengine.StatusCompleted, workflowengine.StatusCompleted
	})
}

// resume runs a resumed workflow again from its failed step.
func (d *driver) resume(id string) {
	d.mu.Lock()
	r := d.runs[id]
	d.mu.Unlock()
	if r == nil {
		return
	}
	d.update(r, func(ws *workflowengine.WorkflowStatus, h *workflowengine.Head) {
		ws.OverallStatus, h.Status = workflowengine.StatusEnqueued, workflowengine.StatusEnqueued
		ws.Steps[r.next].Status = workflowengine.StatusEnqueued
	})
	d.queue <- id
}

// post sends one callback as the engine does and checks that every Storage call it made acted as the service owner.
func (d *driver) post(r *wfRun, i int) (int, []byte) {
	st := r.wf.Steps[i]
	key := st.Command.Data.CommandKey
	state := r.state
	b, _ := json.Marshal(workflowengine.CallbackRequest{CommandKey: key, Payload: st.Command.Data.Payload, WorkflowID: r.id,
		StepID: r.stepIDs[i], ExecutionReferenceTime: r.ert, State: &state})
	path := fmt.Sprintf("/%s/%s/instances/%d/%s/workflow-engine-callbacks/%s", r.ctx.Org, r.ctx.App, r.ctx.InstanceOwnerPartyID, r.ctx.InstanceGUID, key)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Host = "local.altinn.cloud:8000"
	req.Header.Set("Authorization", "Bearer "+r.ctx.CallbackToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", r.stepIDs[i])
	req.Header.Set("Collection-Key", r.collection)
	req.Header.Set("Workflow-Id", r.id)
	req.Header.Set("Operation-Id", st.OperationID)
	d.mu.Lock()
	d.current = r.wf.OperationID + "/" + st.OperationID
	d.mu.Unlock()
	lo := len(d.e.store.Record())
	w := httptest.NewRecorder()
	d.e.handler.ServeHTTP(w, req)
	rec := d.e.store.Record()
	d.mu.Lock()
	d.current = ""
	d.ranges = append(d.ranges, [2]int{lo, len(rec)})
	call := stepCall{Workflow: r.wf.OperationID, WorkflowID: r.id, Key: key, StepID: r.stepIDs[i], Index: i,
		Status: w.Code, StateIn: state, Body: w.Body.Bytes()}
	for _, c := range rec[lo:] {
		call.Ops = append(call.Ops, c.Op)
	}
	d.calls = append(d.calls, call)
	d.mu.Unlock()
	for _, c := range rec[lo:] {
		if c.Token != orgToken && !d.e.loose.Load() {
			d.e.t.Errorf("callback %s: Storage call %s did not carry the service owner token", key, c.Op)
		}
	}
	return w.Code, w.Body.Bytes()
}

// byCallback reports whether the Storage call with this record index was made by a callback.
func (d *driver) byCallback(i int) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, r := range d.ranges {
		if i >= r[0] && i < r[1] {
			return true
		}
	}
	return false
}

// workflows returns the enqueued workflows in enqueue order, as the fake has them now.
func (d *driver) workflows() []*wfRun {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]*wfRun, len(d.order))
	for i, id := range d.order {
		out[i] = d.runs[id]
	}
	return out
}

// callLog returns the callbacks made so far.
func (d *driver) callLog() []stepCall {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.calls)
}

// pauseAt makes the driver stop before the first step with the key (in the workflow with the operation id, or in
// any when empty). reached delivers once the driver waits there; release lets it go on.
func (d *driver) pauseAt(workflow, key string) (reached <-chan struct{}, release func()) {
	gate := make(chan struct{})
	hit := make(chan struct{}, 1)
	var once sync.Once
	d.setHook(func(s stepInfo) stepAction {
		if s.Key != key || (workflow != "" && s.Workflow != workflow) {
			return stepAction{}
		}
		paused := false
		once.Do(func() { paused = true })
		if !paused {
			return stepAction{}
		}
		hit <- struct{}{}
		return stepAction{Wait: gate}
	})
	return hit, func() { close(gate) }
}

// waitFor fails the test when the channel does not deliver within a few seconds.
func waitFor(t *testing.T, what string, c <-chan struct{}) {
	t.Helper()
	select {
	case <-c:
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", what)
	}
}

var guidCounter atomic.Int64

// newGUID returns a fresh GUID for the engine's step ids.
func newGUID() string {
	n := guidCounter.Add(1)
	return fmt.Sprintf("0195f000-0000-7000-8000-%012x", n)
}
