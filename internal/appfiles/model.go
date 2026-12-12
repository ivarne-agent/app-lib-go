package appfiles

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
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
	// MinCount is the smallest number of data elements of the type the task needs before it can be completed.
	MinCount int `json:"minCount"`
	// MaxSize is the largest upload in MB (1024*1024 bytes); nil for no limit.
	MaxSize *int `json:"maxSize"`
	// AllowedContentTypes are the content types an upload may have; empty allows any. application/octet-stream in
	// the list also allows any.
	AllowedContentTypes []string `json:"allowedContentTypes"`
	// AllowedContributors limits who may write elements of the type: "org:<org>" or "orgno:<number>" entries.
	// AllowedContributers is the older spelling; when it is not empty it is used instead (AllowedContributorsHelper).
	AllowedContributors []string `json:"allowedContributors"`
	AllowedContributers []string `json:"allowedContributers"`
	// ActionRequiredToRead and ActionRequiredToWrite are checked by Storage, which calls the PDP; the runtime
	// passes them through.
	ActionRequiredToRead  string `json:"actionRequiredToRead"`
	ActionRequiredToWrite string `json:"actionRequiredToWrite"`
	// EnableFileScan makes Storage scan uploads; ValidationErrorOnPendingFileScan makes a pending scan an error
	// instead of a warning.
	EnableFileScan                   bool `json:"enableFileScan"`
	ValidationErrorOnPendingFileScan bool `json:"validationErrorOnPendingFileScan"`
	// EnabledFileAnalysers and EnabledFileValidators are the ids of the app's file analysers and validators that run
	// on an upload of the type, in order.
	EnabledFileAnalysers  []string `json:"enabledFileAnalysers"`
	EnabledFileValidators []string `json:"enabledFileValidators"`
}

// AppLogic is the appLogic property of a data type.
type AppLogic struct {
	ClassRef                  string `json:"classRef"`
	AutoCreate                bool   `json:"autoCreate"`
	AllowAnonymousOnStateless bool   `json:"allowAnonymousOnStateless"`
	// AutoDeleteOnProcessEnd deletes the elements of the type when the process ends.
	AutoDeleteOnProcessEnd bool `json:"autoDeleteOnProcessEnd"`
	// DisallowUserCreate and DisallowUserDelete leave creating and deleting elements of the type to the service owner.
	DisallowUserCreate bool `json:"disallowUserCreate"`
	DisallowUserDelete bool `json:"disallowUserDelete"`
	// ShadowFields names the properties that are removed from the form data when the task ends.
	ShadowFields *ShadowFields `json:"shadowFields"`
}

// ShadowFields is appLogic.shadowFields: every property whose JSON name starts with Prefix, at any depth, is removed
// when the task ends; with SaveToDataType the stripped copy is saved as a new element of that type instead.
type ShadowFields struct {
	Prefix         string `json:"prefix"`
	SaveToDataType string `json:"saveToDataType"`
}

// MaxSizeBytes is maxSize in bytes, and whether there is a limit.
func (d *DataType) MaxSizeBytes() (int64, bool) {
	if d.MaxSize == nil {
		return 0, false
	}
	return int64(*d.MaxSize) * 1024 * 1024, true
}

// Contributors is the older allowedContributers when it is not empty, otherwise allowedContributors
// (AllowedContributorsHelper.IsValidContributor).
func (d *DataType) Contributors() []string {
	if len(d.AllowedContributers) > 0 {
		return d.AllowedContributers
	}
	return d.AllowedContributors
}

// DisallowUserCreate is appLogic.disallowUserCreate.
func (d *DataType) DisallowUserCreate() bool {
	return d.AppLogic != nil && d.AppLogic.DisallowUserCreate
}

// DisallowUserDelete is appLogic.disallowUserDelete.
func (d *DataType) DisallowUserDelete() bool {
	return d.AppLogic != nil && d.AppLogic.DisallowUserDelete
}

// check reports values of the data type that cannot work: negative counts or size, minCount above maxCount, and
// contributor entries without a "kind:" prefix (AllowedContributorsHelper throws on those at request time).
func (d *DataType) check() error {
	var errs []error
	if d.MaxCount < 0 {
		errs = append(errs, fmt.Errorf("maxCount %d is negative", d.MaxCount))
	}
	if d.MinCount < 0 {
		errs = append(errs, fmt.Errorf("minCount %d is negative", d.MinCount))
	}
	if d.MaxCount > 0 && d.MinCount > d.MaxCount {
		errs = append(errs, fmt.Errorf("minCount %d is above maxCount %d", d.MinCount, d.MaxCount))
	}
	if d.MaxSize != nil && *d.MaxSize < 0 {
		errs = append(errs, fmt.Errorf("maxSize %d is negative", *d.MaxSize))
	}
	if d.AppLogic != nil && d.AppLogic.ShadowFields != nil && d.AppLogic.ShadowFields.SaveToDataType != "" {
		errs = append(errs, fmt.Errorf("appLogic.shadowFields.saveToDataType %q is not supported by this runtime (the stripped copy would not be saved)",
			d.AppLogic.ShadowFields.SaveToDataType))
	}
	for _, c := range d.Contributors() {
		if k, v, ok := strings.Cut(c, ":"); !ok || k == "" || v == "" {
			errs = append(errs, fmt.Errorf("allowedContributors entry %q is not of the form org:<org> or orgno:<number>", c))
		}
	}
	return errors.Join(errs...)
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
		if err := d.check(); err != nil {
			return nil, fmt.Errorf(`"dataTypes"[%d] (%q): %w`, i, d.ID, err)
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
