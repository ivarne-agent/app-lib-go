package appfiles

import (
	"os"
	"reflect"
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
