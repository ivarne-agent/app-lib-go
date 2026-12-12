package process

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/expr"
)

func bpmn(body string) string {
	return `<?xml version="1.0"?><bpmn:definitions xmlns:bpmn="http://www.omg.org/spec/BPMN/20100524/MODEL" xmlns:altinn="http://altinn.no/process">
<bpmn:process id="P">` + body + `</bpmn:process></bpmn:definitions>`
}

func task(id, typ string, outgoing ...string) string {
	return taskEl("task", id, typ, outgoing...)
}

func taskEl(el, id, typ string, outgoing ...string) string {
	s := fmt.Sprintf(`<bpmn:%s id="%s" name="%s name">`, el, id, id)
	for _, o := range outgoing {
		s += "<bpmn:outgoing>" + o + "</bpmn:outgoing>"
	}
	return s + `<bpmn:extensionElements><altinn:taskExtension><altinn:taskType>` + typ +
		`</altinn:taskType></altinn:taskExtension></bpmn:extensionElements></bpmn:` + el + `>`
}

func gateway(id, def string, outgoing ...string) string {
	s := fmt.Sprintf(`<bpmn:exclusiveGateway id="%s" default="%s">`, id, def)
	for _, o := range outgoing {
		s += "<bpmn:outgoing>" + o + "</bpmn:outgoing>"
	}
	return s + "</bpmn:exclusiveGateway>"
}

func flow(id, from, to string) string {
	return fmt.Sprintf(`<bpmn:sequenceFlow id="%s" sourceRef="%s" targetRef="%s"/>`, id, from, to)
}

func condFlow(id, from, to, cond string) string {
	return fmt.Sprintf(`<bpmn:sequenceFlow id="%s" sourceRef="%s" targetRef="%s"><bpmn:conditionExpression>%s</bpmn:conditionExpression></bpmn:sequenceFlow>`,
		id, from, to, cond)
}

const startToT1 = `<bpmn:startEvent id="S"/><bpmn:endEvent id="E"/>` + `<bpmn:sequenceFlow id="fs" sourceRef="S" targetRef="T1"/>`

