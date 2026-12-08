package api

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"altinn.studio/app-lib-go/formdata"
	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/internal/platform/accessmanagement"
)

// This file reads what the M1 handlers need to know about the app from appfiles.Files: the data types of the
// application metadata, the schema of a data type and the first task of process.bpmn. appfiles has no accessors for
// these yet; see docs/m1-handlers-notes.md for what should move there.

// dataType is the part of a data type in applicationmetadata.json that the handlers use.
type dataType struct {
	ID       string `json:"id"`
	AppLogic *struct {
		ClassRef   string `json:"classRef"`
		AutoCreate *bool  `json:"autoCreate"`
	} `json:"appLogic"`
	TaskIDs []string `json:"taskIds"`
	// TaskID is the v8 spelling of the task binding. .NET v9 ignores it (DataTypeExtensions.IsBoundToTask); only
	// auto creation falls back to it, by decision of the project owner.
	TaskID string `json:"taskId"`
}

// autoCreatedIn is whether entering the task creates a data element of this type: appLogic.autoCreate, and the task is
// in taskIds, or equals taskId when taskIds is absent.
func (d *dataType) autoCreatedIn(taskID string) bool {
	if !d.isForm() || !d.autoCreate() || taskID == "" {
		return false
	}
	if len(d.TaskIDs) > 0 {
		return slices.Contains(d.TaskIDs, taskID)
	}
	return d.TaskID == taskID
}

// isForm is a data type with app logic: its data elements are form data the app reads and patches.
func (d *dataType) isForm() bool { return d.AppLogic != nil && d.AppLogic.ClassRef != "" }

func (d *dataType) autoCreate() bool {
	return d.AppLogic != nil && d.AppLogic.AutoCreate != nil && *d.AppLogic.AutoCreate
}

func (d *dataType) taskBound() bool { return len(d.TaskIDs) > 0 }

func (d *dataType) boundTo(taskID string) bool {
	return taskID != "" && slices.Contains(d.TaskIDs, taskID)
}

// conflictsWith is DataTypeExtensions.HasTaskBindingConflict: the data type lists tasks and the current one is not
// among them.
func (d *dataType) conflictsWith(in *instance.Instance) bool {
	return d.taskBound() && !d.boundTo(currentTaskID(in))
}

// writable is DataTypeExtensions.IsWritableInCurrentTask.
func (d *dataType) writable(in *instance.Instance, el instance.DataElement) bool {
	return !d.conflictsWith(in) && (d.taskBound() || !el.Locked)
}

func currentTaskID(in *instance.Instance) string {
	if in == nil || in.Process == nil || in.Process.CurrentTask == nil {
		return ""
	}
	return in.Process.CurrentTask.ElementID
}

// appModel is the immutable, lazily built view of one app directory.
type appModel struct {
	dataTypes    []*dataType
	partyTypes   *accessmanagement.PartyTypesAllowed
	disallowUser bool

	files   *appfiles.Files
	process *processDef
	procErr error

	mu      sync.Mutex
	schemas map[string]*formdata.Schema
}

var appModels sync.Map // *appfiles.Files -> *appModel

// model returns the app model of this server's files.
func (s *Server) model() (*appModel, error) {
	if v, ok := appModels.Load(s.files); ok {
		return v.(*appModel), nil
	}
	m, err := buildAppModel(s.files)
	if err != nil {
		return nil, err
	}
	v, _ := appModels.LoadOrStore(s.files, m)
	return v.(*appModel), nil
}

