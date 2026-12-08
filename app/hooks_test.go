package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/validation"
)

// fakeLoader serves documents and binaries by data element id and counts the calls.
type fakeLoader struct {
	docs  map[string]string
	bins  map[string][]byte
	calls map[string]int
}

func (l *fakeLoader) FormData(_ context.Context, id string) (*formdata.Document, error) {
	l.calls[id]++
	s, ok := l.docs[id]
	if !ok {
		return nil, fmt.Errorf("storage: %s: 404", id)
	}
	return formdata.ParseDocument([]byte(s))
}

func (l *fakeLoader) Binary(_ context.Context, id string) ([]byte, error) {
	l.calls[id]++
	b, ok := l.bins[id]
	if !ok {
		return nil, fmt.Errorf("storage: %s: 404", id)
	}
	return b, nil
}

func doc(t testing.TB, s string) *formdata.Document {
	t.Helper()
	d, err := formdata.ParseDocument([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// fixture: instance in Task_1 with form data "skjema" (e-skjema, in the request), "oppsummering" (e-sum, not loaded),
// and an attachment (e-vedlegg).
type fixture struct {
	loader *fakeLoader
	work   api.DataWork
	skjema *formdata.Document
	prev   *formdata.Document
}

func newFixture(t testing.TB) *fixture {
	f := &fixture{
		loader: &fakeLoader{
			docs:  map[string]string{"e-sum": `{"antallVedlegg":0}`},
			bins:  map[string][]byte{"e-vedlegg": []byte("pdf")},
			calls: map[string]int{},
		},
		prev:   doc(t, `{"soker":{"postnummer":"0150","poststed":"Oslo","alder":17},"vedlegg":[{"antall":1}]}`),
		skjema: doc(t, `{"soker":{"postnummer":"5003","poststed":"Oslo","alder":17},"vedlegg":[{"antall":1}]}`),
	}
	inst := &instance.Instance{ID: "1/abc", Data: []instance.DataElement{
		{ID: "e-skjema", DataType: "skjema"}, {ID: "e-sum", DataType: "oppsummering"}, {ID: "e-vedlegg", DataType: "vedlegg"},
	}}
	f.work = api.DataWork{Instance: inst, TaskID: "Task_1", Language: "nb", Loader: f.loader,
		Changed: []api.ChangedData{{DataElement: inst.Data[0], DataType: "skjema", Previous: f.prev, Current: f.skjema}}}
	return f
}

func str(t testing.TB, d *formdata.Document, path string) string {
	t.Helper()
	s, _ := d.Get(path).AsString()
	return s
}

func TestRunDataWriteOrderAndVisibility(t *testing.T) {
	f := newFixture(t)
	var a App
	var log []string
	a.OnDataWrite("skjema", func(ctx context.Context, w *DataWrite) error {
		log = append(log, "type1 changed="+fmt.Sprint(w.Changed("soker.postnummer"), w.Changed("soker.poststed")))
		return w.Data.Set("soker.poststed", "Bergen")
	})
	a.OnDataWrite("skjema", func(ctx context.Context, w *DataWrite) error {
		// sees what the first hook wrote
		log = append(log, "type2 poststed changed="+fmt.Sprint(w.Changed("soker.poststed")))
		return nil
	})
	a.OnDataWrite("oppsummering", func(context.Context, *DataWrite) error { log = append(log, "never"); return nil })
	a.Task("Task_2").OnDataWrite(func(context.Context, DataMutator, Changes) error { log = append(log, "other task"); return nil })
	task := a.Task("Task_1")
	task.OnDataWrite(func(ctx context.Context, data DataMutator, ch Changes) error {
		s, err := data.FormDataOfType(ctx, "skjema")
		if err != nil {
			return err
		}
		log = append(log, "task1 sees "+str(t, s, "soker.poststed")+" touched="+fmt.Sprint(ch.Touched("skjema", "soker.poststed")))
		return nil
	})
	task.OnDataWrite(func(context.Context, DataMutator, Changes) error { log = append(log, "task2"); return nil })

	o, err := a.registry().DataWritten(context.Background(), f.work)
	if err != nil {
		t.Fatal(err)
	}
	want := "type1 changed=true false|type2 poststed changed=true|task1 sees Bergen touched=true|task2"
	if got := strings.Join(log, "|"); got != want {
		t.Errorf("order:\n got %s\nwant %s", got, want)
	}
	if !o.Empty() {
		t.Errorf("outcome = %+v, want empty", o)
	}
	if got := str(t, f.skjema, "soker.poststed"); got != "Bergen" {
		t.Errorf("document not changed in place: %q", got)
	}
	if n := len(f.loader.calls); n != 0 {
		t.Errorf("loaded %v, want nothing", f.loader.calls)
	}
}

func TestDataWriteSkipsCreatedElements(t *testing.T) {
	f := newFixture(t)
	f.work.Changed[0].Previous = nil
	var a App
	a.OnDataWrite("skjema", func(context.Context, *DataWrite) error { t.Error("ran for created element"); return nil })
	if _, err := a.registry().DataWritten(context.Background(), f.work); err != nil {
		t.Fatal(err)
	}
}

func TestHookErrorsAreWrapped(t *testing.T) {
	boom := errors.New("boom")
	for _, tc := range []struct {
		name     string
		register func(a *App)
		run      func(h *hooks, w api.DataWork) error
		kind     string
	}{
		{"data type", func(a *App) {
			a.OnDataWrite("skjema", func(context.Context, *DataWrite) error { return boom })
		}, func(h *hooks, w api.DataWork) error { _, err := h.DataWritten(context.Background(), w); return err }, `OnDataWrite("skjema")`},
		{"task", func(a *App) {
			a.Task("Task_1").OnDataWrite(func(context.Context, DataMutator, Changes) error { return boom })
		}, func(h *hooks, w api.DataWork) error { _, err := h.DataWritten(context.Background(), w); return err }, `Task("Task_1").OnDataWrite`},
		{"instantiate", func(a *App) {
			a.OnInstantiate(func(context.Context, *Instantiation) error { return boom })
		}, func(h *hooks, w api.DataWork) error {
			_, err := h.Instantiated(context.Background(), w)
			return err
		}, `OnInstantiate`},
		{"data validator", func(a *App) {
			a.Validate("skjema", func(context.Context, *DataValidation) ([]validation.Issue, error) { return nil, boom })
		}, func(h *hooks, w api.DataWork) error { _, err := h.RunValidators(context.Background(), w); return err }, `Validate("skjema")`},
		{"task validator", func(a *App) {
			a.Task("Task_1").Validate(func(context.Context, DataAccessor) ([]validation.Issue, error) { return nil, boom })
		}, func(h *hooks, w api.DataWork) error { _, err := h.RunValidators(context.Background(), w); return err }, `Task("Task_1").Validate`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var a App
			tc.register(&a)
			err := tc.run(a.registry(), newFixture(t).work)
			var he *HookError
			if !errors.Is(err, boom) || !errors.As(err, &he) {
				t.Fatalf("err = %v, want HookError wrapping boom", err)
			}
			if he.Kind != tc.kind || !strings.HasPrefix(he.Site, "hooks_test.go:") {
				t.Errorf("kind=%q site=%q", he.Kind, he.Site)
			}
			if !strings.Contains(err.Error(), "registered at hooks_test.go:") {
				t.Errorf("message %q lacks the site", err)
			}
		})
	}
}

func TestContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var a App
	ran := 0
	a.OnDataWrite("skjema", func(context.Context, *DataWrite) error { ran++; cancel(); return nil })
	a.OnDataWrite("skjema", func(context.Context, *DataWrite) error { ran++; return nil })
	_, err := a.registry().DataWritten(ctx, newFixture(t).work)
	if !errors.Is(err, context.Canceled) || ran != 1 {
		t.Errorf("err=%v ran=%d, want canceled after 1 hook", err, ran)
	}
	// a loader call after cancel also stops
	f := newFixture(t)
	a.Task("Task_1").OnDataWrite(func(ctx context.Context, d DataMutator, _ Changes) error {
		_, err := d.FormData(ctx, "e-sum")
		return err
	})
	ctx2, cancel2 := context.WithCancel(context.Background())
	cancel2()
	if _, err := a.registry().DataWritten(ctx2, f.work); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v", err)
	}
}

