package appfiles

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// The namespaces of process.bpmn: BPMN's model and Altinn's extension elements.
const (
	bpmnNS   = "http://www.omg.org/spec/BPMN/20100524/MODEL"
	altinnNS = "http://altinn.no/process"
)

// Process is config/process/process.bpmn as read: the elements of the bpmn:process with their Altinn extension
// elements, and the sequence flows. Elements and attributes are matched by namespace as .NET's XmlSerializer
// matches them (Internal/Process/Elements): the root must be bpmn:definitions, elements of other namespaces are
// ignored, and BPMN attributes are unqualified. Within that, reading is lenient (any element whose name ends in
// Task is a task, unknown BPMN elements are kept as KindOther); internal/process checks the graph at startup and
// navigates it. A Process is not changed after ParseProcess.
type Process struct {
	// ID is the id of the bpmn:process element.
	ID string
	// StartEvent is the id of the first start event.
	StartEvent string
	// Tasks are the task elements of the process in file order: task, userTask, serviceTask and the other
	// elements whose name ends in Task.
	Tasks []Task
	// Elements are the flow elements by id: events, tasks, gateways and any other element with an id, except
	// sequence flows. When ids repeat, the first element wins and the id is in DuplicateIDs.
	Elements map[string]Element
	// Flows are the sequence flows in file order.
	Flows []SequenceFlow
	// Gateways are the exclusive gateways in file order.
	Gateways []Gateway
	// EndEvents are the ids of the end events in file order.
	EndEvents []string
	// DuplicateIDs lists ids used by more than one element or flow, in file order.
	DuplicateIDs []string

	first    *Task
	firstErr error

	// Indexes built by parseProcess, so lookups do not scan the file (PP-11).
	flowsFrom map[string][]SequenceFlow
	gateways  map[string]int // id -> index in Gateways, the first one wins
	tasks     map[string]int // id -> index in Tasks, the first one wins
}

// ElementKind is the BPMN element type of an Element.
type ElementKind uint8

// Element kinds.
const (
	KindStartEvent ElementKind = iota + 1
	KindEndEvent
	KindTask        // bpmn:task
	KindServiceTask // bpmn:serviceTask
	KindExclusiveGateway
	KindOther // any other element; startup rejects it when a flow reaches it
)

func (k ElementKind) String() string {
	switch k {
	case KindStartEvent:
		return "startEvent"
	case KindEndEvent:
		return "endEvent"
	case KindTask:
		return "task"
	case KindServiceTask:
		return "serviceTask"
	case KindExclusiveGateway:
		return "exclusiveGateway"
	}
	return "other"
}

// Element is one flow element of the process.
type Element struct {
	ID, Name string
	Kind     ElementKind
	// Tag is the local XML name, such as "task" or "userTask".
	Tag      string
	Incoming []string // flow ids from <incoming>
	Outgoing []string // flow ids from <outgoing>
}

// SequenceFlow is one bpmn:sequenceFlow.
type SequenceFlow struct {
	ID, Source, Target string
	// Condition is the conditionExpression text, trimmed; nil when the element is absent, empty when it is blank.
	Condition json.RawMessage
}

// Gateway is one bpmn:exclusiveGateway.
type Gateway struct {
	ID, Name            string
	Default             string // flow id, "" when none
	ConnectedDataTypeID string
}

// PDFConfig is altinn:pdfConfig of a task.
type PDFConfig struct {
	FilenameTextResourceKey string
	AutoPDFTaskIDs          []string
}

// Task is one task element.
type Task struct {
	ID   string
	Name string
	// Type is the Altinn task type of the extension element (data, confirmation, feedback, ...), empty when the
	// task has none.
	Type    string
	Actions []Action
	// Kind is KindTask for bpmn:task, KindServiceTask for bpmn:serviceTask and KindOther for other task elements.
	Kind ElementKind
	// PDF is the task's pdfConfig, nil when absent.
	PDF *PDFConfig
}

// Action is an action a task declares in its extension element.
type Action struct {
	ID   string
	Type string // ProcessAction or ServerAction
}

// Task returns the task with the id, or nil.
func (p *Process) Task(id string) *Task {
	if i, ok := p.tasks[id]; ok {
		return &p.Tasks[i]
	}
	return nil
}

// TaskIDs lists the ids of the tasks.
func (p *Process) TaskIDs() []string {
	ids := make([]string, len(p.Tasks))
	for i, t := range p.Tasks {
		ids[i] = t.ID
	}
	return ids
}

// FirstTask is the task the start event leads to. A gateway directly after the start event is an error, because the
// runtime does not evaluate gateways at instantiation; so is a start event that leads to anything but a task.
func (p *Process) FirstTask() (*Task, error) { return p.first, p.firstErr }

// Element returns the flow element with the id.
func (p *Process) Element(id string) (Element, bool) {
	e, ok := p.Elements[id]
	return e, ok
}

// Gateway returns the exclusive gateway with the id, or nil.
func (p *Process) Gateway(id string) *Gateway {
	if i, ok := p.gateways[id]; ok {
		return &p.Gateways[i]
	}
	return nil
}