func buildAppModel(f *appfiles.Files) (*appModel, error) {
	raw, err := json.Marshal(f.ApplicationMetadata(nil, false))
	if err != nil {
		return nil, fmt.Errorf("encoding application metadata: %w", err)
	}
	var meta struct {
		DataTypes                 []*dataType                         `json:"dataTypes"`
		PartyTypesAllowed         *accessmanagement.PartyTypesAllowed `json:"partyTypesAllowed"`
		DisallowUserInstantiation bool                                `json:"disallowUserInstantiation"`
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		return nil, fmt.Errorf("reading application metadata: %w", err)
	}
	m := &appModel{
		dataTypes: meta.DataTypes, partyTypes: meta.PartyTypesAllowed, disallowUser: meta.DisallowUserInstantiation,
		files: f, schemas: map[string]*formdata.Schema{},
	}
	if p := f.Process(); p != nil {
		m.process, m.procErr = parseProcess(p)
	} else {
		m.procErr = errors.New("the app has no config/process/process.bpmn")
	}
	return m, nil
}

func (m *appModel) dataType(id string) *dataType {
	for _, d := range m.dataTypes {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// schema parses the JSON schema of a data type once. A data type without a schema file gives a nil schema.
func (m *appModel) schema(dataTypeID string) (*formdata.Schema, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if sc, ok := m.schemas[dataTypeID]; ok {
		return sc, nil
	}
	files := m.files.Model(dataTypeID)
	if files == nil || len(files.JSONSchema) == 0 {
		m.schemas[dataTypeID] = nil
		return nil, nil
	}
	sc, err := formdata.ParseSchema(dataTypeID, files.JSONSchema)
	if err != nil {
		return nil, fmt.Errorf("schema of data type %q: %w", dataTypeID, err)
	}
	m.schemas[dataTypeID] = sc
	return sc, nil
}

// processTask is a task of process.bpmn.
type processTask struct {
	ID       string
	Name     string
	TaskType string
	Actions  []processAction
}

type processAction struct {
	ID   string
	Type string // ProcessAction or ServerAction
}

// processDef is what the handlers need of process.bpmn: the start event, the tasks and the first task.
type processDef struct {
	StartEvent string
	Tasks      []processTask
	First      *processTask
}

type bpmnTask struct {
	ID   string `xml:"id,attr"`
	Name string `xml:"name,attr"`
	Ext  struct {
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
		Start []struct {
			ID string `xml:"id,attr"`
		} `xml:"startEvent"`
		Tasks []bpmnTask `xml:"task"`
		Flows []struct {
			Source string `xml:"sourceRef,attr"`
			Target string `xml:"targetRef,attr"`
		} `xml:"sequenceFlow"`
	} `xml:"process"`
}

// parseProcess reads the start event, the tasks and the first task after the start event. It is not a process
// engine: gateways between the start event and the first task are followed along their first outgoing flow.
func parseProcess(data []byte) (*processDef, error) {
	var defs bpmnDefinitions
	if err := xml.Unmarshal(data, &defs); err != nil {
		return nil, fmt.Errorf("reading process.bpmn: %w", err)
	}
	p := &processDef{}
	if len(defs.Process.Start) == 0 {
		return nil, errors.New("process.bpmn has no start event")
	}
	p.StartEvent = defs.Process.Start[0].ID
	for _, t := range defs.Process.Tasks {
		pt := processTask{ID: t.ID, Name: t.Name, TaskType: strings.TrimSpace(t.Ext.TaskExt.TaskType)}
		for _, a := range t.Ext.TaskExt.Actions.Action {
			pt.Actions = append(pt.Actions, processAction{ID: strings.TrimSpace(a.Value), Type: actionType(a.Type)})
		}
		p.Tasks = append(p.Tasks, pt)
	}
	at := p.StartEvent
	for range 20 {
		next := ""
		for _, f := range defs.Process.Flows {
			if f.Source == at {
				next = f.Target
				break
			}
		}
		if next == "" {
			break
		}
		if t := p.task(next); t != nil {
			p.First = t
			return p, nil
		}
		at = next
	}
	return nil, errors.New("process.bpmn has no task after the start event")
}

func actionType(t string) string {
	if strings.EqualFold(t, "serverAction") {
		return "ServerAction"
	}
	return "ProcessAction"
}

func (p *processDef) task(id string) *processTask {
	for i := range p.Tasks {
		if p.Tasks[i].ID == id {
			return &p.Tasks[i]
		}
	}
	return nil
}
