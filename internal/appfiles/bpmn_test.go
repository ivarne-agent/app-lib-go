package appfiles

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// The reference app of docs/m3-reference, read in full.
func TestParseReferenceProcess(t *testing.T) {
	data, err := os.ReadFile("../../docs/m3-reference/config/process.bpmn")
	if err != nil {
		t.Fatal(err)
	}
	p, err := parseProcess(data)
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != "M3ReferenceProcess" || p.StartEvent != "StartEvent_1" || !reflect.DeepEqual(p.EndEvents, []string{"EndEvent_1"}) {
		t.Fatalf("id %q, start %q, ends %v", p.ID, p.StartEvent, p.EndEvents)
	}
	if len(p.DuplicateIDs) != 0 {
		t.Errorf("duplicates %v", p.DuplicateIDs)
	}
	first, err := p.FirstTask()
	if err != nil || first.ID != "Task_1" {
		t.Fatalf("FirstTask = %v, %v", first, err)
	}

	wantElements := map[string]Element{
		"StartEvent_1": {ID: "StartEvent_1", Kind: KindStartEvent, Tag: "startEvent", Outgoing: []string{"Flow_Start_Task1"}},
		"Task_1": {ID: "Task_1", Name: "Utfylling", Kind: KindTask, Tag: "task",
			Incoming: []string{"Flow_Start_Task1", "Flow_Reject"}, Outgoing: []string{"Flow_Task1_Gw1"}},
		"Gateway_1": {ID: "Gateway_1", Kind: KindExclusiveGateway, Tag: "exclusiveGateway",
			Incoming: []string{"Flow_Task1_Gw1"}, Outgoing: []string{"Flow_Gw1_Task2", "Flow_Gw1_Pdf"}},
		"Task_2": {ID: "Task_2", Name: "Bekreftelse", Kind: KindTask, Tag: "task",
			Incoming: []string{"Flow_Gw1_Task2"}, Outgoing: []string{"Flow_Task2_Gw2"}},
		"Gateway_2": {ID: "Gateway_2", Kind: KindExclusiveGateway, Tag: "exclusiveGateway",
			Incoming: []string{"Flow_Task2_Gw2"}, Outgoing: []string{"Flow_Reject", "Flow_Gw2_Pdf"}},
		"Task_Pdf": {ID: "Task_Pdf", Name: "PDF", Kind: KindServiceTask, Tag: "serviceTask",
			Incoming: []string{"Flow_Gw1_Pdf", "Flow_Gw2_Pdf"}, Outgoing: []string{"Flow_Pdf_End"}},
		"EndEvent_1": {ID: "EndEvent_1", Kind: KindEndEvent, Tag: "endEvent", Incoming: []string{"Flow_Pdf_End"}},
	}
	if !reflect.DeepEqual(p.Elements, wantElements) {
		t.Errorf("elements:\n got %+v\nwant %+v", p.Elements, wantElements)
	}

	wantFlows := []SequenceFlow{
		{ID: "Flow_Start_Task1", Source: "StartEvent_1", Target: "Task_1"},
		{ID: "Flow_Task1_Gw1", Source: "Task_1", Target: "Gateway_1"},
		{ID: "Flow_Gw1_Task2", Source: "Gateway_1", Target: "Task_2", Condition: []byte(`["equals", ["dataModel", "harKommentar"], "ja"]`)},
		{ID: "Flow_Gw1_Pdf", Source: "Gateway_1", Target: "Task_Pdf"},
		{ID: "Flow_Task2_Gw2", Source: "Task_2", Target: "Gateway_2"},
		{ID: "Flow_Reject", Source: "Gateway_2", Target: "Task_1", Condition: []byte(`["equals", ["gatewayAction"], "reject"]`)},
		{ID: "Flow_Gw2_Pdf", Source: "Gateway_2", Target: "Task_Pdf"},
		{ID: "Flow_Pdf_End", Source: "Task_Pdf", Target: "EndEvent_1"},
	}
	if !reflect.DeepEqual(p.Flows, wantFlows) {
		t.Errorf("flows:\n got %+v\nwant %+v", p.Flows, wantFlows)
	}
	if got := p.FlowsFrom("Gateway_2"); len(got) != 2 || got[0].ID != "Flow_Reject" || got[1].ID != "Flow_Gw2_Pdf" {
		t.Errorf("FlowsFrom(Gateway_2) = %+v", got)
	}

	wantGateways := []Gateway{{ID: "Gateway_1", Default: "Flow_Gw1_Pdf"}, {ID: "Gateway_2", Default: "Flow_Gw2_Pdf"}}
	if !reflect.DeepEqual(p.Gateways, wantGateways) || p.Gateway("Gateway_2") == nil || p.Gateway("Task_1") != nil {
		t.Errorf("gateways = %+v", p.Gateways)
	}

	wantTasks := []Task{
		{ID: "Task_1", Name: "Utfylling", Type: "data", Kind: KindTask},
		{ID: "Task_2", Name: "Bekreftelse", Type: "confirmation", Kind: KindTask,
			Actions: []Action{{"confirm", "ProcessAction"}, {"reject", "ProcessAction"}}},
		{ID: "Task_Pdf", Name: "PDF", Type: "pdf", Kind: KindServiceTask,
			PDF: &PDFConfig{FilenameTextResourceKey: "pdf.filename", AutoPDFTaskIDs: []string{"Task_1"}}},
	}
	if !reflect.DeepEqual(p.Tasks, wantTasks) {
		t.Errorf("tasks:\n got %+v\nwant %+v", p.Tasks, wantTasks)
	}
}