func parse(t *testing.T, body string) *appfiles.Process {
	t.Helper()
	p, err := appfiles.ParseProcess([]byte(bpmn(body)))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func newModel(t *testing.T, body string) *Model {
	t.Helper()
	m, err := NewModel(parse(t, body), DefaultTaskTypes(), nil, func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// unchecked builds a model without the startup checks, to test navigation on graphs the checks refuse.
func unchecked(t *testing.T, body string) *Model {
	t.Helper()
	p := parse(t, body)
	m := &Model{p: p, types: DefaultTaskTypes(), byID: map[string]*appfiles.Task{}, conds: map[string]expr.Expr{}}
	for i := range p.Tasks {
		m.tasks = append(m.tasks, &p.Tasks[i])
		if _, dup := m.byID[p.Tasks[i].ID]; !dup {
			m.byID[p.Tasks[i].ID] = &p.Tasks[i]
		}
	}
	for _, f := range p.Flows {
		if f.Condition != nil {
			e, err := expr.Parse(f.Condition)
			if err != nil {
				t.Fatal(err)
			}
			m.conds[f.ID] = e
		}
	}
	return m
}

func TestReferenceModel(t *testing.T) {
	m := referenceModel(t)
	var ids []string
	for _, tk := range m.Tasks() {
		ids = append(ids, tk.ID)
	}
	if strings.Join(ids, ",") != "Task_1,Task_2,Task_Pdf" {
		t.Errorf("tasks = %v", ids)
	}
	if !m.IsServiceTask("Task_Pdf") || m.IsServiceTask("Task_1") || m.IsServiceTask("Gateway_1") {
		t.Error("IsServiceTask")
	}
	if !m.RejectAllowed("Task_2") || m.RejectAllowed("Task_1") || m.RejectAllowed("nope") {
		t.Error("RejectAllowed")
	}
	if tk, ok := m.Task("Task_2"); !ok || tk.Type != "confirmation" {
		t.Errorf("Task(Task_2) = %+v", tk)
	}
	if _, ok := m.Task("Gateway_1"); ok {
		t.Error("a gateway is not a task")
	}
}

func TestTasksListServiceTasksLast(t *testing.T) {
	m := newModel(t, startToT1+
		`<bpmn:serviceTask id="P"><bpmn:outgoing>f2</bpmn:outgoing><bpmn:extensionElements><altinn:taskExtension><altinn:taskType>pdf</altinn:taskType>
		<altinn:pdfConfig><altinn:autoPdfTaskIds><altinn:taskId>T1</altinn:taskId></altinn:autoPdfTaskIds></altinn:pdfConfig></altinn:taskExtension></bpmn:extensionElements></bpmn:serviceTask>`+
		task("T1", "data", "f1")+flow("f1", "T1", "P")+flow("f2", "P", "T2")+task("T2", "confirmation", "f3")+flow("f3", "T2", "E"))
	var ids []string
	for _, tk := range m.Tasks() {
		ids = append(ids, tk.ID)
	}
	if strings.Join(ids, ",") != "T1,T2,P" {
		t.Errorf("tasks = %v", ids)
	}
}

func TestStartupChecks(t *testing.T) {
	const pdfTask = `<bpmn:serviceTask id="P"><bpmn:extensionElements><altinn:taskExtension><altinn:taskType>pdf</altinn:taskType>
		</altinn:taskExtension></bpmn:extensionElements></bpmn:serviceTask>`
	tests := []struct {
		name     string
		body     string
		pdf      bool     // pdfLayout answer
		noTypes  []string // data types that do not exist
		findings []string // substrings, each must be in the error; none means valid
	}{
		{"valid", startToT1 + task("T1", "data") + flow("f1", "T1", "E"), false, nil, nil},
		{"user task", startToT1 + taskEl("userTask", "T1", "data") + flow("f1", "T1", "E"), false, nil,
			[]string{"Task 'T1' is a <bpmn:userTask> element"}},
		{"no task type", startToT1 + task("T1", " ") + flow("f1", "T1", "E"), false, nil,
			[]string{"Task 'T1' has no task type"}},
		{"unknown task type", startToT1 + task("T1", "signing") + flow("f1", "T1", "E"), false, nil,
			[]string{"Task 'T1' declares <altinn:taskType>signing</altinn:taskType>, which this runtime does not have. Known task types: 'confirmation', 'data', 'feedback', 'pdf'."}},
		{"pdf as task", startToT1 + task("T1", "pdf") + flow("f1", "T1", "E"), true, nil,
			[]string{"which is a service task, but is a <bpmn:task> element"}},
		{"data as service task", startToT1 + taskEl("serviceTask", "T1", "data") + flow("f1", "T1", "E"), false, nil,
			[]string{"which is not a service task, but is a <bpmn:serviceTask> element"}},
		{"pdf with nothing to render", startToT1 + task("T1", "data") + flow("f1", "T1", "P") + pdfTask + flow("f2", "P", "E"), false, nil,
			[]string{"PDF service task 'P' has nothing to render"}},
		{"pdf with a pdf layout", startToT1 + task("T1", "data") + flow("f1", "T1", "P") + pdfTask + flow("f2", "P", "E"), true, nil, nil},
		{"pdf without its data type", startToT1 + task("T1", "data") + flow("f1", "T1", "P") + pdfTask + flow("f2", "P", "E"), true,
			[]string{PDFDataType}, []string{"has no data type 'ref-data-as-pdf'"}},
		{"condition on the default", startToT1 + task("T1", "data") + flow("f1", "T1", "G") + gateway("G", "g2", "g1", "g2") +
			condFlow("g1", "G", "E", "true") + condFlow("g2", "G", "E", "false"), false, nil,
			[]string{"Exclusive gateway 'G' has a condition on its default, sequence flow 'g2'"}},
		{"unconditioned beside conditioned", startToT1 + task("T1", "data") + flow("f1", "T1", "G") + gateway("G", "", "g1", "g2") +
			condFlow("g1", "G", "E", "true") + flow("g2", "G", "E"), false, nil,
			[]string{"Exclusive gateway 'G' has outgoing sequence flows without a condition that are not its default: 'g2'.", `or make it the default with default="g2"`}},
		{"no conditions, two flows", startToT1 + task("T1", "data") + flow("f1", "T1", "G") + gateway("G", "", "g1", "g2") +
			flow("g1", "G", "E") + flow("g2", "G", "E"), false, nil,
			[]string{"without a condition that are not its default: 'g1', 'g2'. Only"}},
		{"no conditions, default and another", startToT1 + task("T1", "data") + flow("f1", "T1", "G") + gateway("G", "g2", "g1", "g2") +
			flow("g1", "G", "E") + flow("g2", "G", "E"), false, nil,
			[]string{"without a condition that are not its default: 'g1'"}},
		{"no conditions, one flow", startToT1 + task("T1", "data") + flow("f1", "T1", "G") + gateway("G", "", "g1") +
			flow("g1", "G", "E"), false, nil, nil},
		{"default only", startToT1 + task("T1", "data") + flow("f1", "T1", "G") + gateway("G", "g1", "g1") +
			flow("g1", "G", "E"), false, nil, nil},
		{"default not outgoing", startToT1 + task("T1", "data") + flow("f1", "T1", "G") + gateway("G", "nope", "g1") +
			flow("g1", "G", "E"), false, nil, []string{`Exclusive gateway 'G' has default="nope", which is not one of its outgoing`}},
		{"bad condition", startToT1 + task("T1", "data") + flow("f1", "T1", "G") + gateway("G", "g2", "g1", "g2") +
			condFlow("g1", "G", "E", `{"a":1}`) + flow("g2", "G", "E"), false, nil,
			[]string{"Sequence flow 'g1' has a condition that is not a valid expression"}},
		{"blank condition", startToT1 + task("T1", "data") + flow("f1", "T1", "G") + gateway("G", "g2", "g1", "g2") +
			condFlow("g1", "G", "E", " ") + flow("g2", "G", "E"), false, nil,
			[]string{"Sequence flow 'g1' has a condition that is not a valid expression"}},
		{"unknown target", startToT1 + task("T1", "data") + flow("f1", "T1", "X"), false, nil,
			[]string{"Sequence flow 'f1' has targetRef 'X', which is not an element of the process"}},
		{"unknown source", startToT1 + task("T1", "data") + flow("f1", "T1", "E") + flow("f2", "X", "E"), false, nil,
			[]string{"Sequence flow 'f2' has sourceRef 'X'"}},
		{"missing target", startToT1 + task("T1", "data") + `<bpmn:sequenceFlow id="f1" sourceRef="T1"/>`, false, nil,
			[]string{"Sequence flow 'f1' has no targetRef"}},
		{"unsupported element", startToT1 + task("T1", "data") + flow("f1", "T1", "X") + `<bpmn:intermediateThrowEvent id="X"/>` + flow("f2", "X", "E"), false, nil,
			[]string{"Sequence flow 'f1' connects <bpmn:intermediateThrowEvent> 'X'"}},
		{"dead end", startToT1 + task("T1", "data"), false, nil, []string{"<bpmn:task> 'T1' has no outgoing sequence flow"}},
		{"outgoing list differs", startToT1 + task("T1", "data") + flow("f1", "T1", "G") + gateway("G", "g1", "g1", "gx") +
			flow("g1", "G", "E"), false, nil,
			[]string{"Exclusive gateway 'G' lists the outgoing flows [g1, gx] in <bpmn:outgoing>, but the flows with sourceRef 'G' are [g1]"}},
		{"unknown connected data type", startToT1 + task("T1", "data") + flow("f1", "T1", "G") +
			`<bpmn:exclusiveGateway id="G" default="g1"><bpmn:outgoing>g1</bpmn:outgoing><bpmn:extensionElements><altinn:gatewayExtension><altinn:connectedDataTypeId>nope</altinn:connectedDataTypeId></altinn:gatewayExtension></bpmn:extensionElements></bpmn:exclusiveGateway>` +
			flow("g1", "G", "E"), false, []string{"nope"},
			[]string{"Exclusive gateway 'G' has connectedDataTypeId 'nope', which is not a data type"}},
		{"gateway loop", startToT1 + task("T1", "data") + flow("f1", "T1", "G1") + gateway("G1", "a", "a") + flow("a", "G1", "G2") +
			gateway("G2", "b", "b") + flow("b", "G2", "G1"), false, nil,
			[]string{"The exclusive gateways G1 -> G2 -> G1 lead to each other in a loop without a task."}},
		{"duplicate id", startToT1 + task("T1", "data") + flow("f1", "T1", "E") + flow("f1", "T1", "E"), false, nil,
			[]string{"The id 'f1' is used by more than one element."}},
		{"all findings at once", startToT1 + task("T1", "") + taskEl("userTask", "U", "data"), false, nil,
			[]string{"Task 'T1' has no task type", "Task 'U' is a <bpmn:userTask>", "'T1' has no outgoing"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exists := func(id string) bool { return !strings.Contains(strings.Join(tt.noTypes, "\x00")+"\x00", id+"\x00") }
			_, err := NewModel(parse(t, tt.body), DefaultTaskTypes(), func(string) bool { return tt.pdf }, exists)
			if len(tt.findings) == 0 {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil {
				t.Fatalf("no error, want %q", tt.findings)
			}
			for _, f := range tt.findings {
				if !strings.Contains(err.Error(), f) {
					t.Errorf("error %q\n does not contain %q", err, f)
				}
			}
		})
	}
	if _, err := NewModel(nil, nil, nil, nil); err == nil {
		t.Error("a nil process is an error")
	}
}

// conds answers each condition by its JSON text.
func conds(answers map[string]bool) Condition {
	return func(_ context.Context, _ Gateway, e expr.Expr) (bool, error) {
		v, ok := answers[e.String()]
		if !ok {
			return false, fmt.Errorf("unexpected %s", e)
		}
		return v, nil
	}
}

func TestNext(t *testing.T) {
	const (
		yes = `["equals","a","a"]`
		no  = `["equals","a","b"]`
		act = `["equals",["gatewayAction"],"reject"]`
	)
	end := Target{ID: "E", Kind: TargetEndEvent}
	t2 := Target{ID: "T2", Name: "T2 name", TaskType: "confirmation", Kind: TargetTask}
	head := startToT1 + task("T1", "data") + task("T2", "confirmation") + flow("t2", "T2", "E") + flow("f1", "T1", "G")
	tests := []struct {
		name    string
		body    string
		check   bool // build with the startup checks
		answers map[string]bool
		want    Target
		err     string
	}{
		{"direct", startToT1 + task("T1", "data") + task("T2", "confirmation") + flow("t2", "T2", "E") + flow("f1", "T1", "T2"),
			true, nil, t2, ""},
		{"end event", startToT1 + task("T1", "data") + flow("f1", "T1", "E"), true, nil, end, ""},
		{"service task", startToT1 + task("T1", "data") + flow("f1", "T1", "P") +
			`<bpmn:serviceTask id="P" name="Pdf"><bpmn:extensionElements><altinn:taskExtension><altinn:taskType>pdf</altinn:taskType></altinn:taskExtension></bpmn:extensionElements></bpmn:serviceTask>` +
			flow("p", "P", "E"), false, nil, Target{ID: "P", Name: "Pdf", TaskType: "pdf", Kind: TargetServiceTask}, ""},
		{"default only", head + gateway("G", "g1", "g1") + flow("g1", "G", "T2"), true, nil, t2, ""},
		{"one condition true", head + gateway("G", "g2", "g1", "g2") + condFlow("g1", "G", "T2", yes) + flow("g2", "G", "E"),
			true, map[string]bool{yes: true}, t2, ""},
		{"condition false takes default", head + gateway("G", "g2", "g1", "g2") + condFlow("g1", "G", "T2", no) + flow("g2", "G", "E"),
			true, map[string]bool{no: false}, end, ""},
		{"two conditions true", head + gateway("G", "", "g1", "g2") + condFlow("g1", "G", "T2", yes) + condFlow("g2", "G", "E", yes),
			true, map[string]bool{yes: true}, Target{}, `exclusive gateway "G" has 2 valid outgoing flows (g1, g2), expected 1`},
		{"none true, no default", head + gateway("G", "", "g1", "g2") + condFlow("g1", "G", "T2", no) + condFlow("g2", "G", "E", no),
			true, map[string]bool{no: false}, Target{}, `exclusive gateway "G" has no valid outgoing flow and no default flow`},
		{"chained gateways", head + gateway("G", "g2", "g1", "g2") + condFlow("g1", "G", "H", yes) + flow("g2", "G", "E") +
			gateway("H", "h2", "h1", "h2") + condFlow("h1", "H", "E", no) + flow("h2", "H", "T2"),
			true, map[string]bool{yes: true, no: false}, t2, ""},
		{"gatewayAction", head + gateway("G", "g2", "g1", "g2") + condFlow("g1", "G", "T2", act) + flow("g2", "G", "E"),
			true, map[string]bool{act: true}, t2, ""},
		{"flow without condition beside conditioned ones is valid", head + gateway("G", "", "g1", "g2") +
			condFlow("g1", "G", "T2", no) + flow("g2", "G", "E"), false, map[string]bool{no: false}, end, ""},
		{"flow without condition and a true one", head + gateway("G", "", "g1", "g2") +
			condFlow("g1", "G", "T2", yes) + flow("g2", "G", "E"), false, map[string]bool{yes: true}, Target{}, "2 valid outgoing flows"},
		{"no conditions, two flows", head + gateway("G", "", "g1", "g2") + flow("g1", "G", "T2") + flow("g2", "G", "E"),
			false, nil, Target{}, "2 valid outgoing flows"},
		{"no conditions, default and another", head + gateway("G", "g2", "g1", "g2") + flow("g1", "G", "T2") + flow("g2", "G", "E"),
			false, nil, t2, ""},
		{"two flows from a task", startToT1 + task("T1", "data") + task("T2", "confirmation") + flow("t2", "T2", "E") +
			flow("f1", "T1", "T2") + flow("f2", "T1", "E"), false, nil, Target{}, `multiple next elements found from "T1" (T2, E)`},
		{"nothing follows", startToT1 + task("T1", "data"), false, nil, Target{}, `no next element from "T1"`},
		{"gateway loop", startToT1 + task("T1", "data") + flow("f1", "T1", "G1") + gateway("G1", "a", "a") + flow("a", "G1", "G2") +
			gateway("G2", "b", "b") + flow("b", "G2", "G1"), false, nil, Target{}, `exclusive gateway "G1" is reached again`},
		{"to a start event", startToT1 + task("T1", "data") + flow("f1", "T1", "S"), false, nil, Target{}, "neither a task nor an end event"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var m *Model
			if tt.check {
				m = newModel(t, tt.body)
			} else {
				m = unchecked(t, tt.body)
			}
			got, err := m.Next(context.Background(), "T1", conds(tt.answers))
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("err = %v, want %q", err, tt.err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("Next = %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}
}

func TestNextConditionErrors(t *testing.T) {
	m := newModel(t, startToT1+task("T1", "data")+flow("f1", "T1", "G")+gateway("G", "g2", "g1", "g2")+
		`<bpmn:sequenceFlow id="g1" sourceRef="G" targetRef="E"><bpmn:conditionExpression>["dataModel","x"]</bpmn:conditionExpression></bpmn:sequenceFlow>`+
		flow("g2", "G", "E"))
	boom := errors.New("boom")
	var seen Gateway
	_, err := m.Next(context.Background(), "T1", func(_ context.Context, gw Gateway, _ expr.Expr) (bool, error) {
		seen = gw
		return false, boom
	})
	if !errors.Is(err, boom) || !strings.Contains(err.Error(), `exclusive gateway "G", sequence flow "g1"`) {
		t.Errorf("err = %v", err)
	}
	if seen != (Gateway{ID: "G"}) {
		t.Errorf("gateway = %+v", seen)
	}
	if _, err := m.Next(context.Background(), "T1", nil); err == nil {
		t.Error("conditions without an evaluator")
	}
	if _, err := m.Next(context.Background(), "nope", nil); err == nil || !strings.Contains(err.Error(), `"nope"`) {
		t.Errorf("unknown element: %v", err)
	}
}

func TestAllowedActions(t *testing.T) {
	for typ, want := range map[string][]string{
		"data": {"write"}, "feedback": {"write"}, "confirmation": {"confirm"}, "pdf": {"write"},
		"signing": {"sign", "write"}, "payment": {"pay", "write"}, "custom": {"custom"},
	} {
		if got := AllowedActions(typ); !reflect.DeepEqual(got, want) {
			t.Errorf("AllowedActions(%s) = %v, want %v", typ, got, want)
		}
	}
}

func TestMalformedProcessIsAnError(t *testing.T) {
	for name, body := range map[string]string{
		"task without id":    startToT1 + `<bpmn:task name="x"/>` + task("T1", "data") + flow("f1", "T1", "E"),
		"gateway without id": startToT1 + task("T1", "data") + flow("f1", "T1", "E") + `<bpmn:exclusiveGateway/>` + flow("g", "", "E"),
		"flow without id":    startToT1 + task("T1", "data") + `<bpmn:sequenceFlow sourceRef="T1" targetRef="E"/>`,
		"flow to nothing":    startToT1 + task("T1", "data") + `<bpmn:sequenceFlow id="f1"/>`,
		"pdf config empty": startToT1 + task("T1", "data") + flow("f1", "T1", "P") + flow("f2", "P", "E") +
			`<bpmn:serviceTask id="P"><bpmn:extensionElements><altinn:taskExtension><altinn:taskType>pdf</altinn:taskType><altinn:pdfConfig><altinn:autoPdfTaskIds><altinn:taskId> </altinn:taskId></altinn:autoPdfTaskIds></altinn:pdfConfig></altinn:taskExtension></bpmn:extensionElements></bpmn:serviceTask>`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewModel(parse(t, body), nil, nil, nil); err == nil {
				t.Error("no error")
			}
		})
	}
}

// PP-11: flows and gateways are looked up by id, so startup and Next are linear in the size of the file. With a
// linear scan per lookup they were quadratic: 2,000 gateways took 29 ms to check and 14 ms to navigate, 8,000
// took 0.56 s and 0.25 s, and 32,000 took 7.5 s and 3.5 s. The test compares 2,000 with 16,000 gateways: about 8
// times the time when linear, 64 times when quadratic.
func TestLongGatewayChainIsLinear(t *testing.T) {
	run := func(n int) time.Duration {
		var b strings.Builder
		b.WriteString(startToT1 + task("T1", "data", "f0") + flow("f0", "T1", "G0"))
		for i := range n {
			next := fmt.Sprintf("G%d", i+1)
			if i == n-1 {
				next = "E"
			}
			fmt.Fprintf(&b, `<bpmn:exclusiveGateway id="G%d"><bpmn:outgoing>g%d</bpmn:outgoing></bpmn:exclusiveGateway>`, i, i)
			b.WriteString(flow(fmt.Sprintf("g%d", i), fmt.Sprintf("G%d", i), next))
		}
		p := parse(t, b.String())
		start := time.Now()
		m, err := NewModel(p, DefaultTaskTypes(), nil, func(string) bool { return true })
		if err != nil {
			t.Fatal(err)
		}
		got, err := m.Next(context.Background(), "T1", conds(nil))
		if err != nil || got.ID != "E" {
			t.Fatalf("Next = %+v, %v", got, err)
		}
		return time.Since(start)
	}
	small := min(run(2_000), run(2_000), run(2_000))
	large := run(16_000)
	if large > 25*small && large > 200*time.Millisecond {
		t.Errorf("2,000 gateways took %v, 16,000 took %v: more than linear", small, large)
	}
	t.Logf("2,000 gateways %v, 16,000 %v", small, large)
}
