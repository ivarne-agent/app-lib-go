package main

import (
	"bytes"
	"context"
	"image"
	_ "image/png" // registers the PNG decoder for image.DecodeConfig
	"strconv"

	"altinn.studio/app-lib-go/app"
	"altinn.studio/app-lib-go/validation"
)

// A4 in pixels at 72 dpi, the size kun-a4 demands of a PNG.
const (
	a4Width  = 595
	a4Height = 842
)

// kunA4 is the file validator "kun-a4", enabled on the data type vedlegg in applicationmetadata.json: a PNG must be
// exactly A4 sized (595 x 842 pixels). The plan (design/m4.md, A5) only says "refuses a PNG not 595x842", so a file
// that is not a PNG (the PDFs the data type also allows) is not this validator's business and passes; a file the
// client calls image/png that does not decode as one is refused. The refusal is one error issue with the text key
// vedlegg.ikke-a4, which the runtime translates and returns in a 400 "File validation failed".
func kunA4(_ context.Context, c *app.FileCheck) ([]validation.Issue, error) {
	if c.ContentType != "image/png" {
		return nil, nil
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(c.Content))
	if err != nil || format != "png" || cfg.Width != a4Width || cfg.Height != a4Height {
		issue := validation.Error("", "vedlegg.ikke-a4").WithParams(map[string]string{"filename": c.Filename})
		if err == nil {
			issue = issue.WithParams(map[string]string{
				"filename": c.Filename, "width": strconv.Itoa(cfg.Width), "height": strconv.Itoa(cfg.Height),
			})
		}
		return []validation.Issue{issue}, nil
	}
	return nil, nil
}

func registerFiles(a *app.App) {
	a.FileValidator("kun-a4", kunA4)
}