// FlowsFrom returns the sequence flows whose sourceRef is id, in file order.
func (p *Process) FlowsFrom(id string) []SequenceFlow {
	return slices.Clone(p.flowsFrom[id])
}

type bpmnText struct {
	Text string `xml:",chardata"`
}

// The structs below name every element with its namespace. Attributes are read from Attrs with attr, which
// takes only unqualified ones: encoding/xml would match an attribute of any namespace by its local name.
type bpmnElement struct {
	XMLName   xml.Name
	Attrs     []xml.Attr `xml:",any,attr"`
	Incoming  []string   `xml:"http://www.omg.org/spec/BPMN/20100524/MODEL incoming"`
	Outgoing  []string   `xml:"http://www.omg.org/spec/BPMN/20100524/MODEL outgoing"`
	Condition *bpmnText  `xml:"http://www.omg.org/spec/BPMN/20100524/MODEL conditionExpression"`
	Ext       struct {
		TaskExt struct {
			TaskType string `xml:"http://altinn.no/process taskType"`
			Actions  struct {
				Action []struct {
					Value string     `xml:",chardata"`
					Attrs []xml.Attr `xml:",any,attr"`
				} `xml:"http://altinn.no/process action"`
			} `xml:"http://altinn.no/process actions"`
			PDF *struct {
				FilenameTextResourceKey string `xml:"http://altinn.no/process filenameTextResourceKey"`
				AutoPDFTaskIDs          struct {
					TaskID []string `xml:"http://altinn.no/process taskId"`
				} `xml:"http://altinn.no/process autoPdfTaskIds"`
			} `xml:"http://altinn.no/process pdfConfig"`
		} `xml:"http://altinn.no/process taskExtension"`
		GatewayExt struct {
			ConnectedDataTypeID string `xml:"http://altinn.no/process connectedDataTypeId"`
		} `xml:"http://altinn.no/process gatewayExtension"`
	} `xml:"http://www.omg.org/spec/BPMN/20100524/MODEL extensionElements"`
}

type xmlProcess struct {
	Attrs    []xml.Attr    `xml:",any,attr"`
	Elements []bpmnElement `xml:",any"`
}

type bpmnDefinitions struct {
	XMLName   xml.Name     `xml:"http://www.omg.org/spec/BPMN/20100524/MODEL definitions"`
	Processes []xmlProcess `xml:"http://www.omg.org/spec/BPMN/20100524/MODEL process"`
}

// attr returns the unqualified attribute with the local name, as XmlSerializer reads [XmlAttribute("name")].
func attr(attrs []xml.Attr, local string) string {
	for _, a := range attrs {
		if a.Name.Space == "" && a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

// actionType reads the type of an altinn:action: .NET declares it in the Altinn namespace (AltinnAction.cs:50), and
// XmlSerializer takes the unqualified form too, as the apps write it.
func actionType(attrs []xml.Attr) string {
	t := attr(attrs, "type")
	for _, a := range attrs {
		if t == "" && a.Name.Space == altinnNS && a.Name.Local == "type" {
			t = a.Value
		}
	}
	if strings.EqualFold(t, "serverAction") {
		return "ServerAction"
	}
	return "ProcessAction"
}

// checkDocument makes the checks encoding/xml does not: the root is bpmn:definitions, there is at most one
// bpmn:process, and no element repeats an attribute (not well-formed XML, which .NET's XmlReader refuses;
// encoding/xml keeps the last one).
func checkDocument(data []byte) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	depth, processes := 0, 0
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			seen := make(map[xml.Name]bool, len(t.Attr))
			for _, a := range t.Attr {
				if seen[a.Name] {
					return fmt.Errorf("line %d: element <%s> repeats the attribute %s", lineOf(data, d.InputOffset()), t.Name.Local, qualified(a.Name))
				}
				seen[a.Name] = true
			}
			if depth == 0 && t.Name != (xml.Name{Space: bpmnNS, Local: "definitions"}) {
				return fmt.Errorf("the root element is <%s> in namespace %q, not <definitions> in %q", t.Name.Local, t.Name.Space, bpmnNS)
			}
			if depth == 1 && t.Name == (xml.Name{Space: bpmnNS, Local: "process"}) {
				if processes++; processes > 1 {
					return errors.New("the file has more than one <bpmn:process>; the runtime supports one")
				}
			}
			depth++
		case xml.EndElement:
			depth--
		}
	}
	return nil
}

func qualified(n xml.Name) string {
	if n.Space == "" {
		return n.Local
	}
	return "{" + n.Space + "}" + n.Local
}

func lineOf(data []byte, offset int64) int {
	if offset > int64(len(data)) {
		offset = int64(len(data))
	}
	return bytes.Count(data[:offset], []byte("\n")) + 1
}

func isTaskElement(name string) bool { return name == "task" || strings.HasSuffix(name, "Task") }

