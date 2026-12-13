package api_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// The PDF generator's browser opens .../instance/{p}/{g}/Task_Pdf?pdf=1&lang=nb&task=Task_1 with the service owner
// token as the AltinnStudioRuntime cookie, and the frontend then asks the app what design/m4.md 2.2 lists, with
// X-Altinn-IsPdf: true. These tests make those requests as that principal, for an instance at Task_1 (a PDF of
// another task, as the live run did) and for one parked at Task_Pdf during the PDF step (as the real service task
// does), and check what the frontend needs in each answer.

// pdfGet is a GET as the PDF generator's browser: the service owner cookie and the frontend's PDF header. It checks
// that every Storage call the request made carried the service owner token of the cookie (not the user's, nor the
// app's own service owner token) and only read.
func (e *procEnv) pdfGet(path string) *httptest.ResponseRecorder {
	e.t.Helper()
	r := httptest.NewRequest(http.MethodGet, procBase+path, nil)
	r.Host = "local.altinn.cloud:8000"
	r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: e.soTok})
	r.Header.Set("X-Altinn-IsPdf", "true")
	w := httptest.NewRecorder()
	before := len(e.store.Record())
	e.handler.ServeHTTP(w, r)
	for i, c := range e.store.Record()[before:] {
		if e.drv.byCallback(before + i) {
			continue
		}
		if c.Token != e.soTok {
			e.t.Errorf("GET %s: Storage call %s did not carry the service owner cookie's token", path, c.Op)
		}
		if !strings.HasPrefix(c.Op, "Get") {
			e.t.Errorf("GET %s: Storage call %s writes; a PDF render only reads", path, c.Op)
		}
	}
	return w
}

// pdfPageURL is the page the PDF service task asks the generator to print (internal/api/pdftask.go).
func pdfPageURL(guid string) string {
	return "/instance/530001/" + guid + "/Task_Pdf?pdf=1&lang=nb&task=Task_1"
}

// checkPDFIndex: HomeController.Index for a service owner. No party redirect (not a user, and an instance URL),
// selectedParty is the Register party of the token's org number, no userProfile, and the texts of lang.
func checkPDFIndex(t *testing.T, e *procEnv, guid string) {
	t.Helper()
	w := e.pdfGet(pdfPageURL(guid))
	if w.Code != http.StatusOK || w.Header().Get("Location") != "" {
		t.Fatalf("index: %d %s %.300s", w.Code, w.Header().Get("Location"), w.Body)
	}
	got, _ := members(t, w.Body.String())
	sel := decode(t, []byte(got["selectedParty"]))
	if sel["partyId"] != float64(500006) || sel["orgNumber"] != "991825827" || sel["partyTypeName"] != float64(2) {
		t.Errorf("selectedParty = %s, want the Digdir party 500006", got["selectedParty"])
	}
	if _, ok := got["userProfile"]; ok {
		t.Errorf("a service owner has no userProfile: %s", got["userProfile"])
	}
	if !strings.Contains(got["textResources"], `"language":"nb"`) {
		t.Errorf("textResources = %.100s, want nb (lang=nb), so the frontend does not fetch texts/nb", got["textResources"])
	}
}

// checkPDFEnriched: the instance the frontend renders the PDF from. Task_Pdf must be in processTasks as a pdf
// service task (getPdfSource: FE/features/pdf/PdfWrapper.tsx:56-77), and the instance owner's party must be there
// for the receipt's sender (FE/features/party/PartiesProvider.tsx useInstanceOwnerParty).
func checkPDFEnriched(t *testing.T, e *procEnv, guid, wantTask string) map[string]any {
	t.Helper()
	w := e.pdfGet("/instances/530001/" + guid + "/enriched")
	if w.Code != http.StatusOK {
		t.Fatalf("enriched: %d %s", w.Code, w.Body)
	}
	got := decode(t, w.Body.Bytes())
	p := got["process"].(map[string]any)
	var tasks []string
	for _, pt := range p["processTasks"].([]any) {
		m := pt.(map[string]any)
		tasks = append(tasks, m["elementId"].(string)+"/"+m["altinnTaskType"].(string)+"/"+m["elementType"].(string))
	}
	if !slices.Contains(tasks, "Task_Pdf/pdf/ServiceTask") || !slices.Contains(tasks, "Task_1/data/Task") {
		t.Errorf("processTasks = %v, want Task_Pdf as a pdf ServiceTask and Task_1 as a data Task", tasks)
	}
	ct, _ := p["currentTask"].(map[string]any)
	if ct == nil || ct["elementId"] != wantTask {
		t.Fatalf("currentTask = %v, want %s", p["currentTask"], wantTask)
	}
	if ct["read"] != true {
		t.Errorf("currentTask.read = %v for the service owner the PDP permits", ct["read"])
	}
	owner := got["instanceOwner"].(map[string]any)
	if party, _ := owner["party"].(map[string]any); party == nil || party["partyId"] != float64(530001) || party["name"] != "Gunnar Skjema" {
		t.Errorf("instanceOwner.party = %v, want the owner's Register party (the PDF's sender)", owner["party"])
	}
	return got
}