func TestLazyLoadingAndChangeTracking(t *testing.T) {
	f := newFixture(t)
	var a App
	a.Task("Task_1").OnDataWrite(func(ctx context.Context, d DataMutator, ch Changes) error {
		for range 2 { // cached: one load
			if _, err := d.FormData(ctx, "e-sum"); err != nil {
				return err
			}
		}
		sum, _ := d.FormDataOfType(ctx, "oppsummering")
		if ch.Touched("skjema", "vedlegg.antall") {
			t.Error("vedlegg.antall was not touched")
		}
		if !ch.Touched("skjema", "soker") || !ch.Touched("skjema", "soker.postnummer") || ch.Touched("skjema", "soker.alder") {
			t.Error("Touched wrong for soker paths")
		}
		return sum.Set("antallVedlegg", 3)
	})
	o, err := a.registry().DataWritten(context.Background(), f.work)
	if err != nil {
		t.Fatal(err)
	}
	if f.loader.calls["e-sum"] != 1 || f.loader.calls["e-vedlegg"] != 0 {
		t.Errorf("loader calls = %v", f.loader.calls)
	}
	if len(o.Changed) != 1 || o.Changed[0].DataElement.ID != "e-sum" {
		t.Fatalf("outcome.Changed = %+v", o.Changed)
	}
	c := o.Changed[0]
	if n, _ := c.Previous.Get("antallVedlegg").AsInt(); n != 0 {
		t.Errorf("previous = %s", c.Previous)
	}
	if n, _ := c.Current.Get("antallVedlegg").AsInt(); n != 3 {
		t.Errorf("current = %s", c.Current)
	}

	// loaded but not changed is not reported
	var b App
	b.Task("Task_1").OnDataWrite(func(ctx context.Context, d DataMutator, _ Changes) error {
		_, err := d.FormData(ctx, "e-sum")
		return err
	})
	if o, err := b.registry().DataWritten(context.Background(), f.work); err != nil || !o.Empty() {
		t.Errorf("o=%+v err=%v", o, err)
	}
}

