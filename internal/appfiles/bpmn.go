package appfiles

import (
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
)

// Process is what the runtime needs of config/process/process.bpmn: the start event, the tasks with their Altinn
// extension elements, and the task the process enters first. It is not a process engine.
type Process struct {
	// StartEvent is the id of the first start event.
	StartEvent string
	// Tasks are the task elements of the process in file order: task, userTask, serviceTask and the other
	// elements whose name ends in Task.
	Tasks []Task

	first    *Task
	firstErr error
}

// Task is one task element.
type Task struct {
	ID   string
	Name string
	// Type is the Altinn task type of the extension element (data, confirmation, feedback, ...), empty when the
	// task has none.
	Type    string
	Actions []Action
}

// Action is an action a task declares in its extension element.
type Action struct {
	ID   string
	Type string // ProcessAction or ServerAction
}

// Task returns the task with the id, or nil.
func (p *Process) Task(id string) *Task {
	for i := range p.Tasks {
		if p.Tasks[i].ID == id {
			return &p.Tasks[i]
		}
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
// runtime does not evaluate gateways yet; so is a start event that leads to anything but a task.
func (p *Process) FirstTask() (*Task, error) { return p.first, p.firstErr }

type bpmnElement struct {
	XMLName xml.Name
	ID      string `xml:"id,attr"`
	Name    string `xml:"name,attr"`
	Source  string `xml:"sourceRef,attr"`
	Target  string `xml:"targetRef,attr"`
	Ext     struct {
		TaskExt struct {
			TaskType string `xml:"taskType"`
			Actions  struct {
				Action []struct {
					Value string `xml:",chardata"`
					Type  string `xml:"type,attr"`
				} `xml:"action"`
			} `xml:"actions"`
		} `xml:"taskExtension"`
	} `xml:"extensionElements"`
}

type bpmnDefinitions struct {
	Process struct {
		Elements []bpmnElement `xml:",any"`
	} `xml:"process"`
}

func isTaskElement(name string) bool { return name == "task" || strings.HasSuffix(name, "Task") }

func parseProcess(data []byte) (*Process, error) {
	var defs bpmnDefinitions
	if err := xml.Unmarshal(data, &defs); err != nil {
		return nil, err
	}
	p := &Process{}
	var flows []bpmnElement
	kinds := map[string]string{} // element id -> element name
	for _, e := range defs.Process.Elements {
		name := e.XMLName.Local
		kinds[e.ID] = name
		switch {
		case name == "startEvent" && p.StartEvent == "":
			p.StartEvent = e.ID
		case name == "sequenceFlow":
			flows = append(flows, e)
		case isTaskElement(name):
			t := Task{ID: e.ID, Name: e.Name, Type: strings.TrimSpace(e.Ext.TaskExt.TaskType)}
			for _, a := range e.Ext.TaskExt.Actions.Action {
				t.Actions = append(t.Actions, Action{ID: strings.TrimSpace(a.Value), Type: actionType(a.Type)})
			}
			p.Tasks = append(p.Tasks, t)
		}
	}
	if p.StartEvent == "" {
		return nil, errors.New("the process has no start event")
	}

	var targets []string
	for _, f := range flows {
		if f.Source == p.StartEvent {
			targets = append(targets, f.Target)
		}
	}
	switch {
	case len(targets) == 0:
		p.firstErr = errors.New("process.bpmn: nothing follows the start event")
	case len(targets) > 1:
		p.firstErr = errors.New("process.bpmn: the start event has several outgoing flows")
	case isTaskElement(kinds[targets[0]]):
		p.first = p.Task(targets[0])
	case strings.HasSuffix(kinds[targets[0]], "Gateway"):
		p.firstErr = fmt.Errorf("process.bpmn: %s %q directly after the start event is not supported yet, gateways are not evaluated",
			kinds[targets[0]], targets[0])
	default:
		p.firstErr = fmt.Errorf("process.bpmn: the start event leads to %q, which is not a task", targets[0])
	}
	return p, nil
}

func actionType(t string) string {
	if strings.EqualFold(t, "serverAction") {
		return "ServerAction"
	}
	return "ProcessAction"
}
