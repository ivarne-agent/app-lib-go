// Package process is the process definition as the runtime uses it: the checked BPMN model, navigation through
// exclusive gateways, the transition a process/next computes, and the workflow engine steps that carry it out
// (design/process.md sections 1.4, 2.8, 5). It does no I/O: gateway conditions are evaluated by the caller.
package process

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/expr"
)

// TaskTypes says which task types the runtime has and whether each is a service task type.
type TaskTypes map[string]bool // "data": false, "confirmation": false, "feedback": false, "pdf": true

// Task types the runtime has.
const (
	TaskTypeData         = "data"
	TaskTypeConfirmation = "confirmation"
	TaskTypeFeedback     = "feedback"
	TaskTypePDF          = "pdf"
)

// PDFDataType is the data type the pdf service task stores its PDF as.
const PDFDataType = "ref-data-as-pdf"

// DefaultTaskTypes returns the task types of the M3 runtime.
func DefaultTaskTypes() TaskTypes {
	return TaskTypes{TaskTypeData: false, TaskTypeConfirmation: false, TaskTypeFeedback: false, TaskTypePDF: true}
}

// isBuiltInServiceTaskType is used where no TaskTypes is at hand: AllowedActions and a transition read back from a
// payload.
func isBuiltInServiceTaskType(t string) bool { return DefaultTaskTypes()[t] }

// Model is the process definition checked and ready to navigate. Built once at startup; safe for concurrent use.
type Model struct {
	p     *appfiles.Process
	types TaskTypes
	tasks []*appfiles.Task
	byID  map[string]*appfiles.Task // the first task with the id
	conds map[string]expr.Expr      // flow id -> parsed condition
}