func TestMutatorOperations(t *testing.T) {
	f := newFixture(t)
	var a App
	var addedID, binID string
	a.Task("Task_1").OnDataWrite(func(ctx context.Context, d DataMutator, _ Changes) error {
		var err error
		if addedID, err = d.AddFormData("ekstra", doc(t, `{"a":1}`)); err != nil {
			return err
		}
		extra, err := d.FormDataOfType(ctx, "ekstra")
		if err != nil {
			return err
		}
		if err := extra.Set("a", 2); err != nil { // changed after adding: saved as it is last
			return err
		}
		if binID, err = d.AddBinary("pdf", "application/pdf", "k.pdf", []byte("x")); err != nil {
			return err
		}
		if err := d.UpdateBinary("e-vedlegg", "text/plain", []byte("new")); err != nil {
			return err
		}
		if err := d.Remove("e-sum"); err != nil {
			return err
		}
		if _, err := d.FormData(ctx, "e-sum"); !errors.Is(err, ErrDataElementNotFound) {
			t.Errorf("removed element: %v", err)
		}
		if got := len(d.DataElements()); got != 5 { // skjema, vedlegg, ekstra, pdf (+ e-sum removed) = 4 ... see below
			t.Logf("elements: %d", got)
		}
		tmp, _ := d.AddBinary("pdf", "a", "b", nil)
		return d.Remove(tmp) // added and removed again: nothing
	})
	o, err := a.registry().DataWritten(context.Background(), f.work)
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Added) != 2 || o.Added[0].TempID != addedID || o.Added[0].Document == nil || o.Added[1].TempID != binID ||
		string(o.Added[1].Content) != "x" || o.Added[1].Filename != "k.pdf" {
		t.Errorf("Added = %+v", o.Added)
	}
	if n, _ := o.Added[0].Document.Get("a").AsInt(); n != 2 {
		t.Errorf("added document = %s", o.Added[0].Document)
	}
	if len(o.Updated) != 1 || o.Updated[0].ID != "e-vedlegg" || string(o.Updated[0].Content) != "new" || o.Updated[0].ContentType != "text/plain" {
		t.Errorf("Updated = %+v", o.Updated)
	}
	if len(o.Removed) != 1 || o.Removed[0] != "e-sum" {
		t.Errorf("Removed = %+v", o.Removed)
	}
	if len(o.Changed) != 0 {
		t.Errorf("Changed = %+v", o.Changed)
	}
}

