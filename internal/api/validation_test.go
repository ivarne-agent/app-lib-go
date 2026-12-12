package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/schemavalidation"
	"altinn.studio/app-lib-go/validation"
)

type wireIssue struct {
	Severity      int    `json:"severity"`
	DataElementID string `json:"dataElementId"`
	Field         string `json:"field"`
	Code          string `json:"code"`
	Description   string `json:"description"`
	Source        string `json:"source"`
	CustomTextKey string `json:"customTextKey"`
}

func issuesOf(t *testing.T, w *httptest.ResponseRecorder) []wireIssue {
	t.Helper()
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	var out []wireIssue
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("%v: %s", err, w.Body)
	}
	return out
}

// summary is "source field code" per issue, sorted.
func summary(issues []wireIssue) string {
	var s []string
	for _, i := range issues {
		s = append(s, i.Source+" "+i.Field+" "+i.Code)
	}
	sort.Strings(s)
	return strings.Join(s, "; ")
}

const validationConfig = `{
  "validations": {
    "etternavn": [{"message": "etternavn.likt", "condition": ["equals", ["dataModel", ["argv", 0]], ["dataModel", "navn"]]}],
    "varer.navn": [{"message": "vare.forbudt", "severity": "warning", "condition": ["equals", ["dataModel", ["argv", 0]], "Sprit"]}]
  }
}`

func TestValidateEndpoint(t *testing.T) {
	e := newPlatformEnv(t, platformOpts{files: map[string]string{"models/skjema.validation.json": validationConfig}})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)
	path := "/instances/530001/" + guid + "/validate"

	t.Run("empty form: the required field", func(t *testing.T) {
		got := issuesOf(t, e.do(call{path: path + "?language=en"}))
		if summary(got) != "Required navn required" {
			t.Fatalf("issues: %s", summary(got))
		}
		if i := got[0]; i.DataElementID != el || i.Severity != 1 || i.Description != "Field is required" || i.CustomTextKey != "validation_errors.required" {
			t.Errorf("issue %+v", i)
		}
	})

	e.seed(guid, el, `{"navn":"Ola","etternavn":"Ola","alder":200,"harKommentar":"kanskje","kommentar":null,
		"varer":[{"altinnRowId":"a0000000-0000-4000-8000-000000000001","navn":"Sprit","antall":0},
		         {"altinnRowId":"a0000000-0000-4000-8000-000000000002","navn":"Epler","antall":2}]}`)
	const all = "DataAnnotations alder maximum; DataAnnotations harKommentar enum; DataAnnotations varer[0].antall minimum; " +
		"Expression etternavn etternavn.likt; Expression varer[0].navn vare.forbudt"

	t.Run("schema and expression issues", func(t *testing.T) {
		got := issuesOf(t, e.do(call{path: path}))
		if summary(got) != all {
			t.Fatalf("issues: %s", summary(got))
		}
		for _, i := range got {
			if i.DataElementID != el {
				t.Errorf("%s has data element %q", i.Code, i.DataElementID)
			}
			if i.Code == "vare.forbudt" && i.Severity != 2 {
				t.Errorf("severity of the warning: %d", i.Severity)
			}
		}
	})
	t.Run("ignoredValidators", func(t *testing.T) {
		got := issuesOf(t, e.do(call{path: path + "?ignoredValidators=dataannotations,%20Required"}))
		if summary(got) != "Expression etternavn etternavn.likt; Expression varer[0].navn vare.forbudt" {
			t.Fatalf("issues: %s", summary(got))
		}
	})
	t.Run("onlyIncrementalValidators", func(t *testing.T) {
		if got := issuesOf(t, e.do(call{path: path + "?onlyIncrementalValidators=true"})); summary(got) != all {
			t.Errorf("true: %s", summary(got))
		}
		w := e.do(call{path: path + "?onlyIncrementalValidators=false"})
		if strings.TrimSpace(w.Body.String()) != "[]" {
			t.Errorf("false: %s", w.Body)
		}
	})
	t.Run("hidden data is not validated against the schema", func(t *testing.T) {
		// kommentar is hidden unless harKommentar is ja (the layout of the fixture), and too long for the schema.
		long := strings.Repeat("x", 501)
		e.seed(guid, el, `{"navn":"Ola","etternavn":"N","alder":1,"harKommentar":"nei","kommentar":"`+long+`","varer":null}`)
		if got := issuesOf(t, e.do(call{path: path})); len(got) != 0 {
			t.Errorf("hidden: %s", summary(got))
		}
		e.seed(guid, el, `{"navn":"Ola","etternavn":"N","alder":1,"harKommentar":"ja","kommentar":"`+long+`","varer":null}`)
		if got := issuesOf(t, e.do(call{path: path})); summary(got) != "DataAnnotations kommentar maxLength" {
			t.Errorf("shown: %s", summary(got))
		}
	})
	t.Run("storage refuses reading the data", func(t *testing.T) {
		for _, st := range []int{http.StatusForbidden, http.StatusNotFound} {
			e.store.Fail = func(op string) error {
				if op == "GetData" {
					return storageErr(st)
				}
				return nil
			}
			w := e.do(call{path: path})
			e.store.Fail = nil
			if w.Code != st {
				t.Errorf("storage %d: %d %s", st, w.Code, w.Body)
			}
		}
	})
	t.Run("anonymous and unknown instance", func(t *testing.T) {
		if w := e.do(call{path: path, anonymous: true}); w.Code != http.StatusUnauthorized {
			t.Errorf("anonymous: %d", w.Code)
		}
		if w := e.do(call{path: "/instances/530001/0a1b2c3d-0000-4000-8000-000000000000/validate"}); w.Code != http.StatusNotFound {
			t.Errorf("unknown: %d", w.Code)
		}
	})
}