// NewModel parses the conditions and runs the startup checks of design/process.md 5.2. pdfLayout reports whether
// ui/{taskID}/Settings.json names an existing pdfLayoutName; dataTypeExists checks connectedDataTypeId and the PDF
// data type. A nil pdfLayout answers false; a nil dataTypeExists skips the data type checks. Every finding is
// collected into one error.
func NewModel(p *appfiles.Process, types TaskTypes, pdfLayout func(taskID string) bool, dataTypeExists func(id string) bool) (*Model, error) {
	if p == nil {
		return nil, errors.New("process: the app has no process definition")
	}
	if types == nil {
		types = DefaultTaskTypes()
	}
	m := &Model{p: p, types: types, byID: map[string]*appfiles.Task{}, conds: map[string]expr.Expr{}}
	var findings []string
	add := func(format string, args ...any) { findings = append(findings, fmt.Sprintf(format, args...)) }

	for _, id := range p.DuplicateIDs {
		add("The id '%s' is used by more than one element.", id)
	}

	hasPDF := false
	for i := range p.Tasks {
		t := &p.Tasks[i]
		if t.ID == "" {
			add("A task element (name %q) has no id.", t.Name)
			continue
		}
		el := p.Elements[t.ID]
		if t.Kind != appfiles.KindTask && t.Kind != appfiles.KindServiceTask {
			add("Task '%s' is a <bpmn:%s> element. Only <bpmn:task> and <bpmn:serviceTask> are tasks.", t.ID, el.Tag)
			continue
		}
		m.tasks = append(m.tasks, t)
		if _, dup := m.byID[t.ID]; !dup {
			m.byID[t.ID] = t
		}
		if strings.TrimSpace(t.Type) == "" {
			add("Task '%s' has no task type: its <altinn:taskType> is missing or blank.", t.ID)
			continue
		}
		service, known := types[t.Type]
		if !known {
			add("Task '%s' declares <altinn:taskType>%s</altinn:taskType>, which this runtime does not have. Known task types: %s.",
				t.ID, t.Type, knownTypes(types))
			continue
		}
		switch {
		case service && t.Kind != appfiles.KindServiceTask:
			add("Task '%s' declares <altinn:taskType>%s</altinn:taskType>, which is a service task, but is a <bpmn:task> element. Change it to a <bpmn:serviceTask> element.", t.ID, t.Type)
		case !service && t.Kind == appfiles.KindServiceTask:
			add("Task '%s' declares <altinn:taskType>%s</altinn:taskType>, which is not a service task, but is a <bpmn:serviceTask> element. Change it to a <bpmn:task> element.", t.ID, t.Type)
		}
		if t.Type == TaskTypePDF {
			hasPDF = true
			if !hasAutoPDFTask(t) && (pdfLayout == nil || !pdfLayout(t.ID)) {
				add("PDF service task '%s' has nothing to render. List the tasks to include in <altinn:pdfConfig><altinn:autoPdfTaskIds>, or set pdfLayoutName in 'ui/%s/Settings.json' to an existing layout.", t.ID, t.ID)
			}
		}
	}
	// .NET lists bpmn:task elements before bpmn:serviceTask elements (ProcessReader.GetProcessTasks).
	sort.SliceStable(m.tasks, func(i, j int) bool {
		return m.tasks[i].Kind == appfiles.KindTask && m.tasks[j].Kind == appfiles.KindServiceTask
	})
	if hasPDF && dataTypeExists != nil && !dataTypeExists(PDFDataType) {
		add("The process has a pdf service task, but applicationmetadata.json has no data type '%s'.", PDFDataType)
	}

	for _, f := range p.Flows {
		if f.ID == "" {
			add("A sequence flow from '%s' to '%s' has no id.", f.Source, f.Target)
		}
		for _, end := range [][2]string{{"sourceRef", f.Source}, {"targetRef", f.Target}} {
			el, ok := p.Elements[end[1]]
			switch {
			case end[1] == "":
				add("Sequence flow '%s' has no %s.", f.ID, end[0])
			case !ok:
				add("Sequence flow '%s' has %s '%s', which is not an element of the process.", f.ID, end[0], end[1])
			case el.Kind == appfiles.KindOther && !isTaskTag(el.Tag):
				add("Sequence flow '%s' connects <bpmn:%s> '%s', which the runtime does not support.", f.ID, el.Tag, el.ID)
			}
		}
		if f.Condition != nil {
			e, err := expr.Parse(f.Condition)
			if err != nil {
				add("Sequence flow '%s' has a condition that is not a valid expression: %v", f.ID, err)
				continue
			}
			m.conds[f.ID] = e
		}
	}

	for _, id := range sortedElementIDs(p) {
		el := p.Elements[id]
		switch el.Kind {
		case appfiles.KindStartEvent, appfiles.KindTask, appfiles.KindServiceTask, appfiles.KindExclusiveGateway:
			if len(p.FlowsFrom(id)) == 0 {
				add("<bpmn:%s> '%s' has no outgoing sequence flow.", el.Tag, id)
			}
		}
	}

	for _, gw := range p.Gateways {
		if gw.ID == "" {
			add("An exclusive gateway (name %q) has no id.", gw.Name)
			continue
		}
		flows := p.FlowsFrom(gw.ID)
		var def *appfiles.SequenceFlow
		anyCond := false
		var ids []string
		for i := range flows {
			ids = append(ids, flows[i].ID)
			if flows[i].ID == gw.Default {
				def = &flows[i]
			}
			if flows[i].Condition != nil {
				anyCond = true
			}
		}
		if gw.Default != "" && def == nil {
			add("Exclusive gateway '%s' has default=\"%s\", which is not one of its outgoing sequence flows.", gw.ID, gw.Default)
		}
		if def != nil && def.Condition != nil {
			add("Exclusive gateway '%s' has a condition on its default, sequence flow '%s'. The gateway takes its default only when no other flow's condition holds, and never evaluates the default's own condition. Remove the condition from '%s', or remove default=\"%s\" from the gateway so the condition is evaluated.",
				gw.ID, def.ID, def.ID, def.ID)
		}
		// .NET's check for a gateway without app gateway code: only a single flow without default may go without a
		// condition (ProcessTaskConfigurationValidationService.ValidateExclusiveGateways).
		if anyCond || gw.Default != "" || len(flows) != 1 {
			var unconditioned []string
			for _, f := range flows {
				if f.ID != gw.Default && f.Condition == nil {
					unconditioned = append(unconditioned, "'"+f.ID+"'")
				}
			}
			if len(unconditioned) > 0 {
				msg := fmt.Sprintf("Exclusive gateway '%s' has outgoing sequence flows without a condition that are not its default: %s. Only the default flow may leave out the condition, and the gateway takes it only when no other flow's condition holds. Give each of them a condition",
					gw.ID, strings.Join(unconditioned, ", "))
				if gw.Default == "" && len(unconditioned) == 1 {
					msg += fmt.Sprintf(", or make it the default with default=\"%s\" on the gateway.", strings.Trim(unconditioned[0], "'"))
				} else {
					msg += "."
				}
				findings = append(findings, msg)
			}
		}
		listed := slices.Clone(p.Elements[gw.ID].Outgoing)
		slices.Sort(listed)
		fromSource := slices.Clone(ids)
		slices.Sort(fromSource)
		if !slices.Equal(listed, fromSource) {
			add("Exclusive gateway '%s' lists the outgoing flows [%s] in <bpmn:outgoing>, but the flows with sourceRef '%s' are [%s].",
				gw.ID, strings.Join(listed, ", "), gw.ID, strings.Join(fromSource, ", "))
		}
		if gw.ConnectedDataTypeID != "" && dataTypeExists != nil && !dataTypeExists(gw.ConnectedDataTypeID) {
			add("Exclusive gateway '%s' has connectedDataTypeId '%s', which is not a data type in applicationmetadata.json.", gw.ID, gw.ConnectedDataTypeID)
		}
	}
	if loop := gatewayLoop(p); loop != nil {
		add("The exclusive gateways %s lead to each other in a loop without a task.", strings.Join(loop, " -> "))
	}

	if len(findings) > 0 {
		return nil, errors.New("process.bpmn is not valid:\n  - " + strings.Join(findings, "\n  - "))
	}
	return m, nil
}