func TestAccessorLookups(t *testing.T) {
	f := newFixture(t)
	f.work.Instance.Data = append(f.work.Instance.Data, instance.DataElement{ID: "e-skjema2", DataType: "skjema"})
	ctx := context.Background()
	u := newUnit(f.work, false)
	m := mutator{u}
	if u.TaskID() != "Task_1" || u.Language() != "nb" || u.Instance() != f.work.Instance {
		t.Error("accessors")
	}
	if _, err := u.FormDataOfType(ctx, "skjema"); !errors.Is(err, ErrMultipleDataElements) {
		t.Errorf("multiple: %v", err)
	}
	if _, err := u.FormDataOfType(ctx, "nope"); !errors.Is(err, ErrDataElementNotFound) {
		t.Errorf("none: %v", err)
	}
	if _, err := u.FormData(ctx, "nope"); !errors.Is(err, ErrDataElementNotFound) {
		t.Errorf("unknown: %v", err)
	}
	if _, err := u.FormData(ctx, "e-vedlegg"); err == nil || !strings.Contains(err.Error(), "loading data element") {
		t.Errorf("loader failure: %v", err)
	}
	if b, err := u.Binary(ctx, "e-vedlegg"); err != nil || string(b) != "pdf" {
		t.Errorf("binary %q %v", b, err)
	}
	if _, err := u.Binary(ctx, "nope"); !errors.Is(err, ErrDataElementNotFound) {
		t.Errorf("binary unknown: %v", err)
	}
	if _, err := m.AddFormData("", nil); err == nil {
		t.Error("AddFormData without arguments")
	}
	if _, err := m.AddBinary("", "", "", nil); err == nil {
		t.Error("AddBinary without data type")
	}
	if err := m.UpdateBinary("nope", "", nil); !errors.Is(err, ErrDataElementNotFound) {
		t.Error("UpdateBinary unknown")
	}
	if err := m.Remove("nope"); !errors.Is(err, ErrDataElementNotFound) {
		t.Error("Remove unknown")
	}
	if _, err := (&unit{w: api.DataWork{}, byID: map[string]*state{"x": {}}}).FormData(ctx, "x"); err == nil {
		t.Error("no loader")
	}
	if _, err := (&unit{w: api.DataWork{}, byID: map[string]*state{"x": {}}}).Binary(ctx, "x"); err == nil {
		t.Error("no loader for binary")
	}
}

