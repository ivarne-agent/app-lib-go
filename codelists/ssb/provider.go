package ssb

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"altinn.studio/app-lib-go/app"
)

// AddClassifications registers the options ids of the SSB part of .NET's services.AddAltinnCodelists()
// (AddSSBClassifications): kjønn, næringsgruppering, yrker, sivilstand, grunnbeløpfolketrygden, fylker, kommuner
// and land. A nil client is NewClient().
func AddClassifications(a *app.App, c *Client) {
	if c == nil {
		c = NewClient()
	}
	for _, d := range []struct {
		id string
		cl Classification
	}{
		{"kjønn", Sex},
		{"næringsgruppering", IndustryGrouping},
		{"yrker", Occupations},
		{"sivilstand", MaritalStatus},
		{"grunnbeløpfolketrygden", BaseAmountNationalInsurance},
		{"fylker", Counties},
		{"kommuner", Municipalities},
		{"land", Countries},
	} {
		a.OptionsProvider(d.id, c.Provider(d.cl))
	}
}

// ProviderOption configures [Client.Provider].
type ProviderOption func(*provider)

// WithDefaults sets query parameters (level, variant, ...) the provider uses when the request does not set them,
// defaultKeyValuePairs in .NET.
func WithDefaults(kv map[string]string) ProviderOption {
	return func(p *provider) { p.defaults = maps.Clone(kv) }
}

// WithDescription sets how an option's description is made from the code; the default is none. [Notes] maps the
// notes, as MapNotesToDescription.
func WithDescription(f func(Code) string) ProviderOption {
	return func(p *provider) { p.description = f }
}

// WithHelpText sets how an option's help text is made from the code; the default is [Notes], as
// MapNotesToHelpText. nil gives none.
func WithHelpText(f func(Code) string) ProviderOption { return func(p *provider) { p.helpText = f } }

// Notes returns the notes of the code.
func Notes(c Code) string { return c.Notes }

type provider struct {
	c           *Client
	id          Classification
	defaults    map[string]string
	description func(Code) string
	helpText    func(Code) string
}

// Provider returns an options provider for classification id, ClassificationCodelistProvider in .NET. Value is the
// code, label the name, description and help text as the options say. The query parameters of the request
// override the defaults: date (yyyy-MM-dd; default today), level, variant, selectCodes, parentCode (kept after the
// fetch, since KLASS has no such filter), orderBy and orderByDesc (name, code, description or helpText; orderBy
// also selectCodes: the position of the code in the selectCodes text). The language is the request's, nb when it
// has none.
//
// The downstream parameters are the merged query parameters plus id, variant, date, language, level and
// parentCode where the query does not set them, as in .NET, including its date format (MM/dd/yyyy).
func (c *Client) Provider(id Classification, opts ...ProviderOption) app.OptionsFunc {
	p := &provider{c: c, id: id, defaults: map[string]string{}, helpText: Notes}
	for _, o := range opts {
		o(p)
	}
	return p.options
}

func (p *provider) options(ctx context.Context, r *app.OptionsRequest) (*app.OptionList, error) {
	kv := maps.Clone(p.defaults)
	maps.Copy(kv, r.Query)

	today := p.c.now()
	day := today
	var date time.Time
	if s := kv["date"]; s != "" {
		d, err := time.ParseInLocation(time.DateOnly, s, today.Location())
		if err != nil {
			return nil, fmt.Errorf("query parameter date %q is not yyyy-MM-dd", s)
		}
		date, day = d, d
	}
	language := r.Language
	if language == "" {
		language = "nb"
	}
	selectCodes := kv["selectCodes"]
	codes, err := p.c.Codes(ctx, p.id, Query{Language: language, Date: date, Level: kv["level"], Variant: kv["variant"], SelectCodes: selectCodes})
	if err != nil {
		return nil, err
	}

	parent := kv["parentCode"]
	opts := make([]app.OptionItem, 0, len(codes))
	for _, c := range codes {
		if parent != "" && c.ParentCode != parent {
			continue
		}
		o := app.OptionItem{Value: c.Code, Label: c.Name}
		if p.description != nil {
			o.Description = p.description(c)
		}
		if p.helpText != nil {
			o.HelpText = p.helpText(c)
		}
		opts = append(opts, o)
	}
	sortOptions(opts, kv["orderBy"], kv["orderByDesc"], selectCodes)

	params := maps.Clone(kv)
	for k, v := range map[string]string{
		"id":         strconv.Itoa(int(p.id)),
		"variant":    kv["variant"],
		"date":       day.Format("01/02/2006"), // DateOnly.ToString(CultureInfo.InvariantCulture)
		"language":   r.Language,
		"level":      kv["level"],
		"parentCode": parent,
	} {
		if _, ok := params[k]; !ok {
			params[k] = v
		}
	}
	return &app.OptionList{Options: opts, Parameters: params}, nil
}

// sortOptions is ClassificationCodelistProvider.SortAppOptions: orderBy selectCodes by the position of the value in
// selectCodes, else orderBy, else orderByDesc, each by name, code, description or helpText; an unknown key leaves
// the order of SSB. The sorts are stable, as LINQ's. Strings compare by byte (ordinal); .NET compares with the
// current culture.
func sortOptions(opts []app.OptionItem, orderBy, orderByDesc, selectCodes string) {
	if (orderBy == "" && orderByDesc == "") || len(opts) == 0 {
		return
	}
	keys := map[string]func(app.OptionItem) string{
		"name":        func(o app.OptionItem) string { return o.Label },
		"code":        func(o app.OptionItem) string { return o.Value.(string) },
		"description": func(o app.OptionItem) string { return o.Description },
		"helpText":    func(o app.OptionItem) string { return o.HelpText },
	}
	if orderBy == "selectCodes" && selectCodes != "" {
		slices.SortStableFunc(opts, func(a, b app.OptionItem) int {
			return cmp.Compare(strings.Index(selectCodes, a.Value.(string)), strings.Index(selectCodes, b.Value.(string)))
		})
		return
	}
	if key, ok := keys[orderBy]; ok {
		slices.SortStableFunc(opts, func(a, b app.OptionItem) int { return strings.Compare(key(a), key(b)) })
	} else if key, ok := keys[orderByDesc]; ok {
		slices.SortStableFunc(opts, func(a, b app.OptionItem) int { return strings.Compare(key(b), key(a)) })
	}
}