func TestParseProcessDetails(t *testing.T) {
	p, err := parseProcess([]byte(bpmnProcess(`
		<bpmn:startEvent id="S"><bpmn:outgoing> f1 </bpmn:outgoing></bpmn:startEvent>
		<bpmn:userTask id="U"/>
		<bpmn:exclusiveGateway id="G" default=" f3 "><bpmn:extensionElements><altinn:gatewayExtension>
			<altinn:connectedDataTypeId> model </altinn:connectedDataTypeId></altinn:gatewayExtension></bpmn:extensionElements></bpmn:exclusiveGateway>
		<bpmn:intermediateThrowEvent id="X"/>
		<bpmn:task id="G"/>
		<bpmn:serviceTask id="P"><bpmn:extensionElements><altinn:taskExtension><altinn:taskType>pdf</altinn:taskType>
			<altinn:pdfConfig/></altinn:taskExtension></bpmn:extensionElements></bpmn:serviceTask>
		<bpmn:sequenceFlow id="f1" sourceRef="S" targetRef="G"/>
		<bpmn:sequenceFlow id="f2" sourceRef="G" targetRef="U"><bpmn:conditionExpression>  </bpmn:conditionExpression></bpmn:sequenceFlow>
		<bpmn:sequenceFlow id="f3" sourceRef="G" targetRef="X"/>`)))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.DuplicateIDs, []string{"G"}) {
		t.Errorf("duplicates = %v", p.DuplicateIDs)
	}
	if e, _ := p.Element("G"); e.Kind != KindExclusiveGateway {
		t.Errorf("the first element with an id wins: %+v", e)
	}
	if e, _ := p.Element("U"); e.Kind != KindOther || e.Tag != "userTask" {
		t.Errorf("U = %+v", e)
	}
	if e, _ := p.Element("X"); e.Kind != KindOther || e.Tag != "intermediateThrowEvent" {
		t.Errorf("X = %+v", e)
	}
	if e, _ := p.Element("S"); !reflect.DeepEqual(e.Outgoing, []string{"f1"}) {
		t.Errorf("outgoing is trimmed: %q", e.Outgoing)
	}
	if g := p.Gateway("G"); g == nil || g.Default != "f3" || g.ConnectedDataTypeID != "model" {
		t.Errorf("gateway = %+v", g)
	}
	if c := p.Flows[1].Condition; c == nil || len(c) != 0 {
		t.Errorf("a blank condition is empty, not nil: %q", c)
	}
	if p.Flows[2].Condition != nil {
		t.Errorf("an absent condition is nil")
	}
	if u := p.Task("U"); u == nil || u.Kind != KindOther {
		t.Errorf("a userTask is still read as a task: %+v", u)
	}
	if pdf := p.Task("P"); pdf.PDF == nil || pdf.PDF.AutoPDFTaskIDs != nil {
		t.Errorf("an empty pdfConfig is present: %+v", pdf.PDF)
	}
}

