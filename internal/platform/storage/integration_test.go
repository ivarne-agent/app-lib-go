//go:build integration

// Integration tests against the localtest-v2 stack (docs/m0-localtest-runbook.md):
//
//	scripts/run-example.sh   # registers ttd/go-form-app so Storage knows its data types
//	go test -tags integration -v ./internal/platform/...
//
// Environment (all optional): LOCALTEST_URL (default http://local.altinn.cloud:8000), TEST_USER_ID (30001),
// TEST_PARTY_ID (530001), AccessTokenSettings__AccessTokenSigningCertificateFullPath (default: the localtest
// certificate in ~/m0-home, else the copy in ../accesstoken/testdata).
package storage_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/guid"
	"altinn.studio/app-lib-go/internal/httpx"
	"altinn.studio/app-lib-go/internal/platform/accesstoken"
	"altinn.studio/app-lib-go/internal/platform/orgtoken"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/platform/storage/storagetest"
)

const (
	org      = "ttd"
	app      = "go-form-app"
	dataType = "skjema"
	taskID   = "Task_1"
)

type env struct {
	origin   string
	userID   string
	partyID  string
	userTok  string
	ownerTok string
	client   *storage.Client
	baseURL  string
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func httpGetText(t *testing.T, url string) (string, int) {
	t.Helper()
	res, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v (is the localtest stack running? scripts/localtest-up.sh)", url, err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return strings.TrimSpace(string(b)), res.StatusCode
}

func setup(t *testing.T) *env {
	t.Helper()
	e := &env{origin: getenv("LOCALTEST_URL", "http://local.altinn.cloud:8000"), userID: getenv("TEST_USER_ID", "30001"), partyID: getenv("TEST_PARTY_ID", "530001")}
	e.baseURL = e.origin + "/storage/api/v1/"
	var code int
	if _, code = httpGetText(t, e.origin+"/health"); code != 200 {
		t.Fatalf("front door health = %d", code)
	}
	if _, code = httpGetText(t, e.origin+"/localtest/api/apps"); code != 200 {
		t.Fatalf("apps = %d", code)
	}
	e.userTok, code = httpGetText(t, e.origin+"/Home/GetTestUserToken/"+e.userID)
	if code != 200 {
		t.Fatalf("user token: HTTP %d (is the example app registered? scripts/run-example.sh)", code)
	}
	e.ownerTok, code = httpGetText(t, e.origin+"/Home/GetTestOrgToken/"+org)
	if code != 200 {
		t.Fatalf("org token: HTTP %d", code)
	}
	c, err := storage.New(storage.Options{BaseURL: e.baseURL, HTTP: []httpx.Option{httpx.WithTimeout(20 * time.Second)}})
	if err != nil {
		t.Fatal(err)
	}
	e.client = c
	return e
}

func (e *env) userCtx() context.Context {
	return storage.WithUserToken(context.Background(), e.userTok)
}
func (e *env) ownerCtx() context.Context {
	return storage.WithUserToken(context.Background(), e.ownerTok)
}

func (e *env) template(withTask bool) instance.Instance {
	tmpl := instance.Instance{InstanceOwner: instance.InstanceOwner{PartyID: e.partyID}}
	if withTask {
		now := time.Now().UTC().Truncate(time.Second)
		flow := 2
		tmpl.Process = &instance.ProcessState{
			Started: &now, StartEvent: "StartEvent_1",
			CurrentTask: &instance.ProcessElementInfo{Flow: &flow, Started: &now, ElementID: taskID, Name: "Skjema", AltinnTaskType: "data", FlowType: "CompleteCurrentMoveToNext"},
		}
	}
	return tmpl
}

// cleanup removes an instance with the owner's token, which can hard delete.
func (e *env) cleanup(t *testing.T, id string) {
	t.Helper()
	t.Cleanup(func() {
		if _, err := e.client.DeleteInstance(e.ownerCtx(), id, true); err != nil {
			t.Logf("cleanup of %s: %v", id, err)
		}
	})
}

func TestIntegrationContract(t *testing.T) {
	e := setup(t)
	storagetest.Contract(t, e.userCtx(), e.client, storagetest.ContractConfig{Org: org, App: app, PartyID: e.partyID, DataType: dataType, TaskID: taskID})
}

// The same contract run as the service owner: the fake and the real Storage agree for both callers.
func TestIntegrationContractAsServiceOwner(t *testing.T) {
	e := setup(t)
	storagetest.Contract(t, e.ownerCtx(), e.client, storagetest.ContractConfig{Org: org, App: app, PartyID: e.partyID, DataType: dataType, TaskID: taskID})
}

// Item 5: an instance that sits in Task_1 without the workflow engine, created in one call as the end user.
func TestIntegrationInstantiateInTask1(t *testing.T) {
	e := setup(t)
	ctx := e.userCtx()

	created, err := e.client.CreateInstance(ctx, org, app, e.template(true))
	if err != nil {
		t.Fatalf("create instance with process: %v", err)
	}
	e.cleanup(t, created.ID)
	logJSON(t, "create-instance response", created)

	fetched, err := e.client.GetInstance(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	ct := fetched.Process.CurrentTask
	if ct == nil || ct.ElementID != taskID || ct.AltinnTaskType != "data" || ct.Name != "Skjema" || *ct.Flow != 2 ||
		fetched.Process.StartEvent != "StartEvent_1" || fetched.Process.Started == nil || ct.Started == nil {
		t.Fatalf("process after read = %+v task %+v", fetched.Process, ct)
	}

	form := []byte(`{"navn":"Ola","etternavn":"Nordmann","alder":42}`)
	el, err := e.client.CreateData(ctx, created.ID, dataType, "application/json", form, storage.DataOptions{})
	if err != nil {
		t.Fatalf("create form data: %v", err)
	}
	logJSON(t, "create-data response", el)
	content, err := e.client.GetData(ctx, created.ID, el.ID)
	if err != nil || string(content.Bytes) != string(form) {
		t.Fatalf("read form data = %+v, %v", content, err)
	}
	if content.BlobVersionID != el.BlobVersionID {
		t.Errorf("ETag %q != blobVersionId %q", content.BlobVersionID, el.BlobVersionID)
	}

	again, err := e.client.GetInstance(ctx, created.ID)
	if err != nil || len(again.Data) != 1 || again.Data[0].ID != el.ID || again.Data[0].DataType != dataType {
		t.Fatalf("instance data = %+v, %v", again, err)
	}
	t.Logf("instance %s is in %s with form data %s", again.ID, again.Process.CurrentTask.ElementID, again.Data[0].ID)
}

// Without a process in the template the instance has none, and the end user cannot add one afterwards: Storage's
// ProcessAuthorizer lets only the owning app write a process to an instance without a current task. The
// service owner (the app) can, and form data can be created after that.
func TestIntegrationProcessEndpointNeedsTheApp(t *testing.T) {
	e := setup(t)
	created, err := e.client.CreateInstance(e.userCtx(), org, app, e.template(false))
	if err != nil {
		t.Fatal(err)
	}
	e.cleanup(t, created.ID)
	if created.Process != nil {
		t.Errorf("process = %+v, want none", created.Process)
	}
	state := *e.template(true).Process

	if _, err := e.client.UpdateProcess(e.userCtx(), created.ID, state); !httpx.IsStatus(err, 403) {
		t.Errorf("PUT process as user: %v, want 403", err)
	}
	if _, err := e.client.UpdateProcessAndEvents(e.userCtx(), created.ID, instance.ProcessStateUpdate{State: &state}); !httpx.IsStatus(err, 403) {
		t.Errorf("PUT process/instanceandevents as user: %v, want 403", err)
	}

	got, err := e.client.UpdateProcess(e.ownerCtx(), created.ID, state)
	if err != nil {
		t.Fatalf("PUT process as service owner: %v", err)
	}
	if got.Process.CurrentTask.ElementID != taskID {
		t.Errorf("process = %+v", got.Process)
	}

	next := instance.ProcessStateUpdate{
		State:  &instance.ProcessState{Started: state.Started, StartEvent: "StartEvent_1", CurrentTask: &instance.ProcessElementInfo{Flow: intp(3), ElementID: taskID, Name: "Skjema", AltinnTaskType: "data"}},
		Events: []instance.InstanceEvent{{EventType: "process_StartEvent", User: &instance.PlatformUser{AuthenticationLevel: 3, OrgID: org}}},
	}
	got, err = e.client.UpdateProcessAndEvents(e.ownerCtx(), created.ID, next)
	if err != nil || *got.Process.CurrentTask.Flow != 3 {
		t.Fatalf("PUT process/instanceandevents as service owner: %+v, %v", got, err)
	}
	if _, err := e.client.CreateData(e.userCtx(), created.ID, dataType, "application/json", []byte(`{}`), storage.DataOptions{}); err != nil {
		t.Errorf("create data after process was set: %v", err)
	}
}

func intp(i int) *int { return &i }

// The Content-Disposition file name (RFC 5987 form for non-ASCII) is stored as the element's file name.
func TestIntegrationFileName(t *testing.T) {
	e := setup(t)
	ctx := e.userCtx()
	created, err := e.client.CreateInstance(ctx, org, app, e.template(true))
	if err != nil {
		t.Fatal(err)
	}
	e.cleanup(t, created.ID)
	el, err := e.client.CreateData(ctx, created.ID, dataType, "application/json", []byte(`{"navn":"å"}`), storage.DataOptions{Filename: "søknad.json"})
	if err != nil {
		t.Fatal(err)
	}
	if el.Filename != "søknad.json" {
		t.Errorf("Filename = %q", el.Filename)
	}
	logJSON(t, "create-data with filename", el)
}

func TestIntegrationPlatformAccessToken(t *testing.T) {
	e := setup(t)
	path := os.Getenv("AccessTokenSettings__AccessTokenSigningCertificateFullPath")
	if path == "" {
		home, _ := os.UserHomeDir()
		for _, p := range []string{filepath.Join(home, "m0-home/data/infra/localtest-v2/certs/localtest-accesstoken.pfx"), "../accesstoken/testdata/localtest-accesstoken.pfx"} {
			if _, err := os.Stat(p); err == nil {
				path = p
				break
			}
		}
	}
	creds, err := accesstoken.LoadCredentials(path)
	if err != nil {
		t.Fatal(err)
	}
	gen, err := accesstoken.NewGenerator(accesstoken.Config{Credentials: creds, Org: org, App: app})
	if err != nil {
		t.Fatal(err)
	}

	created, err := e.client.CreateInstance(e.userCtx(), org, app, e.template(true))
	if err != nil {
		t.Fatal(err)
	}
	e.cleanup(t, created.ID)
	el, err := e.client.CreateData(e.userCtx(), created.ID, dataType, "application/json", []byte(`{}`), storage.DataOptions{})
	if err != nil {
		t.Fatal(err)
	}

	// DataController.DataElementExists has [Authorize(Policy = "PlatformAccess")]: it is 401 without a valid token.
	path2 := "instances/" + created.ID + "/dataelementexists/" + el.ID
	call := func(hook httpx.RequestHook) (string, error) {
		c, _ := httpx.New(e.baseURL, httpx.WithRetries(0), httpx.WithRequestHook(hook))
		resp, err := c.Do(context.Background(), httpx.Request{Method: "GET", Path: path2})
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(resp.Body)), nil
	}

	if body, err := call(gen.Apply); err != nil || body != "true" {
		t.Errorf("with Go-minted token: %q, %v, want 200 true", body, err)
	}
	if _, err := call(func(context.Context, *http.Request) error { return nil }); !httpx.IsStatus(err, 401) {
		t.Errorf("without token: %v, want 401", err)
	}
	tampered := func(_ context.Context, req *http.Request) error {
		tok, _ := gen.Token()
		req.Header.Set(accesstoken.Header, tok[:len(tok)-4]+"AAAA")
		return nil
	}
	if _, err := call(tampered); !httpx.IsStatus(err, 401) {
		t.Errorf("with a broken signature: %v, want 401", err)
	}

	// A client configured with the generator still works on the ordinary endpoints (the header is ignored there).
	withPAT, _ := storage.New(storage.Options{BaseURL: e.baseURL, PlatformAccessToken: gen.Token})
	if _, err := withPAT.GetInstance(e.userCtx(), created.ID); err != nil {
		t.Errorf("GetInstance with PAT option: %v", err)
	}
}

func logJSON(t *testing.T, what string, v any) {
	t.Helper()
	b, _ := json.MarshalIndent(v, "", "  ")
	t.Logf("%s:\n%s", what, b)
	if os.Getenv("DUMP_DIR") != "" {
		name := strings.ReplaceAll(what, " ", "-") + ".json"
		_ = os.WriteFile(filepath.Join(os.Getenv("DUMP_DIR"), name), b, 0o644)
	}
}

// orgCtx authenticates with a service owner token from orgtoken's localtest source, as the callbacks will.
func (e *env) orgCtx(t *testing.T) context.Context {
	t.Helper()
	src, err := orgtoken.NewLocaltest(e.origin, org, nil)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := src.Token(context.Background())
	if err != nil {
		t.Fatalf("org token: %v", err)
	}
	return storage.WithUserToken(context.Background(), tok)
}

// The saves of a transition through the mutation endpoint, with the token orgtoken gets: the same contract the
// fake passes.
func TestIntegrationMutationContract(t *testing.T) {
	e := setup(t)
	storagetest.ContractMutations(t, e.orgCtx(t), e.client, storagetest.MutationContractConfig{
		Org: org, App: app, PartyID: e.partyID, TaskID: taskID, PDFDataType: "ref-data-as-pdf",
	})
}

// Every write moves Instance-Version; only process writes move Process-State-Version. A user's data save
// through the mutation endpoint (what .NET's PATCH does) replays by key like the service owner's.
func TestIntegrationVersionsAndUserDataMutationReplay(t *testing.T) {
	e := setup(t)
	ctx := e.userCtx()
	created, err := e.client.CreateInstance(ctx, org, app, e.template(true))
	if err != nil {
		t.Fatal(err)
	}
	e.cleanup(t, created.ID)
	_, v0, err := e.client.GetInstanceVersioned(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("versions after create: %+v", v0)
	el, err := e.client.CreateData(ctx, created.ID, dataType, "application/json", []byte(`{"navn":"Ola"}`), storage.DataOptions{})
	if err != nil {
		t.Fatal(err)
	}
	_, v1, err := e.client.GetInstanceVersioned(ctx, created.ID)
	if err != nil || v1.Instance != v0.Instance+1 || v1.ProcessState != v0.ProcessState {
		t.Errorf("after POST data: %+v, %v (before %+v)", v1, err, v0)
	}

	m := storage.Mutation{UpdateDataElements: []storage.UpdateDataElement{{
		DataElementID: el.ID, ContentPartName: "update-" + strings.ReplaceAll(el.ID, "-", ""), ExpectedCurrentBlobVersion: el.BlobVersionID,
	}}}
	parts := []storage.MutationPart{{Name: m.UpdateDataElements[0].ContentPartName, ContentType: "application/json", Content: []byte(`{"navn":"Kari"}`)}}
	o := storage.MutationOptions{IfInstanceVersion: v1.Instance, IdempotencyKey: guid.New()}
	r, err := e.client.Mutate(ctx, created.ID, m, parts, o)
	if err != nil {
		t.Fatalf("data mutation: %v", err)
	}
	if r.Replayed || r.Versions != (storage.Versions{Instance: v1.Instance + 1, ProcessState: v1.ProcessState}) {
		t.Errorf("data mutation = %+v", r.Versions)
	}
	again, err := e.client.Mutate(ctx, created.ID, m, parts, o)
	if err != nil || !again.Replayed || again.Versions != r.Versions {
		t.Errorf("replay = %+v, %v", again, err)
	}
	if c, err := e.client.GetData(ctx, created.ID, el.ID); err != nil || string(c.Bytes) != `{"navn":"Kari"}` {
		t.Errorf("content = %+v, %v", c, err)
	}
	// The blob version of the element moved: the same update again, unkeyed, is a 412 with a plain-text body.
	_, err = e.client.Mutate(ctx, created.ID, m, parts, storage.MutationOptions{})
	if !httpx.IsStatus(err, 412) || storage.ProblemType(err) != "" {
		t.Errorf("stale blob version: %v (type %q)", err, storage.ProblemType(err))
	} else if v, ok := storage.ErrorVersions(err); !ok || v != r.Versions {
		t.Errorf("versions with the blob 412 = %+v, %v", v, ok)
	}

	raw, err := e.client.ProcessHistory(ctx, created.ID)
	if err != nil || !json.Valid(raw) || !strings.HasPrefix(string(raw), `{"processHistory":`) {
		t.Errorf("history = %s, %v", raw, err)
	}
}

// Storage URL-decodes a multipart part's file name: without a filename in the JSON, "a+b.pdf" is stored as
// "a b.pdf" (ST InstanceMutationsController StreamFilePartsAndStageBlobs, HttpUtility.UrlDecode).
func TestIntegrationPartFileNameIsURLDecoded(t *testing.T) {
	e := setup(t)
	ctx := e.orgCtx(t)
	created, err := e.client.CreateInstance(ctx, org, app, e.template(true))
	if err != nil {
		t.Fatal(err)
	}
	e.cleanup(t, created.ID)
	r, err := e.client.Mutate(ctx, created.ID, storage.Mutation{
		CreateDataElements: []storage.CreateDataElement{{DataType: "ref-data-as-pdf", ContentPartName: "create-0"}},
	}, []storage.MutationPart{{Name: "create-0", ContentType: "application/pdf", Filename: "a+b%41.pdf", Content: []byte("%PDF-1.4")}}, storage.MutationOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range r.Instance.Data {
		if d.ID == r.CreatedDataElementIDs[0] {
			t.Logf("part file name %q stored as %q", "a+b%41.pdf", d.Filename)
			if d.Filename != "a bA.pdf" {
				t.Errorf("filename = %q", d.Filename)
			}
		}
	}
}
