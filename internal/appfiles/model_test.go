package appfiles

import (
	"strings"
	"testing"
)

func TestDataTypeAttachmentFields(t *testing.T) {
	const meta = `{"id":"ttd/x","dataTypes":[{"id":"v","taskIds":["Task_1"],"maxSize":2,"minCount":1,"maxCount":3,
		"allowedContentTypes":["application/pdf"],"allowedContributors":["org:ttd"],"enableFileScan":true,
		"validationErrorOnPendingFileScan":true,"enabledFileAnalysers":["a"],"enabledFileValidators":["b"],
		"actionRequiredToWrite":"sign","appLogic":{"disallowUserCreate":true,"disallowUserDelete":true}},
		{"id":"old","allowedContributers":["orgno:1"],"allowedContributors":["org:x"]},{"id":"free"}]}`
	f, err := Load(minimal(map[string]string{"config/applicationmetadata.json": meta}), ".")
	if err != nil {
		t.Fatal(err)
	}
	v := f.DataType("v")
	if b, ok := v.MaxSizeBytes(); !ok || b != 2*1024*1024 {
		t.Errorf("MaxSizeBytes %d %v", b, ok)
	}
	if v.MinCount != 1 || v.MaxCount != 3 || v.AllowedContentTypes[0] != "application/pdf" || !v.EnableFileScan || !v.ValidationErrorOnPendingFileScan ||
		v.EnabledFileAnalysers[0] != "a" || v.EnabledFileValidators[0] != "b" || v.ActionRequiredToWrite != "sign" ||
		!v.DisallowUserCreate() || !v.DisallowUserDelete() || v.Contributors()[0] != "org:ttd" {
		t.Errorf("%+v", v)
	}
	if c := f.DataType("old").Contributors(); len(c) != 1 || c[0] != "orgno:1" {
		t.Errorf("the older spelling wins when set: %v", c)
	}
	free := f.DataType("free")
	if _, ok := free.MaxSizeBytes(); ok || free.DisallowUserCreate() || len(free.Contributors()) != 0 {
		t.Errorf("%+v", free)
	}
}

func TestDataTypeChecks(t *testing.T) {
	for name, dt := range map[string]string{
		"negative maxCount":   `{"id":"v","maxCount":-1}`,
		"negative minCount":   `{"id":"v","minCount":-1}`,
		"min above max":       `{"id":"v","minCount":3,"maxCount":2}`,
		"negative maxSize":    `{"id":"v","maxSize":-1}`,
		"contributor no kind": `{"id":"v","allowedContributors":["ttd"]}`,
		"saveToDataType":      `{"id":"v","appLogic":{"classRef":"X","shadowFields":{"prefix":"SF_","saveToDataType":"w"}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Load(minimal(map[string]string{"config/applicationmetadata.json": `{"id":"ttd/x","dataTypes":[` + dt + `]}`}), ".")
			if err == nil || !strings.Contains(err.Error(), `"v"`) {
				t.Fatalf("err = %v", err)
			}
		})
	}
	// minCount without maxCount is fine: maxCount 0 is no limit.
	if _, err := Load(minimal(map[string]string{"config/applicationmetadata.json": `{"id":"ttd/x","dataTypes":[{"id":"v","minCount":2,"shadowFields":{"prefix":"SF_"}}]}`}), "."); err != nil {
		t.Error(err)
	}
}