// checkPDFBootstrap: the form of Task_1 the automatic PDF renders. Validation is skipped and the validation and
// calculation configs are left out (FormBootstrapService.cs:139-142,270-283), whatever the task.
func checkPDFBootstrap(t *testing.T, e *procEnv, guid string, wantWritable bool) {
	t.Helper()
	w := e.pdfGet("/instances/530001/" + guid + "/bootstrap-form/Task_1?pdf=true&language=nb")
	if w.Code != http.StatusOK {
		t.Fatalf("bootstrap-form: %d %s", w.Code, w.Body)
	}
	got := decode(t, w.Body.Bytes())
	if _, ok := got["validationIssues"]; ok {
		t.Errorf("validationIssues in a PDF bootstrap: %v", got["validationIssues"])
	}
	m, _ := got["dataModels"].(map[string]any)["skjema"].(map[string]any)
	if m == nil {
		t.Fatalf("no skjema data model: %s", w.Body)
	}
	if m["writable"] != wantWritable {
		t.Errorf("writable = %v, want %v", m["writable"], wantWritable)
	}
	for _, k := range []string{"initialValidationIssues", "expressionValidationConfig", "calculationConfig"} {
		if _, ok := m[k]; ok {
			t.Errorf("%s in a PDF bootstrap", k)
		}
	}
	if data, _ := m["initialData"].(map[string]any); data == nil || data["navn"] != "Kari" {
		t.Errorf("initialData = %v, want the stored form data", m["initialData"])
	}
}

// checkPDFStatic: the other routes the frontend can ask in PDF mode, and the party list that wraps the app.
func checkPDFStatic(t *testing.T, e *procEnv) {
	t.Helper()
	w := e.pdfGet("/api/v1/parties?allowedtoinstantiatefilter=true")
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Body.String(), `[{"partyId":500006,`) || strings.Count(w.Body.String(), `"partyId"`) != 1 {
		t.Errorf("parties: %d %s, want [the Digdir party] (an error is fatal: FE/features/party/PartiesProvider.tsx:80-82)", w.Code, w.Body)
	}
	for _, path := range []string{"/api/v1/texts/en", "/api/v1/applicationmetadata", "/api/v1/applicationsettings", "/api/v1/footer"} {
		if w := e.pdfGet(path); w.Code != http.StatusOK {
			t.Errorf("%s: %d %s", path, w.Code, w.Body)
		}
	}
}

// warningData makes the expression validation of etternavn give a warning (skjema.validation.json), so that a
// validation run shows in the bootstrap.
const warningData = `{"navn":"Kari","etternavn":"kari","alder":42,"harKommentar":"nei","kommentar":null,"varer":null}`

// TestPDFModeServiceOwnerInstanceAtTask1 is the live run's case: a PDF of Task_1 while the instance is at Task_1.
// The data element is writable there, so the configs are left out because of pdf=true alone.
func TestPDFModeServiceOwnerInstanceAtTask1(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	guid, el := e.instantiate()
	e.fill(guid, el, warningData)

	// The control: the same bootstrap for the user, without pdf, validates and has both configs.
	w := e.do(http.MethodGet, "/instances/530001/"+guid+"/bootstrap-form/Task_1?language=nb", "")
	ctl := decode(t, w.Body.Bytes())["dataModels"].(map[string]any)["skjema"].(map[string]any)
	if w.Code != 200 || ctl["initialValidationIssues"] == nil || ctl["expressionValidationConfig"] == nil || ctl["calculationConfig"] == nil {
		t.Fatalf("control bootstrap: %d %s", w.Code, w.Body)
	}

	checkPDFIndex(t, e, guid)
	got := checkPDFEnriched(t, e, guid, "Task_1")
	if wf, _ := got["process"].(map[string]any)["workflow"].(map[string]any); wf == nil || wf["status"] != "idle" {
		t.Errorf("workflow = %v, want idle", got["process"].(map[string]any)["workflow"])
	}
	checkPDFBootstrap(t, e, guid, true)
	checkPDFStatic(t, e)
}