const (
	testBPMNNS   = `xmlns:bpmn="http://www.omg.org/spec/BPMN/20100524/MODEL"`
	testAltinnNS = `xmlns:altinn="http://altinn.no/process"`
)

// PP-8: elements and attributes are matched by namespace, as .NET's XmlSerializer matches them, so Go and .NET see
// the same graph in a file.
func TestParseProcessNamespaces(t *testing.T) {
	head := `<bpmn:definitions ` + testBPMNNS + ` ` + testAltinnNS + ` xmlns:x="urn:other">`
	parseBody := func(t *testing.T, body string) *Process {
		t.Helper()
		p, err := parseProcess([]byte(head + `<bpmn:process id="P"><bpmn:startEvent id="S"/>` + body + `</bpmn:process></bpmn:definitions>`))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}

	p := parseBody(t, `<x:task id="XT"/><x:sequenceFlow id="xf" sourceRef="S" targetRef="XT"/>`)
	if len(p.Tasks) != 0 || len(p.Flows) != 0 || len(p.FlowsFrom("S")) != 0 {
		t.Errorf("foreign task and flow read: tasks %v, flows %v", p.Tasks, p.Flows)
	}
	if _, ok := p.Element("XT"); ok {
		t.Error("foreign element XT is an element")
	}

	p = parseBody(t, `<bpmn:task id="T1" x:id="T_shadow"/><bpmn:sequenceFlow id="f" sourceRef="S" targetRef="T1" x:targetRef="Other"/>`)
	if p.TaskIDs()[0] != "T1" || p.Flows[0].Target != "T1" {
		t.Errorf("a foreign attribute overrode a BPMN one: tasks %v, flows %+v", p.TaskIDs(), p.Flows)
	}

	p = parseBody(t, `<bpmn:task id="T1"><bpmn:extensionElements><x:taskExtension><x:taskType>pdf</x:taskType></x:taskExtension>
		<altinn:taskExtension><x:taskType>pdf</x:taskType></altinn:taskExtension></bpmn:extensionElements></bpmn:task>`)
	if p.Tasks[0].Type != "" {
		t.Errorf("a foreign taskType was read: %q", p.Tasks[0].Type)
	}

	// Actions: unqualified type as the apps write it, and altinn:type as .NET declares it.
	p = parseBody(t, `<bpmn:task id="T1"><bpmn:extensionElements><altinn:taskExtension><altinn:taskType>data</altinn:taskType>
		<altinn:actions><altinn:action type="serverAction">a</altinn:action><altinn:action altinn:type="serverAction">b</altinn:action>
		<altinn:action x:type="serverAction">c</altinn:action><altinn:action>d</altinn:action></altinn:actions>
		</altinn:taskExtension></bpmn:extensionElements></bpmn:task>`)
	want := []Action{{"a", "ServerAction"}, {"b", "ServerAction"}, {"c", "ProcessAction"}, {"d", "ProcessAction"}}
	if !reflect.DeepEqual(p.Tasks[0].Actions, want) {
		t.Errorf("actions = %v, want %v", p.Tasks[0].Actions, want)
	}

	// A default namespace works as well as a prefix.
	if _, err := parseProcess([]byte(`<definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL"><process id="P"><startEvent id="S"/></process></definitions>`)); err != nil {
		t.Errorf("default namespace: %v", err)
	}

	for name, doc := range map[string]string{
		"root not definitions":    `<foo ` + testBPMNNS + `><bpmn:process id="P"><bpmn:startEvent id="S"/></bpmn:process></foo>`,
		"definitions without ns":  `<definitions><process id="P"><startEvent id="S"/></process></definitions>`,
		"definitions in other ns": `<x:definitions xmlns:x="urn:other" ` + testBPMNNS + `><bpmn:process id="P"><bpmn:startEvent id="S"/></bpmn:process></x:definitions>`,
		"only a foreign process":  head + `<x:process id="X"><bpmn:startEvent id="S"/></x:process></bpmn:definitions>`,
	} {
		if _, err := parseProcess([]byte(doc)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// A foreign process beside the BPMN one is ignored: its id and elements are not merged in.
	p, err := parseProcess([]byte(head + `<bpmn:process id="P"><bpmn:startEvent id="S"/></bpmn:process><x:process id="X"><bpmn:task id="XT"/></x:process></bpmn:definitions>`))
	if err != nil || p.ID != "P" || len(p.Tasks) != 0 {
		t.Errorf("foreign process: %+v, %v", p, err)
	}
}

// PP-9 and PP-10: a second bpmn:process and a repeated attribute are refused rather than merged or overridden.
func TestParseProcessRefusesSecondProcessAndDuplicateAttributes(t *testing.T) {
	head := `<bpmn:definitions ` + testBPMNNS + ` ` + testAltinnNS + ` xmlns:x="urn:other">`
	for name, doc := range map[string]string{
		"two processes": head + `<bpmn:process id="P1"><bpmn:startEvent id="S1"/><bpmn:task id="A"/></bpmn:process>` +
			`<bpmn:process id="P2"><bpmn:startEvent id="S2"/><bpmn:task id="B"/></bpmn:process></bpmn:definitions>`,
		"duplicate id":              head + `<bpmn:process id="P"><bpmn:startEvent id="S" id="S2"/></bpmn:process></bpmn:definitions>`,
		"duplicate on an extension": head + `<bpmn:process id="P"><bpmn:startEvent id="S"/><altinn:x a="1" a="2"/></bpmn:process></bpmn:definitions>`,
		"duplicate expanded name":   `<bpmn:definitions ` + testBPMNNS + ` xmlns:x="urn:o" xmlns:y="urn:o"><bpmn:process id="P"><bpmn:startEvent id="S" x:a="1" y:a="2"/></bpmn:process></bpmn:definitions>`,
	} {
		if p, err := parseProcess([]byte(doc)); err == nil {
			t.Errorf("%s: accepted, %+v", name, p)
		}
	}
	// A collaboration with participants and one process is fine.
	if _, err := parseProcess([]byte(head + `<bpmn:collaboration id="C"><bpmn:participant id="Pa" processRef="P"/></bpmn:collaboration>` +
		`<bpmn:process id="P"><bpmn:startEvent id="S"/></bpmn:process></bpmn:definitions>`)); err != nil {
		t.Errorf("collaboration: %v", err)
	}
}

// The parser accepts every process.bpmn the repository and the Altinn Studio test apps have, and reads the same
// tasks and flows as a namespace-blind count of the file does.
func TestParseProcessKnownFiles(t *testing.T) {
	files, _ := filepath.Glob("../../examples/*/App/config/process/process.bpmn")
	more, _ := filepath.Glob("../../internal/*/testdata/*/App/config/process/process.bpmn")
	files = append(files, more...)
	more, _ = filepath.Glob("../../internal/testdata/App/config/process/process.bpmn")
	files = append(files, more...)
	files = append(files, "../../docs/m3-reference/config/process.bpmn")
	// The Altinn Studio checkout beside this one, when it is there.
	more, _ = filepath.Glob("../../../../altinn-studio/src/test/apps/*/App/config/process/process.bpmn")
	files = append(files, more...)
	if len(files) < 5 {
		t.Fatalf("found only %v", files)
	}
	taskRE := regexp.MustCompile(`<bpmn:(task|serviceTask|userTask) `)
	flowRE := regexp.MustCompile(`<bpmn:sequenceFlow `)
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		p, err := parseProcess(data)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		if !strings.Contains(string(data), "<bpmn:") {
			continue
		}
		if n := len(taskRE.FindAll(data, -1)); n != len(p.Tasks) {
			t.Errorf("%s: %d tasks, the file has %d", f, len(p.Tasks), n)
		}
		if n := len(flowRE.FindAll(data, -1)); n != len(p.Flows) {
			t.Errorf("%s: %d flows, the file has %d", f, len(p.Flows), n)
		}
		for _, task := range p.Tasks {
			if task.Type == "" && strings.Contains(string(data), "<altinn:taskType>") && task.Kind != KindOther {
				t.Errorf("%s: task %s has no type", f, task.ID)
			}
		}
	}
	t.Logf("parsed %d files", len(files))
}
