package appfiles

import (
	"encoding/json"
	"fmt"
	"slices"
)

// DataType is a data type of the application metadata, with the properties the runtime acts on. The metadata
// pass-through ([Files.ApplicationMetadata]) is separate and keeps every property.
type DataType struct {
	ID string `json:"id"`
	// TaskIDs binds the data type to tasks. It is the only binding, as in v9: the older single taskId of v8
	// metadata is not read.
	TaskIDs  []string  `json:"taskIds"`
	AppLogic *AppLogic `json:"appLogic"`
	// MaxCount is the largest number of data elements of the type an instance may have, 0 for no limit.
	MaxCount int `json:"maxCount"`
}

// AppLogic is the appLogic property of a data type.
type AppLogic struct {
	ClassRef                  string `json:"classRef"`
	AutoCreate                bool   `json:"autoCreate"`
	AllowAnonymousOnStateless bool   `json:"allowAnonymousOnStateless"`
	// AutoDeleteOnProcessEnd deletes the elements of the type when the process ends.
	AutoDeleteOnProcessEnd bool `json:"autoDeleteOnProcessEnd"`
}

// IsFormData is the one rule for a data type whose elements are form data the app reads, patches and runs hooks on:
// appLogic has a non-empty classRef.
func (d *DataType) IsFormData() bool { return d.AppLogic != nil && d.AppLogic.ClassRef != "" }

// AutoCreate is whether appLogic asks for an element to be created when a task bound to the type starts.
func (d *DataType) AutoCreate() bool { return d.AppLogic != nil && d.AppLogic.AutoCreate }

// HasTaskBinding is whether the data type lists any task.
func (d *DataType) HasTaskBinding() bool { return len(d.TaskIDs) > 0 }

// BoundTo is whether the data type lists the task.
func (d *DataType) BoundTo(taskID string) bool {
	return taskID != "" && slices.Contains(d.TaskIDs, taskID)
}

// PartyTypesAllowed is the partyTypesAllowed property of the application metadata.
type PartyTypesAllowed struct {
	BankruptcyEstate bool `json:"bankruptcyEstate"`
	Organisation     bool `json:"organisation"`
	Person           bool `json:"person"`
	SubUnit          bool `json:"subUnit"`
}

// application is the typed view of the application metadata, decoded once by Load.
type application struct {
	dataTypes         []*DataType
	partyTypesAllowed *PartyTypesAllowed
	disallowUser      bool
	promptForParty    string
	onEntryShow       string
	autoDelete        bool
	confirmOnEnd      bool
}

func decodeApplication(m map[string]json.RawMessage) (*application, error) {
	a := &application{}
	var onEntry *struct {
		Show string `json:"show"`
	}
	var onEnd *struct {
		Confirm bool `json:"confirm"`
	}
	for _, f := range []struct {
		key string
		dst any
	}{
		{"dataTypes", &a.dataTypes}, {"partyTypesAllowed", &a.partyTypesAllowed},
		{"disallowUserInstantiation", &a.disallowUser}, {"promptForParty", &a.promptForParty}, {"onEntry", &onEntry},
		{"autoDeleteOnProcessEnd", &a.autoDelete}, {"onProcessEnd", &onEnd},
	} {
		if v, ok := m[f.key]; ok && !isNull(v) {
			if err := json.Unmarshal(v, f.dst); err != nil {
				return nil, fmt.Errorf("%q: %w", f.key, err)
			}
		}
	}
	if onEntry != nil {
		a.onEntryShow = onEntry.Show
	}
	if onEnd != nil {
		a.confirmOnEnd = onEnd.Confirm
	}
	for i, d := range a.dataTypes {
		if d == nil || d.ID == "" {
			return nil, fmt.Errorf(`"dataTypes"[%d]: a data type needs an "id"`, i)
		}
	}
	return a, nil
}

// DataTypes are the data types of the application metadata in file order.
func (f *Files) DataTypes() []*DataType { return f.app.dataTypes }

// DataType returns the data type with the id, or nil.
func (f *Files) DataType(id string) *DataType {
	for _, d := range f.app.dataTypes {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// PartyTypesAllowed is nil when the metadata has no partyTypesAllowed.
func (f *Files) PartyTypesAllowed() *PartyTypesAllowed { return f.app.partyTypesAllowed }

// DisallowUserInstantiation is applicationMetadata.disallowUserInstantiation.
func (f *Files) DisallowUserInstantiation() bool { return f.app.disallowUser }

// AutoDeleteOnProcessEnd is applicationMetadata.autoDeleteOnProcessEnd: the instance is hard deleted when its
// process ends.
func (f *Files) AutoDeleteOnProcessEnd() bool { return f.app.autoDelete }

// ConfirmOnProcessEnd is applicationMetadata.onProcessEnd.confirm: the service owner confirms the instance complete
// when its process ends.
func (f *Files) ConfirmOnProcessEnd() bool { return f.app.confirmOnEnd }

// PromptForParty is applicationMetadata.promptForParty, empty when absent.
func (f *Files) PromptForParty() string { return f.app.promptForParty }

// OnEntryShow is applicationMetadata.onEntry.show, empty when absent.
func (f *Files) OnEntryShow() string { return f.app.onEntryShow }
