package appfiles

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestStandardize(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain", `{"a":1}`, `{"a":1}`},
		{"bom", "\ufeff{\"a\":1}", `{"a":1}`},
		{"line comment", "{\"a\":1 // c\n}", "{\"a\":1 \n}"},
		{"block comment", `{"a":/* c */1}`, `{"a": 1}`},
		{"trailing comma object", `{"a":1,}`, `{"a":1}`},
		{"trailing comma array", `[1,2, ]`, `[1,2 ]`},
		{"trailing comma before comment", "[1,\n// x\n]", "[1\n\n]"},
		{"slashes in strings are kept", `{"u":"http://x/*y*/,}"}`, `{"u":"http://x/*y*/,}"}`},
		{"escaped quote in string", `{"a":"q\" // not a comment"}`, `{"a":"q\" // not a comment"}`},
		{"comma between values is kept", `[1,2]`, `[1,2]`},
		{"unterminated string does not panic", `{"a":"x`, `{"a":"x`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string(standardize([]byte(tt.in)))
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoadFixture(t *testing.T) {
	f, err := Load(os.DirFS("../testdata"), "App")
	if err != nil {
		t.Fatal(err)
	}
	if f.Org() != "ttd" || f.App() != "testapp" {
		t.Fatalf("org/app = %s/%s", f.Org(), f.App())
	}
	if f.Policy() == nil || f.Process() == nil || f.Footer() == nil || f.Wwwroot() == nil {
		t.Fatal("expected policy, process, footer and wwwroot")
	}
	if got := f.CustomCSS(); len(got) != 1 || got[0] != "extra.css" {
		t.Fatalf("custom css = %v", got)
	}
	if m := f.Model("model"); m == nil || m.JSONSchema == nil || m.XSD == nil || m.Prefill != nil {
		t.Fatalf("model files = %+v", m)
	}
	if strings.HasPrefix(string(f.Policy()), "\ufeff") {
		t.Fatal("BOM not stripped")
	}
}

func TestLoadAcceptsRootDot(t *testing.T) {
	if _, err := Load(minimal(nil), "."); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(minimal(nil), ""); err != nil {
		t.Fatal(err)
	}
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name    string
		extra   map[string]string
		wantErr string
	}{
		{"missing metadata", map[string]string{"config/applicationmetadata.json": ""}, "application metadata file is missing"},
		{"broken metadata", map[string]string{"config/applicationmetadata.json": `{`}, "config/applicationmetadata.json"},
		{"metadata not an object", map[string]string{"config/applicationmetadata.json": `[]`}, "must be a JSON object"},
		{"id without slash", map[string]string{"config/applicationmetadata.json": `{"id":"nope"}`}, `"id" must be "org/app"`},
		{"id missing", map[string]string{"config/applicationmetadata.json": `{}`}, `"id" must be a string`},
		{"broken layout", map[string]string{"ui/form/layouts/a.json": `{"x":`}, "ui/form/layouts/a.json"},
		{"broken text", map[string]string{"config/texts/resource.nb.json": `nope`}, "config/texts/resource.nb.json"},
		{"broken assets", map[string]string{"config/assets.json": `{"scripts":"x"}`}, "config/assets.json"},
		{"layout not an object", map[string]string{"ui/form/layouts/a.json": `[]`}, "ui/form/layouts/a.json: must be a JSON object"},
		{"folder settings not an object", map[string]string{"ui/form/Settings.json": `[]`}, "ui/form/Settings.json: must be a JSON object"},
		{"global settings not an object", map[string]string{"ui/Settings.json": `"x"`}, "ui/Settings.json: must be a JSON object"},
		{"footer not an object", map[string]string{"ui/footer.json": `[]`}, "ui/footer.json: must be a JSON object"},
		{"text not an object", map[string]string{"config/texts/resource.nb.json": `[]`}, "config/texts/resource.nb.json"},
		{"text resources not a list", map[string]string{"config/texts/resource.nb.json": `{"resources":{}}`}, "config/texts/resource.nb.json"},
		{"options not a list", map[string]string{"options/o.json": `{}`}, "options/o.json"},
		{"option without label", map[string]string{"options/o.json": `[{"value":"a"}]`}, "options/o.json[0]: missing required property 'label'"},
		{"option with unknown property", map[string]string{"options/o.json": `[{"value":"a","label":"A","extra":1}]`}, "options/o.json[0].extra: unknown property"},
		{"option value of wrong type", map[string]string{"options/o.json": `[{"value":[1],"label":"A"}]`}, "options/o.json[0].value"},
		{"schema that cannot be parsed", map[string]string{"models/m.schema.json": `[]`}, "models/m.schema.json"},
		{"all problems are reported", map[string]string{"ui/form/layouts/a.json": `{`, "options/o.json": `[`}, "options/o.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(minimal(tt.extra), ".")
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestApplicationMetadata(t *testing.T) {
	f, err := Load(minimal(map[string]string{"config/applicationmetadata.json": `{
		"ID": "ttd/x", "Title": {"nb": "T"}, "unknownKey": {"a": 1}, "versionId": null,
		"onEntry": {"instanceSelection": {"sortDirection": "asc"}}, "autoDeleteOnProcessEnd": true}`}), ".")
	if err != nil {
		t.Fatal(err)
	}
	toMap := func(includeNulls bool) map[string]json.RawMessage {
		b, err := json.Marshal(f.ApplicationMetadata(map[string]bool{"x": true}, includeNulls))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}

	g := toMap(false)
	for k, want := range map[string]string{
		"id": `"ttd/x"`, "title": `{"nb":"T"}`, "unknownKey": `{"a":1}`, "autoDeleteOnProcessEnd": `true`,
		"disallowUserInstantiation": `false`, "features": `{"x":true}`,
		"onEntry": `{"instanceSelection":{"sortDirection":"asc"},"show":"new-instance"}`,
	} {
		if got := string(g[k]); got != want {
			t.Errorf("%s = %s, want %s", k, got, want)
		}
	}
	if _, ok := g["versionId"]; ok {
		t.Error("null property present without includeNulls")
	}
	if _, ok := g["ID"]; ok {
		t.Error("key case was not repaired")
	}
	if got := string(toMap(true)["versionId"]); got != "null" {
		t.Errorf("includeNulls: versionId = %s", got)
	}
}

func TestUIConfiguration(t *testing.T) {
	f, err := Load(minimal(map[string]string{
		"ui/Settings.json":        `{"ShowProgress": true, "unknown": 1, "navigationTitle": null}`,
		"ui/form/Settings.json":   `{"$schema":"s","pages":{"order":["a"],"hideCloseButton":null,"bogus":1},"junk":true}`,
		"ui/empty/layouts/a.json": `{}`,
	}), ".")
	if err != nil {
		t.Fatal(err)
	}
	ui, err := f.UIConfiguration()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ui)
	got := string(b)
	for _, want := range []string{
		`"folders":{"form":{"$schema":"s","pages":{"order":["a"]}}}`, // folder without Settings.json is left out, unknown keys and nulls dropped
		`"showProgress":true`, `"hideCloseButton":false`, `"autoSaveBehavior":"onChangeFormData"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("ui lacks %s:\n%s", want, got)
		}
	}
	for _, bad := range []string{"unknown", "navigationTitle", "bogus", "junk", `"empty"`} {
		if strings.Contains(got, bad) {
			t.Errorf("ui has %s:\n%s", bad, got)
		}
	}

	g, _ := Load(minimal(map[string]string{"ui/form/Settings.json": ""}), ".")
	if _, err := g.UIConfiguration(); err == nil {
		t.Error("expected an error without any folder settings")
	}
}

func TestTextAndLanguages(t *testing.T) {
	f, err := Load(minimal(map[string]string{
		"config/texts/resource.en.json": `{"language":"en","org":"ignored","id":"ignored","resources":[{"id":"a","value":"A","variables":[{"key":"k"}]},{"ID":"b"}]}`,
	}), ".")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(f.Text("ttd", "x", "en", true))
	want := `{"id":"ttd-x-en","org":"ttd","language":"en","resources":[{"id":"a","value":"A","variables":[{"key":"k"}]},{"id":"b","value":null,"variables":null}]}`
	if string(b) != want {
		t.Fatalf("with nulls:\n got %s\nwant %s", b, want)
	}
	b, _ = json.Marshal(f.Text("ttd", "x", "en", false))
	if strings.Contains(string(b), "null") {
		t.Fatalf("without nulls: %s", b)
	}
	if txt := f.Text("ttd", "x", "zz", false); txt != nil {
		t.Fatalf("unknown language gave %v", txt)
	}
}

func TestModelClassification(t *testing.T) {
	f, err := Load(minimal(map[string]string{
		"models/m.schema.json":      `{}`,
		"models/m.prefill.json":     `{}`,
		"models/m.validation.json":  `{}`,
		"models/m.calculation.json": `{}`,
		"models/m.xsd":              `<x/>`,
		"models/Model.cs":           `class X {}`,
		"models/other.json":         `{}`,
	}), ".")
	if err != nil {
		t.Fatal(err)
	}
	m := f.Model("m")
	if m == nil || m.JSONSchema == nil || m.Prefill == nil || m.Validation == nil || m.Calculation == nil || m.XSD == nil {
		t.Fatalf("model = %+v", m)
	}
	if f.Model("Model") != nil || f.Model("other") != nil {
		t.Fatal("unrelated files became models")
	}
}

func minimal(extra map[string]string) fstest.MapFS {
	m := fstest.MapFS{
		"config/applicationmetadata.json": {Data: []byte(`{"id":"ttd/x"}`)},
		"ui/form/Settings.json":           {Data: []byte(`{"pages":{"order":["a"]}}`)},
		"ui/form/layouts/a.json":          {Data: []byte(`{"data":{"layout":[]}}`)},
	}
	for k, v := range extra {
		if v == "" {
			delete(m, k)
			continue
		}
		m[k] = &fstest.MapFile{Data: []byte(v)}
	}
	return m
}

// TestApplicationMetadataMatchesDotNet compares both serialisations with what the .NET reference app wrote for the
// same applicationmetadata.json (testdata/dotnet-reference/README.md), byte for byte.
func TestApplicationMetadataMatchesDotNet(t *testing.T) {
	const dir = "testdata/dotnet-reference/"
	read := func(name string) string {
		b, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(b))
	}
	f, err := Load(minimal(map[string]string{"config/applicationmetadata.json": read("applicationmetadata.input.json")}), ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name         string
		includeNulls bool
		want         string
	}{
		{"REST endpoint writes nulls", true, read("applicationmetadata.rest.json")},
		{"global data omits nulls", false, read("applicationmetadata.global.json")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(f.ApplicationMetadata(nil, tt.includeNulls))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestApplicationMetadataDefaults(t *testing.T) {
	f, err := Load(minimal(map[string]string{"config/applicationmetadata.json": `{
		"id": "ttd/x", "externalApiIds": ["a"],
		"dataTypes": [{"id": "d", "enablePdfCreation": false, "unknown": 1, "appLogic": {"disallowUserCreate": true}}]}`}), ".")
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(f.ApplicationMetadata(nil, false))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"externalApiIds": `[]`, // set by the runtime, not read from the file
		"dataTypes": `[{"id":"d","appLogic":{"allowAnonymousOnStateless":false,"autoDeleteOnProcessEnd":false,` +
			`"disallowUserCreate":true,"disallowUserDelete":false},"maxCount":0,"minCount":0,"enablePdfCreation":false,` +
			`"enableFileScan":false,"validationErrorOnPendingFileScan":false,"enabledFileAnalysers":[],"enabledFileValidators":[]}]`,
		"altinnNugetVersion": `"9.0.0.0"`,
	} {
		if got := string(m[key]); got != want {
			t.Errorf("%s = %s, want %s", key, got, want)
		}
	}
}

func TestDataTypesAndMetadataAccessors(t *testing.T) {
	f, err := Load(minimal(map[string]string{"config/applicationmetadata.json": `{
		"id": "ttd/x", "disallowUserInstantiation": true, "promptForParty": "always", "onEntry": {"show": "select-instance"},
		"partyTypesAllowed": {"person": true},
		"dataTypes": [
			{"id": "form", "taskIds": ["T1"], "taskId": "Old", "appLogic": {"classRef": "X", "autoCreate": true}},
			{"ID": "empty", "AppLogic": {}},
			{"id": "blank", "appLogic": {"classRef": ""}},
			{"id": "null", "appLogic": {"classRef": null}},
			{"id": "file", "allowedContentTypes": ["application/pdf"]}]}`}), ".")
	if err != nil {
		t.Fatal(err)
	}
	if !f.DisallowUserInstantiation() || f.PromptForParty() != "always" || f.OnEntryShow() != "select-instance" {
		t.Errorf("accessors: %v %q %q", f.DisallowUserInstantiation(), f.PromptForParty(), f.OnEntryShow())
	}
	if p := f.PartyTypesAllowed(); p == nil || !p.Person || p.Organisation {
		t.Errorf("party types = %+v", p)
	}
	var ids []string
	for _, d := range f.DataTypes() {
		ids = append(ids, d.ID)
	}
	if got := strings.Join(ids, ","); got != "form,empty,blank,null,file" {
		t.Fatalf("data types = %s", got)
	}

	// One rule for form data: appLogic with a non-empty classRef. The others hold no form data.
	for id, want := range map[string]bool{"form": true, "empty": false, "blank": false, "null": false, "file": false} {
		if got := f.DataType(id).IsFormData(); got != want {
			t.Errorf("%s.IsFormData() = %v, want %v", id, got, want)
		}
	}
	form := f.DataType("form")
	if !form.AutoCreate() || !form.BoundTo("T1") || form.BoundTo("Old") || form.BoundTo("") || !form.HasTaskBinding() {
		t.Errorf("form = %+v: the task binding is taskIds only", form)
	}
	if f.DataType("file").AutoCreate() || f.DataType("file").HasTaskBinding() || f.DataType("nope") != nil {
		t.Error("data type without app logic or binding")
	}
}

func TestAccessorsOfAppWithoutDataTypes(t *testing.T) {
	f, err := Load(minimal(nil), ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(f.DataTypes()) != 0 || f.PartyTypesAllowed() != nil || f.DisallowUserInstantiation() || f.OnEntryShow() != "" || f.Process() != nil {
		t.Fatal("an app with only an id has no data types, party types, entry or process")
	}
}

func TestMetadataAccessorErrors(t *testing.T) {
	for name, meta := range map[string]string{
		"data types not a list":     `{"id":"ttd/x","dataTypes":{}}`,
		"data type without id":      `{"id":"ttd/x","dataTypes":[{"appLogic":{}}]}`,
		"party types not an object": `{"id":"ttd/x","partyTypesAllowed":[]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Load(minimal(map[string]string{"config/applicationmetadata.json": meta}), ".")
			if err == nil || !strings.Contains(err.Error(), "config/applicationmetadata.json") {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func bpmnProcess(body string) string {
	return `<?xml version="1.0"?><bpmn:definitions xmlns:bpmn="http://www.omg.org/spec/BPMN/20100524/MODEL" xmlns:altinn="http://altinn.no/process">
<bpmn:process id="P">` + body + `</bpmn:process></bpmn:definitions>`
}

func TestProcess(t *testing.T) {
	const flow = `<bpmn:sequenceFlow id="f1" sourceRef="Start" targetRef="%s"/>`
	tests := []struct {
		name, body string
		first      string // id of the first task
		firstErr   string
	}{
		{"task", `<bpmn:startEvent id="Start"/><bpmn:task id="T1"/>` + fmt.Sprintf(flow, "T1"), "T1", ""},
		{"user task first", `<bpmn:startEvent id="Start"/><bpmn:userTask id="T1"/>` + fmt.Sprintf(flow, "T1"), "T1", ""},
		{"service task first", `<bpmn:startEvent id="Start"/><bpmn:serviceTask id="T1"/>` + fmt.Sprintf(flow, "T1"), "T1", ""},
		{"flow order does not matter", `<bpmn:startEvent id="Start"/><bpmn:sequenceFlow id="x" sourceRef="T1" targetRef="End"/><bpmn:task id="T1"/><bpmn:endEvent id="End"/>` +
			fmt.Sprintf(flow, "T1"), "T1", ""},
		{"gateway after start", `<bpmn:startEvent id="Start"/><bpmn:exclusiveGateway id="G"/><bpmn:task id="A"/><bpmn:task id="B"/>` +
			fmt.Sprintf(flow, "G") + `<bpmn:sequenceFlow id="f2" sourceRef="G" targetRef="A"/><bpmn:sequenceFlow id="f3" sourceRef="G" targetRef="B"/>`,
			"", `exclusiveGateway "G" directly after the start event is not supported`},
		{"two flows from start", `<bpmn:startEvent id="Start"/><bpmn:task id="A"/><bpmn:task id="B"/>` + fmt.Sprintf(flow, "A") +
			`<bpmn:sequenceFlow id="f2" sourceRef="Start" targetRef="B"/>`, "", "several outgoing flows"},
		{"nothing after start", `<bpmn:startEvent id="Start"/><bpmn:task id="A"/>`, "", "nothing follows the start event"},
		{"end event after start", `<bpmn:startEvent id="Start"/><bpmn:endEvent id="End"/>` + fmt.Sprintf(flow, "End"), "", "not a task"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := Load(minimal(map[string]string{"config/process/process.bpmn": bpmnProcess(tt.body)}), ".")
			if err != nil {
				t.Fatal(err)
			}
			first, err := f.Process().FirstTask()
			switch {
			case tt.firstErr != "":
				if err == nil || !strings.Contains(err.Error(), tt.firstErr) {
					t.Fatalf("FirstTask err = %v, want %q", err, tt.firstErr)
				}
			case err != nil || first == nil || first.ID != tt.first:
				t.Fatalf("FirstTask = %+v, %v, want %s", first, err, tt.first)
			}
			if f.Process().StartEvent != "Start" {
				t.Errorf("start event = %q", f.Process().StartEvent)
			}
		})
	}
}

func TestProcessTasks(t *testing.T) {
	f, err := Load(minimal(map[string]string{"config/process/process.bpmn": bpmnProcess(`
		<bpmn:startEvent id="Start"/>
		<bpmn:task id="Task_1" name="Utfylling"><bpmn:extensionElements><altinn:taskExtension>
			<altinn:taskType>data</altinn:taskType>
			<altinn:actions><altinn:action>reject</altinn:action><altinn:action type="serverAction"> sign </altinn:action></altinn:actions>
		</altinn:taskExtension></bpmn:extensionElements></bpmn:task>
		<bpmn:userTask id="U1"/><bpmn:serviceTask id="Pdf"/><bpmn:exclusiveGateway id="G"/><bpmn:endEvent id="End"/>`)}), ".")
	if err != nil {
		t.Fatal(err)
	}
	p := f.Process()
	if got := strings.Join(p.TaskIDs(), ","); got != "Task_1,U1,Pdf" {
		t.Fatalf("task ids = %s", got)
	}
	t1 := p.Task("Task_1")
	if t1.Name != "Utfylling" || t1.Type != "data" || len(t1.Actions) != 2 ||
		t1.Actions[0] != (Action{"reject", "ProcessAction"}) || t1.Actions[1] != (Action{"sign", "ServerAction"}) {
		t.Fatalf("Task_1 = %+v", t1)
	}
	if p.Task("G") != nil || p.Task("End") != nil {
		t.Error("gateways and events are not tasks")
	}
}

func TestLoadRejectsBrokenProcess(t *testing.T) {
	for name, bpmn := range map[string]string{
		"not xml":  `<a>`,
		"no start": bpmnProcess(`<bpmn:task id="T"/>`),
	} {
		_, err := Load(minimal(map[string]string{"config/process/process.bpmn": bpmn}), ".")
		if err == nil || !strings.Contains(err.Error(), "config/process/process.bpmn") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestSchemaAccessor(t *testing.T) {
	f, err := Load(minimal(map[string]string{"models/m.schema.json": `{"type":"object","properties":{"a":{"type":"string"}}}`, "models/n.xsd": `<x/>`}), ".")
	if err != nil {
		t.Fatal(err)
	}
	if f.Schema("m") == nil || f.Schema("n") != nil || f.Schema("none") != nil {
		t.Fatal("only a data type with a schema file has a schema")
	}
}

func TestOptionsAreParsedAtLoad(t *testing.T) {
	f, err := Load(minimal(map[string]string{"options/o.json": "[ // c\n {\"value\":2,\"label\":\"A\",},\n {\"value\":true,\"label\":\"B\",\"tags\":{\"k\":\"v\"}}]"}), ".")
	if err != nil {
		t.Fatal(err)
	}
	opts, ok := f.Options("o")
	if !ok || len(opts) != 2 || opts[0].Value != float64(2) || opts[1].Value != true || opts[1].Tags["k"] != "v" {
		t.Fatalf("options = %+v, %v", opts, ok)
	}
	if _, ok := f.Options("none"); ok {
		t.Error("an unknown code list exists")
	}
}
