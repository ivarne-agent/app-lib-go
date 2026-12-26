package app

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"strings"

	"altinn.studio/app-lib-go/internal/api"
	"altinn.studio/app-lib-go/internal/appfiles"
)

// OptionsFunc produces the options (a code list) of an options id; see [App.OptionsProvider]. Returning a nil
// *OptionList means the provider has no options for the request, which the endpoint answers with 404. A returned
// error is logged and answered with 500.
type OptionsFunc func(ctx context.Context, r *OptionsRequest) (*OptionList, error)

// OptionsRequest is what an options provider receives.
type OptionsRequest struct {
	// ID is the options id as the client asked for it. It matched the registered id ignoring case.
	ID string
	// Language is the language query parameter, "" when the client sent none. The form bootstrap asks in the
	// user's language, "nb" by default.
	Language string
	// Query holds every query parameter of the request, the language included, one value each: the parameters a
	// component sets with queryParameters, and whatever else the client sends. Treat them as user input. The
	// form bootstrap passes none.
	Query map[string]string
}

// OptionList is the answer of an options provider, the counterpart of AppOptions.
type OptionList struct {
	Options []OptionItem
	// Parameters describe what produced the options, for example the date of a classification. They go to the
	// client in the Altinn-DownstreamParameters header, which the frontend can store in the data model with a
	// metadata binding.
	Parameters map[string]string
}

// OptionItem is one option, the counterpart of AppOption. Value is a string, a number, a bool or nil; the JSON
// type is kept, so a number value is sent as a number.
type OptionItem struct {
	Value       any
	Label       string
	Description string
	HelpText    string
	Tags        map[string]string
}

type optionsProviderReg struct {
	id   string
	fn   OptionsFunc
	site site
}

// OptionsProvider registers fn as the provider of the options with id, the counterpart of IAppOptionsProvider.
// The options endpoint (api/options/{id}) calls it with the language and the query parameters of the request; the
// ids are matched ignoring case, as in .NET.
//
// A provider wins over a file options/<id>.json of the same id at the endpoint, as in .NET. The form bootstrap,
// which sends the options of components without queryParameters and mapping together with the layouts, does the
// reverse, as .NET does: it takes the file when there is one and asks the provider only otherwise.
//
// An id may be registered once (ignoring case); a second registration, a nil fn or an empty id stops the start.
// Package codelists/ssb registers the SSB classifications of Altinn.Codelists through this method.
func (a *App) OptionsProvider(id string, fn OptionsFunc) {
	h, s := a.registry(), callerSite()
	h.register(s, "OptionsProvider("+id+")", func() {
		switch {
		case fn == nil:
			h.fail(s, "OptionsProvider(%q): fn is nil", id)
		case id == "":
			h.fail(s, "OptionsProvider: the id is empty")
		default:
			if r := h.optionsProvider(id); r != nil {
				h.fail(s, "OptionsProvider(%q): already registered at %s as %q", id, r.site, r.id)
				return
			}
			h.optionsProviders = append(h.optionsProviders, optionsProviderReg{id, fn, s})
		}
	})
}

// optionsProvider returns the registration of id, matched ignoring case, or nil.
func (h *hooks) optionsProvider(id string) *optionsProviderReg {
	for i := range h.optionsProviders {
		if strings.EqualFold(h.optionsProviders[i].id, id) {
			return &h.optionsProviders[i]
		}
	}
	return nil
}

var _ api.OptionsProviders = (*hooks)(nil)

// AppOptions is AppOptionsFactory.GetOptionsProvider(id).GetAppOptions for a registered provider.
func (h *hooks) AppOptions(ctx context.Context, id string, req api.OptionsRequest) (api.OptionsResult, bool, error) {
	h.seal()
	r := h.optionsProvider(id)
	if r == nil {
		return api.OptionsResult{}, false, nil
	}
	list, err := r.fn(ctx, &OptionsRequest{ID: id, Language: req.Language, Query: req.Query})
	if err != nil {
		return api.OptionsResult{}, true, hookErr(fmt.Sprintf("OptionsProvider(%q)", r.id), r.site, err)
	}
	if list == nil {
		return api.OptionsResult{}, true, nil
	}
	opts := make([]appfiles.AppOption, len(list.Options))
	for i, o := range list.Options {
		v, err := optionValue(o.Value)
		if err != nil {
			return api.OptionsResult{}, true, hookErr(fmt.Sprintf("OptionsProvider(%q)", r.id), r.site, fmt.Errorf("option %d (%q): %w", i, o.Label, err))
		}
		opts[i] = appfiles.AppOption{Value: v, Label: o.Label, Description: o.Description, HelpText: o.HelpText, Tags: o.Tags}
	}
	return api.OptionsResult{Options: opts, Parameters: list.Parameters}, true, nil
}

// optionValue checks that v is a value AppOption can hold (AppOptionValueType: string, number, boolean or null)
// and returns it as encoding/json writes it.
func optionValue(v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.String, reflect.Bool:
		return v, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v, nil
	case reflect.Float32, reflect.Float64:
		if f := rv.Float(); math.IsNaN(f) || math.IsInf(f, 0) {
			return nil, fmt.Errorf("value %v is not a JSON number", f)
		}
		return v, nil
	}
	return nil, fmt.Errorf("value of type %T: must be a string, number, bool or nil", v)
}
