package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"altinn.studio/app-lib-go/instance"
	"altinn.studio/app-lib-go/internal/layout"
	"altinn.studio/app-lib-go/internal/platform/pdf"
	"altinn.studio/app-lib-go/internal/platform/storage"
	"altinn.studio/app-lib-go/internal/process"
)

const (
	pdfContentType         = "application/pdf"
	pdfDefaultFileNameKey  = "pdf.default_file_name"
	pdfDefaultAppNameFiles = "Altinn PDF"
)

// cmdExecuteServiceTask is ExecuteServiceTask for the one service task type of this runtime, pdf, with its one
// stage (design/process.md 6.6, PdfServiceTask.Execute): render the task's page with the PDF generator as the
// service owner, stage it as ref-data-as-pdf generated from the task, and ask for the next transition.
func (s *Server) cmdExecuteServiceTask(ctx context.Context, c *commandContext) commandResult {
	if c.Payload == nil {
		return failf("ExecuteServiceTask has no payload")
	}
	var p process.ServiceTaskPayload
	if err := json.Unmarshal([]byte(*c.Payload), &p); err != nil || p.Type != process.PayloadServiceTask {
		return failf("ExecuteServiceTask payload is invalid")
	}
	if p.ServiceTaskType != process.TaskTypePDF || p.ItemIndex != 0 {
		return failf("No service task stage %d found for type %s", p.ItemIndex, p.ServiceTaskType)
	}
	in := c.Work.in
	taskID := currentTaskID(in)
	task := s.taskOf(taskID)
	if task == nil || !s.process.IsServiceTask(taskID) || task.Type != process.TaskTypePDF {
		return failf("the current task %q is not a pdf service task", taskID)
	}
	if s.pdf == nil {
		return commandResult{Retryable: errors.New("no PDF generator is configured (PlatformSettings__ApiPdf2Endpoint)")}
	}
	language := c.Actor.Language
	if language == "" {
		language = "nb"
	}
	var autoTasks []string
	fileKey := ""
	if task.PDF != nil {
		autoTasks, fileKey = task.PDF.AutoPDFTaskIDs, task.PDF.FilenameTextResourceKey
	}
	token, _ := storage.ContextToken(ctx)
	body, err := s.pdf.Generate(ctx, pdf.NewRequest(s.pdfPageURL(in, taskID, language, autoTasks), []pdf.Cookie{pdf.RuntimeCookie(token)}))
	if err != nil {
		return commandResult{Retryable: err}
	}
	name, err := s.pdfFileName(ctx, c.Work, fileKey, language)
	if err != nil {
		return commandResult{Permanent: err}
	}
	c.Work.AddBinary(process.PDFDataType, pdfContentType, name, body, taskID)
	return commandResult{Continue: true}
}

// pdfPageURL is PdfService.BuildUri: {ExternalAppBaseUrl}instance/{instanceId}/{task}?pdf=1&lang={lang} and a
// &task= per autoPdfTaskIds, as .NET writes them (not escaped, P16).
func (s *Server) pdfPageURL(in *instance.Instance, taskID, language string, autoTasks []string) string {
	u := s.cfg.FormattedExternalAppBaseURL(s.files.Org(), s.files.App()) + "instance/" + in.ID + "/" + taskID +
		"?pdf=1&lang=" + url.QueryEscape(language)
	for _, t := range autoTasks {
		u += "&task=" + t
	}
	return u
}

// pdfFileName is PdfFileNameResolver.GetFileName: the text of the task's filenameTextResourceKey, else of
// pdf.default_file_name, else the built-in "{appName}.pdf"; made a file name, with ".pdf" added when missing.
func (s *Server) pdfFileName(ctx context.Context, u *unitOfWork, key, language string) (string, error) {
	state := layout.NewState(nil, &evalData{ctx: ctx, s: s, in: u.in, docs: u.FormData, language: language})
	translate := func(k string) (string, error) {
		t, err := state.Translate(k, nil)
		if err != nil || t == k {
			return "", err
		}
		return t, nil
	}
	name := ""
	var err error
	switch {
	case key != "":
		if name, err = translate(key); err == nil && name == "" {
			err = errors.New("The PDF file name text resource '" + key + "' is missing or empty.")
		}
	default:
		if name, err = translate(pdfDefaultFileNameKey); err == nil && name == "" {
			var app string
			if app, err = translate("appName"); app == "" {
				app = pdfDefaultAppNameFiles
			}
			name = app + ".pdf"
		}
	}
	if err != nil {
		return "", err
	}
	name = strings.NewReplacer("/", "_", "\x00", "_").Replace(name)
	if !strings.HasSuffix(strings.ToLower(name), ".pdf") {
		name += ".pdf"
	}
	return name, nil
}