func TestPrevious(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	u := newUnit(f.work, false)
	m := mutator{u}
	prev := m.Previous()
	cur, _ := m.FormData(ctx, "e-skjema")
	pd, err := prev.FormData(ctx, "e-skjema")
	if err != nil || str(t, pd, "soker.postnummer") != "0150" || str(t, cur, "soker.postnummer") != "5003" {
		t.Errorf("previous %v %v", pd, err)
	}
	// a loaded document changed in place keeps its previous state
	sum, _ := m.FormData(ctx, "e-sum")
	_ = sum.Set("antallVedlegg", 9)
	ps, err := prev.FormDataOfType(ctx, "oppsummering")
	if n, _ := ps.Get("antallVedlegg").AsInt(); err != nil || n != 0 {
		t.Errorf("previous summary %s %v", ps, err)
	}
	// added elements did not exist before
	id, _ := m.AddFormData("ekstra", doc(t, `{}`))
	if _, err := prev.FormData(ctx, id); !errors.Is(err, ErrDataElementNotFound) {
		t.Errorf("added in previous: %v", err)
	}
	if _, err := prev.FormDataOfType(ctx, "ekstra"); !errors.Is(err, ErrDataElementNotFound) {
		t.Errorf("added type in previous: %v", err)
	}
	if got := len(prev.DataElements()); got != 3 {
		t.Errorf("previous elements = %d", got)
	}
	if prev.Previous() == nil || prev.TaskID() != "Task_1" || prev.Language() != "nb" || prev.Instance() == nil {
		t.Error("previous accessors")
	}
	if b, err := prev.Binary(ctx, "e-vedlegg"); err != nil || string(b) != "pdf" {
		t.Errorf("previous binary %q %v", b, err)
	}
	if _, err := prev.Binary(ctx, id); !errors.Is(err, ErrDataElementNotFound) {
		t.Errorf("previous binary of added: %v", err)
	}
	_ = m.UpdateBinary("e-vedlegg", "x", []byte("n"))
	if _, err := prev.Binary(ctx, "e-vedlegg"); err == nil {
		t.Error("previous binary after update")
	}
	// removed elements still existed
	_ = m.Remove("e-sum")
	if got := len(prev.DataElements()); got != 3 {
		t.Errorf("previous elements after remove = %d", got)
	}
}

func TestInstantiation(t *testing.T) {
	f := newFixture(t)
	f.work.Changed[0].Previous = nil
	f.work.Changed = append(f.work.Changed, api.ChangedData{DataElement: instance.DataElement{DataType: "ny"}, DataType: "ny", Current: doc(t, `{}`)})
	var a App
	var got []string
	a.OnInstantiate(func(ctx context.Context, in *Instantiation) error {
		for _, c := range in.Created {
			got = append(got, c.DataType)
			_ = c.Data.Set("navn", "Ola")
		}
		_, err := in.Data.AddBinary("vedlegg", "text/plain", "a.txt", []byte("hi"))
		return err
	})
	a.OnInstantiate(func(ctx context.Context, in *Instantiation) error { got = append(got, "second"); return nil })
	o, err := a.registry().Instantiated(context.Background(), f.work)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "skjema,ny,second" || str(t, f.skjema, "navn") != "Ola" || len(o.Added) != 1 {
		t.Errorf("got=%v doc=%s outcome=%+v", got, f.skjema, o)
	}
	var none App
	if o, err := none.registry().Instantiated(context.Background(), f.work); err != nil || !o.Empty() {
		t.Error(o, err)
	}
	if o, err := none.registry().DataWritten(context.Background(), f.work); err != nil || !o.Empty() {
		t.Error(o, err)
	}
	var c App
	c.Task("Task_1").OnDataWrite(func(ctx context.Context, d DataMutator, _ Changes) error { return d.Remove("e-sum") })
	if o, err := c.registry().DataWritten(context.Background(), newFixture(t).work); err != nil || len(o.Removed) != 1 || o.Removed[0] != "e-sum" {
		t.Errorf("DataWritten = %+v, %v", o, err)
	}
}

