package app

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// checkHooksFromFiles is the startup check on the raw app files: dataTypes is the JSON array "dataTypes" of
// applicationmetadata.json and process the content of process.bpmn.
func (a *App) checkHooksFromFiles(dataTypes, process []byte) error {
	var raw []struct {
		ID       string          `json:"id"`
		AppLogic json.RawMessage `json:"appLogic"`
	}
	if err := json.Unmarshal(dataTypes, &raw); err != nil {
		return fmt.Errorf("reading dataTypes of applicationmetadata.json: %w", err)
	}
	types := make([]DataTypeInfo, len(raw))
	for i, d := range raw {
		al := bytes.TrimSpace(d.AppLogic)
		types[i] = DataTypeInfo{ID: d.ID, HasAppLogic: len(al) > 0 && string(al) != "null"}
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
