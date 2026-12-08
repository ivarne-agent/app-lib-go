package app

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"altinn.studio/app-lib-go/formdata"
)

// checkHooksFromFiles is the startup check on the raw app files: dataTypes is the JSON array "dataTypes" of
// applicationmetadata.json and process the content of process.bpmn.
// schemaOf returns the JSON schema file of a data type, or nil.
func (a *App) checkHooksFromFiles(dataTypes, process []byte, schemaOf func(dataType string) []byte) error {
	var raw []struct {
		ID       string `json:"id"`
		AppLogic *struct {
			ClassRef string `json:"classRef"`
		} `json:"appLogic"`
	}
	if err := json.Unmarshal(dataTypes, &raw); err != nil {
		return fmt.Errorf("reading dataTypes of applicationmetadata.json: %w", err)
	}
	types := make([]dataTypeInfo, len(raw))
	for i, d := range raw {
		// A data type holds form data when appLogic has a classRef: this is the rule of the handlers, so a hook
		// registered on any other data type would never run.
		types[i] = dataTypeInfo{ID: d.ID, HasAppLogic: d.AppLogic != nil && d.AppLogic.ClassRef != ""}
		if schemaOf != nil {
			if b := schemaOf(d.ID); len(b) > 0 {
				if schema, err := formdata.ParseSchema(d.ID, b); err == nil {
					types[i].Schema = schema
				}
			}
		}
	}
	tasks, err := taskIDs(process)
	if err != nil {
		return err
	}
	return a.checkHooks(types, tasks)
}

// taskIDs returns the ids of the task elements of a BPMN process: task, userTask, serviceTask and the like.
func taskIDs(process []byte) ([]string, error) {
	dec := xml.NewDecoder(bytes.NewReader(process))
	var ids []string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return ids, nil
		}
		if err != nil {
			return nil, fmt.Errorf("reading process.bpmn: %w", err)
		}
		se, ok := tok.(xml.StartElement)
		if !ok || (se.Name.Local != "task" && !strings.HasSuffix(se.Name.Local, "Task")) {
			continue
		}
		for _, attr := range se.Attr {
			if attr.Name.Local == "id" && attr.Name.Space == "" {
				ids = append(ids, attr.Value)
			}
		}
	}
}