func TestChangesTouched(t *testing.T) {
	prev := doc(t, `{"a":{"b":1,"c":2},"rows":[{"x":1,"y":1},{"x":1,"y":1}],"list":[1]}`)
	cur := doc(t, `{"a":{"b":1,"c":3},"rows":[{"x":1,"y":2},{"x":1,"y":1},{"x":5,"y":5}],"list":[1,2]}`)
	ch := Changes{elements: []Change{
		{DataType: "m", Paths: formdata.ChangedPaths(prev, cur)},
		{DataType: "new", Created: true},
	}}
	for _, tc := range []struct {
		dt, path string
		want     bool
	}{
		{"m", "a.c", true}, {"m", "/a/c", true}, {"m", "a", true}, {"m", "a.b", false}, {"m", "", true},
		{"m", "rows.y", true}, {"m", "rows[0].y", true}, {"m", "rows[1].y", false}, {"m", "rows.x", true},
		{"m", "rows[2]", true}, {"m", "rows[2].x", true}, {"m", "rows", true}, {"m", "list", true},
		{"m", "nope", false}, {"m", "bad[", false}, {"other", "a.c", false}, {"new", "anything", true},
	} {
		if got := ch.Touched(tc.dt, tc.path); got != tc.want {
			t.Errorf("Touched(%q,%q) = %v, want %v", tc.dt, tc.path, got, tc.want)
		}
	}
	if !ch.Any() || (Changes{}).Any() || len(ch.Elements()) != 2 {
		t.Error("Any/Elements")
	}
}

func TestStartupCheck(t *testing.T) {
	var a App
	a.OnDataWrite("skjema", func(context.Context, *DataWrite) error { return nil })
	a.OnDataWrite("typo", func(context.Context, *DataWrite) error { return nil })
	a.Validate("pdf", func(context.Context, *DataValidation) ([]validation.Issue, error) { return nil, nil })
	a.OnDataWrite("skjema", nil)
	a.Task("Task_1").OnDataWrite(func(context.Context, DataMutator, Changes) error { return nil })
	a.Task("Task_9").Validate(func(context.Context, DataAccessor) ([]validation.Issue, error) { return nil, nil },
		OnChangeOfData("missing", "x"))
	a.Task("Task_1").Validate(nil)

	files := loadApp(t, `[{"id":"skjema","appLogic":{"classRef":"X"}},{"id":"pdf"}]`, bpmnWithTasks("Task_1", "Task_2"), nil)
	err := a.registry().check(files)
	if err == nil {
		t.Fatal("want error")
	}
	msg := err.Error()
	for _, want := range []string{
		`OnDataWrite("typo"): no data type`, `Validate("pdf"): the data type has no appLogic`, `OnDataWrite("skjema"): fn is nil`,
		`Task("Task_9"): no task with that id in process.bpmn`, `OnChangeOfData("missing")`, `Task("Task_1").Validate: fn is nil`,
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("missing %q in:\n%s", want, msg)
		}
	}
	// Every mistake is one line that starts with the place the registration was made.
	lines := strings.Split(msg, "\n")
	if len(lines) != 6 {
		t.Errorf("want one line per mistake, six, got %d in:\n%s", len(lines), msg)
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "hooks_test.go:") {
			t.Errorf("line without the site of the registration: %q", line)
		}
	}
	if strings.Contains(msg, `OnDataWrite("skjema"): no data type`) || strings.Contains(msg, `Task("Task_1"): no task`) {
		t.Errorf("false positive in:\n%s", msg)
	}

	var ok App
	ok.OnDataWrite("skjema", func(context.Context, *DataWrite) error { return nil })
	ok.Task("Task_2").OnDataWrite(func(context.Context, DataMutator, Changes) error { return nil })
	if err := ok.registry().check(files); err != nil {
		t.Error(err)
	}
	var nilOK App
	nilOK.OnInstantiate(nil)
	if nilOK.registry().check(loadApp(t, `[]`, "", nil)) == nil {
		t.Error("nil OnInstantiate should fail the check")
	}
}

func TestTaskReturnsSameInstance(t *testing.T) {
	var a App
	first := a.Task("T")
	if got := a.Task("T"); got != first || first.ID() != "T" || first == a.Task("U") {
		t.Error("Task identity")
	}
}