// TestPDFModeServiceOwnerInstanceAtTaskPdf is the real service task's case: the PDF generator opens the page while
// ExecuteServiceTask runs, so the instance is at Task_Pdf and the workflow is processing. The frontend renders
// regardless in PDF mode (FE/components/process/ProcessWrapper.tsx:212-221), and the form data of Task_1 is no
// longer writable.
func TestPDFModeServiceOwnerInstanceAtTaskPdf(t *testing.T) {
	e := newProcEnv(t, procOpts{})
	guid, el := e.instantiate()
	e.fill(guid, el, warningData)

	// process/next as the user, sent past procEnv.do, whose token check would see the PDF requests' Storage calls.
	cookies, header := e.xsrf()
	r := httptest.NewRequest(http.MethodPut, procBase+"/instances/530001/"+guid+"/process/next?language=nb", nil)
	r.Host = "local.altinn.cloud:8000"
	r.AddCookie(&http.Cookie{Name: "AltinnStudioRuntime", Value: e.userTok})
	for _, c := range cookies {
		r.AddCookie(c)
	}
	r.Header.Set("X-XSRF-TOKEN", header)
	reached, release := e.drv.pauseAt("", "ExecuteServiceTask")
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		w := httptest.NewRecorder()
		e.handler.ServeHTTP(w, r)
		done <- w
	}()
	waitFor(t, "the PDF step", reached)

	checkPDFIndex(t, e, guid)
	got := checkPDFEnriched(t, e, guid, "Task_Pdf")
	p := got["process"].(map[string]any)
	ct := p["currentTask"].(map[string]any)
	if ct["altinnTaskType"] != "pdf" || ct["elementType"] != "ServiceTask" {
		t.Errorf("currentTask = %v, want the pdf ServiceTask", ct)
	}
	if wf, _ := p["workflow"].(map[string]any); wf == nil || wf["status"] != "processing" {
		t.Errorf("workflow = %v, want processing during the PDF step", p["workflow"])
	}
	checkPDFBootstrap(t, e, guid, false)
	checkPDFStatic(t, e)

	release()
	if w := <-done; w.Code != http.StatusOK {
		t.Fatalf("process/next: %d %s", w.Code, w.Body)
	}
}

// TestAccessLogNamesPrincipalAndPDF: the access log line carries the caller's kind and pdf=true for the PDF browser,
// which is how the full-stack PDF check (scripts/smoke-m4-pdf.sh) tells that every request of the render answered 2xx
// as the service owner.
func TestAccessLogNamesPrincipalAndPDF(t *testing.T) {
	var log bytes.Buffer
	e := newProcEnv(t, procOpts{log: &log})
	r := httptest.NewRequest(http.MethodGet, procBase+"/api/v1/applicationmetadata", nil)
	r.Header.Set("Authorization", "Bearer "+e.soTok)
	r.Header.Set("X-Altinn-IsPdf", "true")
	e.handler.ServeHTTP(httptest.NewRecorder(), r)
	e.handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, procBase+"/api/v1/applicationmetadata", nil))
	lines := strings.Split(strings.TrimSpace(log.String()), "\n")
	var reqs []string
	for _, l := range lines {
		if strings.Contains(l, "msg=request") {
			reqs = append(reqs, l)
		}
	}
	if len(reqs) != 2 || !strings.Contains(reqs[0], "status=200") || !strings.Contains(reqs[0], "principal=service-owner") ||
		!strings.Contains(reqs[0], "pdf=true") || !strings.Contains(reqs[1], "principal=anonymous") || strings.Contains(reqs[1], "pdf=") {
		t.Errorf("access log:\n%s", strings.Join(reqs, "\n"))
	}
}
