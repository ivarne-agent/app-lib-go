package validate

import (
	"slices"
	"strconv"
	"strings"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/validation"
)

// The validation sources of the two built-in data element validators. .NET builds the source from the full type
// name of the validator and its task id or data type, both "*" for these two (ITaskValidator.cs:24,
// IDataElementValidator.cs:29; registered in ServiceCollectionExtensions.cs:243-244).
const (
	SourceDefaultTask        = "Altinn.App.Core.Features.Validation.Default.DefaultTaskValidator-*"
	SourceDefaultDataElement = "Altinn.App.Core.Features.Validation.Default.DefaultDataElementValidator-*"
)

// The codes of the issues (.NET ValidationIssueCodes.cs:16-52).
const (
	CodeTooManyDataElements   = "TooManyDataElementsOfType"
	CodeTooFewDataElements    = "TooFewDataElementsOfType"
	CodeMissingContentType    = "MissingContentType"
	CodeContentTypeNotAllowed = "ContentTypeNotAllowed"
	CodeDataElementTooLarge   = "DataElementTooLarge"
	CodeFileInfected          = "DataElementFileInfected"
	CodeFileScanPending       = "DataElementFileScanPending"
)

// The text keys of the issues (.NET BuiltInValidationIssues.cs).
const (
	TextKeyTooManyDataElements = "validation_errors.too_many_data_elements"
	TextKeyTooFewDataElements  = "validation_errors.too_few_data_elements"
	TextKeyMissingContentType  = "validation_errors.missing_content_type"
	TextKeyContentTypeNotAllow = "validation_errors.file_content_type_not_allowed"
	TextKeyFileTooLarge        = "validation_errors.file_too_large"
	TextKeyFileInfected        = "validation_errors.file_infected"
	TextKeyFileScanPending     = "validation_errors.file_scan_pending"
)

// DataElementTexts are the default texts of the issues by text key and language (nb, nn, en), copied from
// the LocalizedText of BuiltInValidationIssues.cs (lines 29-196 of Altinn.App.Core/Features/Validation/Default).
// The runtime adds them to the text resources of the app for keys the app does not define itself.
var DataElementTexts = map[string]map[string]string{
	TextKeyMissingContentType: {
		"nb": "Filen har ingen filtype.",
		"nn": "Fila har ingen filtype.",
		"en": "The file is missing a content type.",
	},
	TextKeyContentTypeNotAllow: {
		"nb": "Det ser ut som du prøver å laste opp en filtype som ikke er tillatt. Sjekk at filen faktisk er av den typen den utgir seg for å være. Tillatte filtyper er: {allowedContentTypes}.",
		"nn": "Det ser ut som du prøver å lasta opp ein filtype som ikkje er tillaten. Sjekk at fila faktisk er av den typen han gir seg ut for å vera. Tillatne filtypar er: {allowedContentTypes}.",
		"en": "It looks like you are trying to upload a file type that is not allowed. Please make sure that the file is actually the type it claims to be. Allowed file types are: {allowedContentTypes}.",
	},
	TextKeyFileTooLarge: {
		"nb": "Filen er for stor. Største tillatte filstørrelse er {maxSize} MB.",
		"nn": "Fila er for stor. Største tillatne filstorleik er {maxSize} MB.",
		"en": "The file is too large. The maximum file size is {maxSize} MB.",
	},
	TextKeyFileInfected: {
		"nb": "Filen er infisert med skadelig programvare og kan ikke brukes.",
		"nn": "Fila er infisert med skadeleg programvare og kan ikkje brukast.",
		"en": "The file is infected with malware and cannot be used.",
	},
	TextKeyFileScanPending: {
		"nb": "Filen blir skannet for skadelig programvare. Vent til skanningen er ferdig.",
		"nn": "Fila blir skanna for skadeleg programvare. Vent til skanninga er ferdig.",
		"en": "The file is being scanned for malware. Please wait until the scan is complete.",
	},
	TextKeyTooManyDataElements: {
		"nb": "Det er lagt til flere enn {maxCount} elementer av typen {dataType}.",
		"nn": "Det er lagt til fleire enn {maxCount} element av typen {dataType}.",
		"en": "More than {maxCount} items of type {dataType} have been added.",
	},
	TextKeyTooFewDataElements: {
		"nb": "Det må legges til minst {minCount} elementer av typen {dataType}.",
		"nn": "Det må leggjast til minst {minCount} element av typen {dataType}.",
		"en": "At least {minCount} items of type {dataType} must be added.",
	},
}

