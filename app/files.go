package app

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/appfiles"
	"altinn.studio/app-lib-go/validation"
)

// File is an upload as file analysers and validators see it, after the runtime's own checks of file name, content
// type and size. Content is the whole file; do not change it.
type File struct {
	// DataType is the id of the data type the file is uploaded to.
	DataType string
	// Filename is the sanitized file name from Content-Disposition.
	Filename string
	// ContentType is the Content-Type of the upload as the client sent it.
	ContentType string
	Content     []byte
	// Language is the language of the user, or empty.
	Language string
}

// FileAnalysis is what a file analyser found out about a file, the counterpart of FileAnalysisResult. The runtime
// sets AnalyzerID and Filename.
type FileAnalysis struct {
	AnalyzerID string
	Filename   string
	// Extensions are the file extensions the content fits, without dots.
	Extensions []string
	// MimeType is the content type the content is, as far as the analyser can tell.
	MimeType string
	Metadata map[string]string
}

// FileCheck is what a file validator receives: the file and the analyses of the data type's enabledFileAnalysers, in
// that order. Unlike .NET, where a validator gets only the analyses, it also gets the file.
type FileCheck struct {
	File
	Analyses []FileAnalysis
}

// Analysis returns the analysis of the analyser with the id, if it ran.
func (c *FileCheck) Analysis(analyzerID string) (FileAnalysis, bool) {
	for _, a := range c.Analyses {
		if a.AnalyzerID == analyzerID {
			return a, true
		}
	}
	return FileAnalysis{}, false
}

// FileAnalyzeFunc is a file analyser; see [App.FileAnalyzer].
type FileAnalyzeFunc func(ctx context.Context, f *File) (FileAnalysis, error)

// FileValidateFunc is a file validator; see [App.FileValidator].
type FileValidateFunc func(ctx context.Context, c *FileCheck) ([]validation.Issue, error)

type fileAnalyzerReg struct {
	fn   FileAnalyzeFunc
	site site
}

type fileValidatorReg struct {
	fn   FileValidateFunc
	site site
}

// FileAnalyzer registers a file analyser under id, the counterpart of IFileAnalyzer. It runs on an upload to every
// data type that lists id in enabledFileAnalysers in applicationmetadata.json, in the order of that list, before
// the file validators of the data type, which get its result. An id may be registered once; every id a data type
// lists must be registered, which is checked at startup. A returned error aborts the upload with a server error.
func (a *App) FileAnalyzer(id string, fn FileAnalyzeFunc) {
	h, s := a.registry(), callerSite()
	h.register(s, "FileAnalyzer("+id+")", func() {
		switch {
		case fn == nil:
			h.fail(s, "FileAnalyzer(%q): fn is nil", id)
		case id == "":
			h.fail(s, "FileAnalyzer: the id is empty")
		case h.fileAnalyzers[id].fn != nil:
			h.fail(s, "FileAnalyzer(%q): already registered at %s", id, h.fileAnalyzers[id].site)
		default:
			if h.fileAnalyzers == nil {
				h.fileAnalyzers = map[string]fileAnalyzerReg{}
			}
			h.fileAnalyzers[id] = fileAnalyzerReg{fn, s}
		}
	})
}

// FileValidator registers a file validator under id, the counterpart of IFileValidator. It runs on an upload to
// every data type that lists id in enabledFileValidators, in the order of that list, after the data type's
// analysers. It refuses the upload by returning at least one issue with severity error: the upload then answers
// 400 with the issues of every validator that refused it, which the frontend shows under the component. Issues of a
// validator that returns no error are dropped, as in .NET. An issue with a CustomTextKey and no Description gets
// the text of the key in the user's language. A returned error aborts the upload with a server error. An id may be
// registered once; every id a data type lists must be registered, which is checked at startup.
func (a *App) FileValidator(id string, fn FileValidateFunc) {
	h, s := a.registry(), callerSite()
	h.register(s, "FileValidator("+id+")", func() {
		switch {
		case fn == nil:
			h.fail(s, "FileValidator(%q): fn is nil", id)
		case id == "":
			h.fail(s, "FileValidator: the id is empty")
		case h.fileValidators[id].fn != nil:
			h.fail(s, "FileValidator(%q): already registered at %s", id, h.fileValidators[id].site)
		default:
			if h.fileValidators == nil {
				h.fileValidators = map[string]fileValidatorReg{}
			}
			h.fileValidators[id] = fileValidatorReg{fn, s}
		}
	})
}

// checkFileHooks reports the ids that data types list in enabledFileAnalysers or enabledFileValidators and that
// are not registered. .NET skips an unknown id silently (FileAnalyzerFactory.cs:27, FileValidatorFactory.cs:29);
// here it stops the start, since an upload would otherwise pass a check the app meant to make. The caller holds
// h.mu.
func (h *hooks) checkFileHooks(types []*appfiles.DataType) []error {
	var errs []error
	for _, d := range types {
		for _, id := range d.EnabledFileAnalysers {
			if _, ok := h.fileAnalyzers[id]; !ok {
				errs = append(errs, fmt.Errorf("data type %q lists file analyser %q in enabledFileAnalysers, but no app.FileAnalyzer(%q, ...) is registered (registered: %v)",
					d.ID, id, id, slices.Sorted(maps.Keys(h.fileAnalyzers))))
			}
		}
		for _, id := range d.EnabledFileValidators {
			if _, ok := h.fileValidators[id]; !ok {
				errs = append(errs, fmt.Errorf("data type %q lists file validator %q in enabledFileValidators, but no app.FileValidator(%q, ...) is registered (registered: %v)",
					d.ID, id, id, slices.Sorted(maps.Keys(h.fileValidators))))
			}
		}
	}
	return errs
}

var _ api.FileChecker = (*hooks)(nil)

// CheckFile is FileService.RunFileAnalysisAndValidation: the analysers of the data type, then its validators with
// the analyses. A validator refuses with an issue of severity error; the issues of the refusing validators are
// returned, each with the validator's id as Source (.NET uses the class name of the validator).
func (h *hooks) CheckFile(ctx context.Context, f api.UploadedFile) ([]validation.Issue, error) {
	h.seal()
	file := File{DataType: f.DataType, Filename: f.Filename, ContentType: f.ContentType, Content: f.Content, Language: f.Language}
	var analyses []FileAnalysis
	for _, id := range f.Analysers {
		r, ok := h.fileAnalyzers[id]
		if !ok {
			return nil, fmt.Errorf("file analyser %q of data type %q is not registered", id, f.DataType)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		fc := file
		res, err := r.fn(ctx, &fc)
		if err != nil {
			return nil, hookErr(fmt.Sprintf("FileAnalyzer(%q)", id), r.site, err)
		}
		res.AnalyzerID, res.Filename = id, f.Filename
		analyses = append(analyses, res)
	}
	var refused []validation.Issue
	for _, id := range f.Validators {
		r, ok := h.fileValidators[id]
		if !ok {
			return nil, fmt.Errorf("file validator %q of data type %q is not registered", id, f.DataType)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		c := &FileCheck{File: file, Analyses: slices.Clone(analyses)}
		got, err := r.fn(ctx, c)
		if err != nil {
			return nil, hookErr(fmt.Sprintf("FileValidator(%q)", id), r.site, err)
		}
		if !slices.ContainsFunc(got, func(i validation.Issue) bool { return i.Severity == validation.SeverityError }) {
			continue
		}
		for _, i := range got {
			i.Source = id
			refused = append(refused, i)
		}
	}
	return refused, nil
}