func isTaskTag(tag string) bool { return tag == "task" || strings.HasSuffix(tag, "Task") }

func hasAutoPDFTask(t *appfiles.Task) bool {
	if t.PDF == nil {
		return false
	}
	for _, id := range t.PDF.AutoPDFTaskIDs {
		if strings.TrimSpace(id) != "" {
			return true
		}
	}
	return false
}

func knownTypes(types TaskTypes) string {
	names := make([]string, 0, len(types))
	for t := range types {
		names = append(names, "'"+t+"'")
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

func sortedElementIDs(p *appfiles.Process) []string {
	ids := make([]string, 0, len(p.Elements))
	for id := range p.Elements {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// gatewayLoop returns a cycle of gateways that leads only to gateways, or nil.
func gatewayLoop(p *appfiles.Process) []string {
	const (
		unvisited = iota
		active
		done
	)
	state := map[string]int{}
	var stack []string
	var visit func(id string) []string
	visit = func(id string) []string {
		state[id] = active
		stack = append(stack, id)
		for _, f := range p.FlowsFrom(id) {
			if p.Elements[f.Target].Kind != appfiles.KindExclusiveGateway {
				continue
			}
			switch state[f.Target] {
			case active:
				i := slices.Index(stack, f.Target)
				return append(slices.Clone(stack[i:]), f.Target)
			case unvisited:
				if loop := visit(f.Target); loop != nil {
					return loop
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[id] = done
		return nil
	}
	for _, gw := range p.Gateways {
		if state[gw.ID] == unvisited {
			if loop := visit(gw.ID); loop != nil {
				return loop
			}
		}
	}
	return nil
}

// Process returns the process definition the model was built from.
func (m *Model) Process() *appfiles.Process { return m.p }

// Task returns the task (bpmn:task or bpmn:serviceTask) with the id.
func (m *Model) Task(id string) (*appfiles.Task, bool) {
	t, ok := m.byID[id]
	return t, ok
}

// Tasks returns the tasks for processTasks: bpmn:task elements in file order, then bpmn:serviceTask elements in
// file order, as .NET lists them.
func (m *Model) Tasks() []*appfiles.Task { return slices.Clone(m.tasks) }

// IsServiceTask reports whether the task with the id has a service task type.
func (m *Model) IsServiceTask(id string) bool {
	t, ok := m.Task(id)
	return ok && m.types[t.Type]
}

// RejectAllowed reports whether the task lists "reject" among its BPMN actions.
func (m *Model) RejectAllowed(taskID string) bool {
	t, ok := m.Task(taskID)
	if !ok {
		return false
	}
	for _, a := range t.Actions {
		if a.ID == ActionReject {
			return true
		}
	}
	return false
}

// Actions on process/next.
const (
	ActionReject  = "reject"
	ActionConfirm = "confirm"
	ActionWrite   = "write"
)

// AllowedActions is ProcessEngineAuthorizer.GetActionsThatAllowProcessNext: the actions of which the user needs one
// to move a task of the type on. Every service task type allows write; an unknown type allows only an action named
// like the type.
func AllowedActions(taskType string) []string {
	if isBuiltInServiceTaskType(taskType) {
		return []string{ActionWrite}
	}
	switch taskType {
	case TaskTypeData, TaskTypeFeedback:
		return []string{ActionWrite}
	case "payment":
		return []string{"pay", ActionWrite}
	case TaskTypeConfirmation:
		return []string{ActionConfirm}
	case "signing":
		return []string{"sign", ActionWrite}
	}
	return []string{taskType}
}