// TaskDataTypes is DefaultTaskValidator (DefaultTaskValidator.cs:26-48): for every data type bound to the task
// it counts the elements of the type on the instance and returns TooManyDataElementsOfType when maxCount is above
// 0 and below the count, and TooFewDataElementsOfType when minCount is above 0 and above the count. Both are
// errors without data element or field, with the custom text parameters maxCount or minCount and dataType. A data
// type without taskIds is bound to no task and gives nothing. The issues are in the order of the data types.
func TaskDataTypes(in *instance.Instance, taskID string, types []*appfiles.DataType) []validation.Issue {
	var issues []validation.Issue
	for _, dt := range types {
		if dt == nil || !dt.BoundTo(taskID) {
			continue
		}
		count := 0
		if in != nil {
			for i := range in.Data {
				if in.Data[i].DataType == dt.ID {
					count++
				}
			}
		}
		if dt.MaxCount > 0 && dt.MaxCount < count {
			issues = append(issues, validation.Issue{
				Severity:      validation.SeverityError,
				Code:          CodeTooManyDataElements,
				CustomTextKey: TextKeyTooManyDataElements,
				CustomTextParameters: map[string]string{
					"maxCount": strconv.Itoa(dt.MaxCount),
					"dataType": dt.ID,
				},
			})
		}
		if dt.MinCount > 0 && dt.MinCount > count {
			issues = append(issues, validation.Issue{
				Severity:      validation.SeverityError,
				Code:          CodeTooFewDataElements,
				CustomTextKey: TextKeyTooFewDataElements,
				CustomTextParameters: map[string]string{
					"minCount": strconv.Itoa(dt.MinCount),
					"dataType": dt.ID,
				},
			})
		}
	}
	return issues
}

// DataElements is DefaultDataElementValidator (DefaultDataElementValidator.cs:17-100) run for every data element
// of the instance whose data type is bound to the task, form data types included, in the order of the instance.
// All its issues have the data element id and, but for MissingContentType, the data type id as field, and the
// custom text parameters filename (empty if unknown) and dataType. In the order they are checked:
//
//   - MissingContentType (error): the element has no content type.
//   - ContentTypeNotAllowed (error, adds contentType without parameters and allowedContentTypes joined by ", "):
//     allowedContentTypes is not empty and has no entry equal, ignoring case, to the content type before the
//     first ";". application/octet-stream is not special.
//   - DataElementTooLarge (error, adds maxSize in MB): maxSize is above 0 and below the size of the element.
//   - DataElementFileInfected (error): enableFileScan and the scan result is Infected.
//   - DataElementFileScanPending (error): enableFileScan, validationErrorOnPendingFileScan and the scan result is
//     Pending. Without validationErrorOnPendingFileScan a pending scan gives no issue at all, not a warning.
func DataElements(in *instance.Instance, taskID string, types []*appfiles.DataType) []validation.Issue {
	if in == nil {
		return nil
	}
	var issues []validation.Issue
	for i := range in.Data {
		el := &in.Data[i]
		var dt *appfiles.DataType
		for _, t := range types {
			if t != nil && t.ID == el.DataType {
				dt = t
				break
			}
		}
		if dt == nil || !dt.BoundTo(taskID) {
			continue
		}
		issues = dataElementIssues(issues, el, dt)
	}
	return issues
}

func dataElementIssues(issues []validation.Issue, el *instance.DataElement, dt *appfiles.DataType) []validation.Issue {
	params := func(extra ...string) map[string]string {
		m := map[string]string{"filename": el.Filename, "dataType": dt.ID}
		for j := 0; j+1 < len(extra); j += 2 {
			m[extra[j]] = extra[j+1]
		}
		return m
	}
	issue := func(code, key, field string, p map[string]string) validation.Issue {
		return validation.Issue{
			Severity:             validation.SeverityError,
			DataElementID:        el.ID,
			Field:                field,
			Code:                 code,
			CustomTextKey:        key,
			CustomTextParameters: p,
		}
	}

	if el.ContentType == "" {
		issues = append(issues, issue(CodeMissingContentType, TextKeyMissingContentType, "", params()))
	} else {
		contentType, _, _ := strings.Cut(el.ContentType, ";")
		if len(dt.AllowedContentTypes) > 0 &&
			!slices.ContainsFunc(dt.AllowedContentTypes, func(a string) bool { return strings.EqualFold(a, contentType) }) {
			issues = append(issues, issue(CodeContentTypeNotAllowed, TextKeyContentTypeNotAllow, dt.ID,
				params("contentType", contentType, "allowedContentTypes", strings.Join(dt.AllowedContentTypes, ", "))))
		}
	}

	if dt.MaxSize != nil && *dt.MaxSize > 0 && int64(*dt.MaxSize)*1024*1024 < el.Size {
		issues = append(issues, issue(CodeDataElementTooLarge, TextKeyFileTooLarge, dt.ID,
			params("maxSize", strconv.Itoa(*dt.MaxSize))))
	}
	if dt.EnableFileScan && el.FileScanResult == instance.FileScanInfected {
		issues = append(issues, issue(CodeFileInfected, TextKeyFileInfected, dt.ID, params()))
	}
	if dt.EnableFileScan && dt.ValidationErrorOnPendingFileScan && el.FileScanResult == instance.FileScanPending {
		issues = append(issues, issue(CodeFileScanPending, TextKeyFileScanPending, dt.ID, params()))
	}
	return issues
}
