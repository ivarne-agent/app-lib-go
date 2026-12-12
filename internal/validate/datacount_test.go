package validate

import (
	"reflect"
	"testing"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/validation"
)

func intp(i int) *int { return &i }

func els(dataType string, n int) []instance.DataElement {
	out := make([]instance.DataElement, n)
	for i := range out {
		out[i] = instance.DataElement{ID: dataType + string(rune('a'+i)), DataType: dataType, ContentType: "text/plain"}
	}
	return out
}

func codes(is []validation.Issue) []string {
	var c []string
	for _, i := range is {
		c = append(c, i.Code)
	}
	return c
}

func TestTaskDataTypes(t *testing.T) {
	tests := []struct {
		name  string
		dt    appfiles.DataType
		count int
		want  []string
	}{
		{"unbound type ignored", appfiles.DataType{ID: "f", MinCount: 1, MaxCount: 1}, 3, nil},
		{"other task ignored", appfiles.DataType{ID: "f", TaskIDs: []string{"Task_2"}, MinCount: 1}, 0, nil},
		{"maxCount 0 no limit", appfiles.DataType{ID: "f", TaskIDs: []string{"Task_1"}}, 5, nil},
		{"minCount 1 with none", appfiles.DataType{ID: "f", TaskIDs: []string{"Task_1"}, MinCount: 1}, 0, []string{CodeTooFewDataElements}},
		{"minCount met", appfiles.DataType{ID: "f", TaskIDs: []string{"Task_1"}, MinCount: 2}, 2, nil},
		{"too many", appfiles.DataType{ID: "f", TaskIDs: []string{"Task_1"}, MaxCount: 1}, 2, []string{CodeTooManyDataElements}},
		{"max reached", appfiles.DataType{ID: "f", TaskIDs: []string{"Task_1"}, MaxCount: 2}, 2, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := &instance.Instance{Data: els("f", tt.count)}
			got := codes(TaskDataTypes(in, "Task_1", []*appfiles.DataType{&tt.dt}))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTaskDataTypesIssue(t *testing.T) {
	dt := &appfiles.DataType{ID: "f", TaskIDs: []string{"Task_1"}, MaxCount: 1, MinCount: 5}
	got := TaskDataTypes(&instance.Instance{Data: els("f", 2)}, "Task_1", []*appfiles.DataType{dt})
	want := []validation.Issue{
		{Severity: validation.SeverityError, Code: "TooManyDataElementsOfType", CustomTextKey: "validation_errors.too_many_data_elements",
			CustomTextParameters: map[string]string{"maxCount": "1", "dataType": "f"}},
		{Severity: validation.SeverityError, Code: "TooFewDataElementsOfType", CustomTextKey: "validation_errors.too_few_data_elements",
			CustomTextParameters: map[string]string{"minCount": "5", "dataType": "f"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestDataElements(t *testing.T) {
	base := func() appfiles.DataType { return appfiles.DataType{ID: "f", TaskIDs: []string{"Task_1"}} }
	tests := []struct {
		name string
		mod  func(*appfiles.DataType)
		el   instance.DataElement
		want []string
	}{
		{"no rules", func(*appfiles.DataType) {}, instance.DataElement{ContentType: "x/y", Size: 1 << 40}, nil},
		{"unbound type", func(d *appfiles.DataType) { d.TaskIDs = nil; d.MaxSize = intp(1) }, instance.DataElement{ContentType: "x/y", Size: 1 << 40}, nil},
		{"missing content type", func(*appfiles.DataType) {}, instance.DataElement{}, []string{CodeMissingContentType}},
		{"allowed", func(d *appfiles.DataType) { d.AllowedContentTypes = []string{"Application/PDF"} }, instance.DataElement{ContentType: "application/pdf; charset=x"}, nil},
		{"not allowed", func(d *appfiles.DataType) { d.AllowedContentTypes = []string{"application/pdf"} }, instance.DataElement{ContentType: "image/png"}, []string{CodeContentTypeNotAllowed}},
		{"octet-stream in list is not special", func(d *appfiles.DataType) { d.AllowedContentTypes = []string{"application/octet-stream"} }, instance.DataElement{ContentType: "image/png"}, []string{CodeContentTypeNotAllowed}},
		{"octet-stream element not special", func(d *appfiles.DataType) { d.AllowedContentTypes = []string{"image/png"} }, instance.DataElement{ContentType: "application/octet-stream"}, []string{CodeContentTypeNotAllowed}},
		{"octet-stream allowed exactly", func(d *appfiles.DataType) { d.AllowedContentTypes = []string{"application/octet-stream"} }, instance.DataElement{ContentType: "application/octet-stream"}, nil},
		{"maxSize nil", func(*appfiles.DataType) {}, instance.DataElement{ContentType: "x/y", Size: 1 << 50}, nil},
		{"maxSize 0 no limit", func(d *appfiles.DataType) { d.MaxSize = intp(0) }, instance.DataElement{ContentType: "x/y", Size: 1 << 50}, nil},
		{"exactly maxSize", func(d *appfiles.DataType) { d.MaxSize = intp(1) }, instance.DataElement{ContentType: "x/y", Size: 1 << 20}, nil},
		{"too large", func(d *appfiles.DataType) { d.MaxSize = intp(1) }, instance.DataElement{ContentType: "x/y", Size: 1<<20 + 1}, []string{CodeDataElementTooLarge}},
		{"infected", func(d *appfiles.DataType) { d.EnableFileScan = true }, instance.DataElement{ContentType: "x/y", FileScanResult: instance.FileScanInfected}, []string{CodeFileInfected}},
		{"infected without scan", func(*appfiles.DataType) {}, instance.DataElement{ContentType: "x/y", FileScanResult: instance.FileScanInfected}, nil},
		{"pending is an error when asked", func(d *appfiles.DataType) { d.EnableFileScan = true; d.ValidationErrorOnPendingFileScan = true }, instance.DataElement{ContentType: "x/y", FileScanResult: instance.FileScanPending}, []string{CodeFileScanPending}},
		{"pending is nothing otherwise", func(d *appfiles.DataType) { d.EnableFileScan = true }, instance.DataElement{ContentType: "x/y", FileScanResult: instance.FileScanPending}, nil},
		{"pending without scan", func(d *appfiles.DataType) { d.ValidationErrorOnPendingFileScan = true }, instance.DataElement{ContentType: "x/y", FileScanResult: instance.FileScanPending}, nil},
		{"form data type too", func(d *appfiles.DataType) {
			d.AppLogic = &appfiles.AppLogic{ClassRef: "A.B"}
			d.MaxSize = intp(1)
		}, instance.DataElement{ContentType: "application/xml", Size: 5 << 20}, []string{CodeDataElementTooLarge}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dt := base()
			tt.mod(&dt)
			tt.el.ID, tt.el.DataType = "e1", "f"
			in := &instance.Instance{Data: []instance.DataElement{tt.el, {ID: "other", DataType: "unknown"}}}
			got := codes(DataElements(in, "Task_1", []*appfiles.DataType{&dt}))
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDataElementsIssueShape(t *testing.T) {
	dt := &appfiles.DataType{ID: "f", TaskIDs: []string{"Task_1"}, MaxSize: intp(1), AllowedContentTypes: []string{"a/b", "c/d"}}
	in := &instance.Instance{Data: []instance.DataElement{{ID: "e1", DataType: "f", Filename: "x.png", ContentType: "image/png; q=1", Size: 2 << 20}}}
	got := DataElements(in, "Task_1", []*appfiles.DataType{dt})
	want := []validation.Issue{
		{Severity: validation.SeverityError, DataElementID: "e1", Field: "f", Code: "ContentTypeNotAllowed",
			CustomTextKey:        "validation_errors.file_content_type_not_allowed",
			CustomTextParameters: map[string]string{"filename": "x.png", "dataType": "f", "contentType": "image/png", "allowedContentTypes": "a/b, c/d"}},
		{Severity: validation.SeverityError, DataElementID: "e1", Field: "f", Code: "DataElementTooLarge",
			CustomTextKey:        "validation_errors.file_too_large",
			CustomTextParameters: map[string]string{"filename": "x.png", "dataType": "f", "maxSize": "1"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

func TestDataElementTexts(t *testing.T) {
	for _, k := range []string{TextKeyTooManyDataElements, TextKeyTooFewDataElements, TextKeyMissingContentType,
		TextKeyContentTypeNotAllow, TextKeyFileTooLarge, TextKeyFileInfected, TextKeyFileScanPending} {
		for _, l := range []string{"nb", "nn", "en"} {
			if DataElementTexts[k][l] == "" {
				t.Errorf("no %s text for %s", l, k)
			}
		}
	}
}