func elementKind(name string) ElementKind {
	switch name {
	case "startEvent":
		return KindStartEvent
	case "endEvent":
		return KindEndEvent
	case "task":
		return KindTask
	case "serviceTask":
		return KindServiceTask
	case "exclusiveGateway":
		return KindExclusiveGateway
	}
	return KindOther
}

func trimAll(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	out := make([]string, len(s))
	for i, v := range s {
		out[i] = strings.TrimSpace(v)
	}
	return out
}

// ParseProcess reads a process.bpmn. Load does this for config/process/process.bpmn; it is exported for tests and
// tools that have only the file.
func ParseProcess(data []byte) (*Process, error) { return parseProcess(data) }

func parseProcess(data []byte) (*Process, error) {
	if err := checkDocument(data); err != nil {
		return nil, err
	}
	var defs bpmnDefinitions
	if err := xml.Unmarshal(data, &defs); err != nil {
		return nil, err
	}
	if len(defs.Processes) == 0 {
		return nil, errors.New("the file has no <bpmn:process>")
	}
	proc := defs.Processes[0]
	p := &Process{ID: attr(proc.Attrs, "id"), Elements: map[string]Element{},
		flowsFrom: map[string][]SequenceFlow{}, gateways: map[string]int{}, tasks: map[string]int{}}
	seen := map[string]bool{}
	for _, e := range proc.Elements {
		if e.XMLName.Space != bpmnNS {
			continue // XmlSerializer ignores elements of other namespaces
		}
		name := e.XMLName.Local
		id, elName := attr(e.Attrs, "id"), attr(e.Attrs, "name")
		if id != "" {
			if seen[id] {
				p.DuplicateIDs = append(p.DuplicateIDs, id)
			}
			seen[id] = true
		}
		if name == "sequenceFlow" {
			f := SequenceFlow{ID: id, Source: strings.TrimSpace(attr(e.Attrs, "sourceRef")), Target: strings.TrimSpace(attr(e.Attrs, "targetRef"))}
			if e.Condition != nil {
				f.Condition = json.RawMessage(strings.TrimSpace(e.Condition.Text))
			}
			p.Flows = append(p.Flows, f)
			p.flowsFrom[f.Source] = append(p.flowsFrom[f.Source], f)
			continue
		}
		kind := elementKind(name)
		if id != "" {
			if _, dup := p.Elements[id]; !dup {
				p.Elements[id] = Element{ID: id, Name: elName, Kind: kind, Tag: name,
					Incoming: trimAll(e.Incoming), Outgoing: trimAll(e.Outgoing)}
			}
		}
		switch {
		case kind == KindStartEvent:
			if p.StartEvent == "" {
				p.StartEvent = id
			}
		case kind == KindEndEvent:
			p.EndEvents = append(p.EndEvents, id)
		case kind == KindExclusiveGateway:
			if _, dup := p.gateways[id]; !dup {
				p.gateways[id] = len(p.Gateways)
			}
			p.Gateways = append(p.Gateways, Gateway{ID: id, Name: elName, Default: strings.TrimSpace(attr(e.Attrs, "default")),
				ConnectedDataTypeID: strings.TrimSpace(e.Ext.GatewayExt.ConnectedDataTypeID)})
		case isTaskElement(name):
			t := Task{ID: id, Name: elName, Type: strings.TrimSpace(e.Ext.TaskExt.TaskType), Kind: kind}
			for _, a := range e.Ext.TaskExt.Actions.Action {
				t.Actions = append(t.Actions, Action{ID: strings.TrimSpace(a.Value), Type: actionType(a.Attrs)})
			}
			if pc := e.Ext.TaskExt.PDF; pc != nil {
				t.PDF = &PDFConfig{FilenameTextResourceKey: strings.TrimSpace(pc.FilenameTextResourceKey),
					AutoPDFTaskIDs: trimAll(pc.AutoPDFTaskIDs.TaskID)}
			}
			if _, dup := p.tasks[id]; !dup {
				p.tasks[id] = len(p.Tasks)
			}
			p.Tasks = append(p.Tasks, t)
		}
	}
	if p.StartEvent == "" {
		return nil, errors.New("the process has no start event")
	}

	var targets []string
	for _, f := range p.flowsFrom[p.StartEvent] {
		targets = append(targets, f.Target)
	}
	switch {
	case len(targets) == 0:
		p.firstErr = errors.New("process.bpmn: nothing follows the start event")
	case len(targets) > 1:
		p.firstErr = errors.New("process.bpmn: the start event has several outgoing flows")
	case isTaskElement(p.Elements[targets[0]].Tag):
		p.first = p.Task(targets[0])
	case p.Elements[targets[0]].Kind == KindExclusiveGateway || strings.HasSuffix(p.Elements[targets[0]].Tag, "Gateway"):
		p.firstErr = fmt.Errorf("process.bpmn: %s %q directly after the start event is not supported yet, gateways are not evaluated",
			p.Elements[targets[0]].Tag, targets[0])
	default:
		p.firstErr = fmt.Errorf("process.bpmn: the start event leads to %q, which is not a task", targets[0])
	}
	return p, nil
}