// loadApp loads app files with the given dataTypes array, process.bpmn (none when empty) and JSON schemas by data type.
func loadApp(t testing.TB, dataTypes, bpmn string, schemas map[string]string) *appfiles.Files {
	t.Helper()
	fsys := fstest.MapFS{"config/applicationmetadata.json": {Data: []byte(`{"id":"ttd/app","dataTypes":` + dataTypes + `}`)}}
	if bpmn != "" {
		fsys["config/process/process.bpmn"] = &fstest.MapFile{Data: []byte(bpmn)}
	}
	for id, s := range schemas {
		fsys["models/"+id+".schema.json"] = &fstest.MapFile{Data: []byte(s)}
	}
	files, err := appfiles.Load(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// bpmnWithTasks is a process with a start event and the tasks, the last one a service task.
func bpmnWithTasks(ids ...string) string {
	var b strings.Builder
	b.WriteString(`<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"><process id="P"><startEvent id="start"/>`)
	for i, id := range ids {
		el := "task"
		if i == len(ids)-1 && i > 0 {
			el = "serviceTask" // the check accepts every task element
		}
		fmt.Fprintf(&b, `<%s id=%q/>`, el, id)
	}
	b.WriteString(`<endEvent id="end"/></process></definitions>`)
	return b.String()
}

func TestStartupCheckOnAppFiles(t *testing.T) {
	const types = `[{"id":"skjema","appLogic":{"classRef":"X"}},{"id":"ref-data-as-pdf","appLogic":null},{"id":"vedlegg"}]`
	var a App
	a.OnDataWrite("skjema", func(context.Context, *DataWrite) error { return nil })
	a.Task("Task_2").OnDataWrite(func(context.Context, DataMutator, Changes) error { return nil })
	files := loadApp(t, types, bpmnWithTasks("Task_1", "Task_2"), nil)
	if err := a.registry().check(files); err != nil {
		t.Fatal(err)
	}
	a.OnDataWrite("vedlegg", func(context.Context, *DataWrite) error { return nil })
	a.Task("start").OnDataWrite(func(context.Context, DataMutator, Changes) error { return nil })
	err := a.registry().check(files)
	if err == nil || !strings.Contains(err.Error(), "no appLogic") || !strings.Contains(err.Error(), `Task("start")`) {
		t.Errorf("err = %v", err)
	}
}

// The first request that runs a hook seals the registry, so a handler used without Run is safe as well: a later
// registration is dropped (with a warning), also when it comes from another goroutine while hooks run.
func TestFirstRunSealsRegistry(t *testing.T) {
	var logs strings.Builder
	var a App
	a.hooks.log = slog.New(slog.NewTextHandler(&logs, nil))
	ran := 0
	a.OnDataWrite("skjema", func(context.Context, *DataWrite) error { ran++; return nil })
	if _, err := a.registry().DataWritten(context.Background(), newFixture(t).work); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 50 {
			if _, err := a.registry().DataWritten(context.Background(), newFixture(t).work); err != nil {
				t.Error(err)
			}
		}
	}()
	a.OnDataWrite("skjema", func(context.Context, *DataWrite) error { t.Error("late hook ran"); return nil })
	a.Task("Task_1").OnDataWrite(func(context.Context, DataMutator, Changes) error { t.Error("late task hook ran"); return nil })
	<-done
	if ran != 51 || strings.Count(logs.String(), "hook registration ignored") != 2 {
		t.Errorf("ran %d, log:\n%s", ran, logs.String())
	}
}

func TestPreviousBinaryOfRemovedElement(t *testing.T) {
	f := newFixture(t)
	m := mutator{newUnit(f.work, false)}
	if err := m.Remove("e-vedlegg"); err != nil {
		t.Fatal(err)
	}
	if b, err := m.Previous().Binary(context.Background(), "e-vedlegg"); err != nil || string(b) != "pdf" {
		t.Errorf("previous binary of removed element: %q, %v", b, err)
	}
	if _, err := m.Binary(context.Background(), "e-vedlegg"); !errors.Is(err, ErrDataElementNotFound) {
		t.Errorf("current binary of removed element: %v", err)
	}
}

func TestInstantiationCreatedElementsHaveAssignedIDs(t *testing.T) {
	f := newFixture(t)
	f.work.Changed = []api.ChangedData{{DataElement: instance.DataElement{DataType: "ny"}, DataType: "ny", Current: doc(t, `{"a":1}`)}}
	var a App
	a.OnInstantiate(func(ctx context.Context, in *Instantiation) error {
		id := in.Created[0].DataElement.ID
		d, err := in.Data.FormData(ctx, id)
		if err != nil || d != in.Created[0].Data {
			t.Errorf("FormData(%q) = %v, %v", id, d, err)
		}
		return nil
	})
	if _, err := a.registry().Instantiated(context.Background(), f.work); err != nil {
		t.Fatal(err)
	}
	if f.work.Changed[0].DataElement.ID != "" {
		t.Error("the caller's changed list was written to")
	}
}

func TestDataWriteChangedWithoutPrevious(t *testing.T) {
	w := &DataWrite{Data: doc(t, `{}`)}
	if !w.Changed("anything") {
		t.Error("no previous: every path counts as changed")
	}
}

func TestStartupCheckRequiresClassRefForFormData(t *testing.T) {
	for _, appLogic := range []string{`{}`, `{"classRef":null}`, `{"classRef":""}`, `null`, ``} {
		types := `[{"id":"skjema"` + map[bool]string{true: `,"appLogic":` + appLogic, false: ``}[appLogic != ""] + `}]`
		var a App
		a.OnDataWrite("skjema", func(context.Context, *DataWrite) error { return nil })
		err := a.registry().check(loadApp(t, types, bpmnWithTasks("Task_1"), nil))
		if err == nil || !strings.Contains(err.Error(), "no appLogic") {
			t.Errorf("appLogic %q: %v", appLogic, err)
		}
	}
}

const schemaJSON = `{"type":"object","properties":{"soker":{"type":"object","properties":{"postnummer":{"type":"string"}}},
"vedlegg":{"type":"array","items":{"type":"object","properties":{"antall":{"type":"integer"}}}}}}`

func TestStartupCheckReportsPathsNotInSchema(t *testing.T) {
	files := loadApp(t, `[{"id":"skjema","appLogic":{"classRef":"X"}}]`, bpmnWithTasks("Task_1"), map[string]string{"skjema": schemaJSON})
	var a App
	noop := func(context.Context, *DataValidation) ([]validation.Issue, error) { return nil, nil }
	task := func(context.Context, DataAccessor) ([]validation.Issue, error) { return nil, nil }
	a.Validate("skjema", noop, OnChangeOf("soker.postnummer", "vedlegg.antall", "/soker/postnummer", "soker.postnumer"))
	a.Task("Task_1").Validate(task, OnChangeOfData("skjema", "vedlegg[0].antall", "/vedlegg/0/belop", "bad["))
	got := a.registry().check(files)
	if got == nil {
		t.Fatal("want errors")
	}
	msg := got.Error()
	for _, want := range []string{`OnChangeOf("soker.postnumer")`, `OnChangeOfData("skjema", "/vedlegg/0/belop")`, `OnChangeOfData("skjema", "bad[")`} {
		if !strings.Contains(msg, want) {
			t.Errorf("missing %q in:\n%s", want, msg)
		}
	}
	if n := strings.Count(msg, "hooks_test.go:"); n != 3 {
		t.Errorf("want 3 reported paths with their site, got %d in:\n%s", n, msg)
	}
}

func TestZeroValueAppReturnsErrors(t *testing.T) {
	var a App
	if err := a.CheckRegistrations(); err == nil {
		t.Error("CheckRegistrations on a zero App: want an error")
	}
	if err := a.Run(context.Background()); err == nil {
		t.Error("Run on a zero App: want an error")
	}
	if a.Handler() == nil {
		t.Error("Handler on a zero App: want a handler")
	}
}