func TestPatchValidation(t *testing.T) {
	hooks := &recordingHooks{}
	hooks.onValidate = func(_ context.Context, w api.DataWork, _ func(string) bool) (api.ValidatorRun, error) {
		el := w.Changed[0].DataElement.ID
		run := api.ValidatorRun{Sources: []string{"data-skjema-1", "data-skjema-2"}}
		if n, ok := w.Changed[0].Current.Get("alder").AsInt(); ok && n < 18 {
			i := validation.Error("alder", "alder.lav").OnElement(el)
			i.Source = "data-skjema-1"
			run.Issues = append(run.Issues, i)
		}
		return run, nil
	}
	e := newPlatformEnv(t, platformOpts{hooks: hooks})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)
	body := func(ops, ignored string) string {
		return `{"patches":[{"dataElementId":"` + el + `","patch":` + ops + `}],"ignoredValidators":` + ignored + `}`
	}
	pairs := func(w *httptest.ResponseRecorder) map[string][]wireIssue {
		t.Helper()
		if w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
		var got struct {
			ValidationIssues []struct {
				Source string      `json:"source"`
				Issues []wireIssue `json:"issues"`
			} `json:"validationIssues"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		out := map[string][]wireIssue{}
		for _, p := range got.ValidationIssues {
			if p.Issues == nil {
				t.Errorf("issues of %s is null", p.Source)
			}
			out[p.Source] = p.Issues
		}
		return out
	}
	sources := func(m map[string][]wireIssue) string {
		var s []string
		for k := range m {
			s = append(s, k)
		}
		slices.Sort(s)
		return strings.Join(s, ",")
	}

	// The frontend ignores the three validators it runs itself: the answer names the app's validators, the one
	// without issues too.
	got := pairs(e.patch(guid, body(`[{"op":"replace","path":"/alder","value":12}]`, `["DataAnnotations","Required","Expression"]`)))
	if sources(got) != "data-skjema-1,data-skjema-2" || len(got["data-skjema-1"]) != 1 || len(got["data-skjema-2"]) != 0 {
		t.Fatalf("pairs %v", got)
	}
	if i := got["data-skjema-1"][0]; i.Field != "alder" || i.Code != "alder.lav" || i.Source != "data-skjema-1" || i.DataElementID != el {
		t.Errorf("issue %+v", i)
	}

	// Nothing ignored: the built-in validators that apply answer too. The fixture has no validation.json, so no
	// Expression entry.
	got = pairs(e.patch(guid, body(`[{"op":"replace","path":"/alder","value":300}]`, `[]`)))
	if sources(got) != "DataAnnotations,Required,data-skjema-1,data-skjema-2" {
		t.Fatalf("sources %s", sources(got))
	}
	if summary(got["Required"]) != "Required navn required" || summary(got["DataAnnotations"]) != "DataAnnotations alder maximum" ||
		len(got["data-skjema-1"]) != 0 {
		t.Errorf("pairs %v", got)
	}

	// An issue about a field without a data element is an error of the app's validator: 500, and the data is saved.
	hooks.onValidate = func(context.Context, api.DataWork, func(string) bool) (api.ValidatorRun, error) {
		i := validation.Error("alder", "x")
		i.Source = "task-Task_1-1"
		return api.ValidatorRun{Sources: []string{"task-Task_1-1"}, Issues: []validation.Issue{i}}, nil
	}
	if w := e.patch(guid, body(`[{"op":"replace","path":"/alder","value":40}]`, `[]`)); w.Code != http.StatusInternalServerError {
		t.Errorf("issue without data element: %d", w.Code)
	}
	if content, _ := e.stored(guid, el); !strings.Contains(content, `"alder":40`) {
		t.Errorf("stored %s", content)
	}
}

func TestBrokenValidationFilesStopStartup(t *testing.T) {
	// newPlatformEnv fails the test when api.New fails, so these go through the loader and api.New by hand.
	for name, files := range map[string]map[string]string{
		"validation.json": {"models/skjema.validation.json": `{"validations":{"navn":[{"message":"m","condition":[]}]}}`},
		"schema":          {"models/skjema.schema.json": `{"type":"object","properties":{"a":{"type":7}}}`},
		"layout":          {"ui/Task_1/layouts/Side1.json": `{"data":{"layout":[{"id":"a"}]}}`},
	} {
		t.Run(name, func(t *testing.T) {
			if err := tryNew(t, files); err == nil {
				t.Error("the app started")
			} else {
				t.Log(err)
			}
		})
	}
}

// The validate endpoint hands its filter to the app's validators, so an ignored validator is not run: one that
// would fail does not fail the request.
func TestValidateEndpointFilterReachesAppValidators(t *testing.T) {
	hooks := &recordingHooks{}
	var asked []string
	hooks.onValidate = func(_ context.Context, w api.DataWork, wants func(string) bool) (api.ValidatorRun, error) {
		if wants == nil {
			t.Fatal("no filter")
		}
		var run api.ValidatorRun
		for _, source := range []string{"task-Task_1-1", "task-Task_1-2"} {
			if !wants(source) {
				continue
			}
			asked = append(asked, source)
			if source == "task-Task_1-1" {
				return api.ValidatorRun{}, errors.New("validator failed")
			}
			run.Sources = append(run.Sources, source)
		}
		return run, nil
	}
	e := newPlatformEnv(t, platformOpts{hooks: hooks})
	guid, _ := e.instantiate()
	path := "/instances/530001/" + guid + "/validate"

	if w := e.do(call{path: path + "?ignoredValidators=Task-Task_1-1"}); w.Code != http.StatusOK || strings.Join(asked, ",") != "task-Task_1-2" {
		t.Errorf("ignored: %d %s, ran %v", w.Code, w.Body, asked)
	}
	asked = nil
	if w := e.do(call{path: path + "?onlyIncrementalValidators=false"}); w.Code != http.StatusOK || len(asked) != 0 {
		t.Errorf("onlyIncrementalValidators=false: %d %s, ran %v", w.Code, w.Body, asked)
	}
	asked = nil
	if w := e.do(call{path: path}); w.Code != http.StatusInternalServerError || len(asked) != 1 {
		t.Errorf("nothing ignored: %d, ran %v", w.Code, asked)
	}
}

// A schema pattern that backtracks costs one time budget per validation, not one per value, and the values it
// leaves are logged.
func TestValidatePatternBudget(t *testing.T) {
	schema := strings.Replace(skjemaSchema(t), `"navn": { "type": "string" },`, `"navn": { "type": "string", "pattern": "^(a+)+$" },`, 1)
	var logs syncBuffer
	e := newPlatformEnv(t, platformOpts{files: map[string]string{"models/skjema.schema.json": schema}, log: &logs})
	guid, resp := e.instantiate()
	el := dataElementID(t, resp)
	row := `{"altinnRowId":"a0000000-0000-4000-8000-0000000000%02d","navn":"` + strings.Repeat("a", 40) + `!"}`
	var rows []string
	for i := range 10 {
		rows = append(rows, fmt.Sprintf(row, i))
	}
	e.seed(guid, el, `{"navn":"Ola","varer":[`+strings.Join(rows, ",")+`]}`)
	start := time.Now()
	issuesOf(t, e.do(call{path: "/instances/530001/" + guid + "/validate"}))
	if elapsed := time.Since(start); elapsed > schemavalidation.PatternBudget+time.Second {
		t.Errorf("took %v", elapsed)
	}
	if !strings.Contains(logs.String(), "schema validation is incomplete") {
		t.Errorf("not logged: %s", logs.String())
	}
}

func skjemaSchema(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/form-app/App/models/skjema.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// syncBuffer is a bytes.Buffer for a logger that handlers write to from the server's goroutines.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
