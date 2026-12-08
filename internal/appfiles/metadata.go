package appfiles

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
)

// AltinnNugetVersion is what applicationMetadata.altinnNugetVersion says. .NET writes the version of its own
// Altinn.App.Core assembly (format major.minor.patch.build; "9.0.0.0" for 9.0.0-preview.15). The frontend does not
// read the value (no reference in src/App/frontend or in the bundle), but it is part of the contract of the v9
// runtime, so the Go runtime claims the same version it is compatible with. See docs/m1-foundation-notes.md.
const AltinnNugetVersion = "9.0.0.0"

// Metadata is the application metadata as the runtime serves it: a JSON object whose properties keep the declaration
// order of the .NET classes (Application, then ApplicationMetadata's own properties, as System.Text.Json writes
// them), which is what makes a byte comparison with a .NET app possible.
type Metadata struct {
	members []member
}

type member struct {
	key   string
	value any
}

// MarshalJSON writes the members in order.
func (m *Metadata) MarshalJSON() ([]byte, error) { return marshalMembers(m.members) }

// Get returns the raw JSON of a top-level property. Properties that are objects the runtime built itself (onEntry,
// dataTypes, partyTypesAllowed) are marshalled first, so every value comes back as JSON.
func (m *Metadata) Get(key string) (json.RawMessage, bool) {
	for _, mem := range m.members {
		if mem.key == key {
			b, err := json.Marshal(mem.value)
			return b, err == nil
		}
	}
	return nil, false
}

// orderedObject is a JSON object that keeps the order of its members.
type orderedObject []member

func (o orderedObject) MarshalJSON() ([]byte, error) { return marshalMembers(o) }

func marshalMembers(ms []member) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, m := range ms {
		if i > 0 {
			buf.WriteByte(',')
		}
		k, err := json.Marshal(m.key)
		if err != nil {
			return nil, err
		}
		v, err := json.Marshal(m.value)
		if err != nil {
			return nil, err
		}
		buf.Write(k)
		buf.WriteByte(':')
		buf.Write(v)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// prop describes one property of a .NET type: its name, the value written when the file has none (nil: null), and
// whether a null is left out even where nulls are written (JsonIgnoreCondition.WhenWritingNull).
type prop struct {
	name         string
	def          json.RawMessage
	skipWhenNull bool
}

func p(name string) prop              { return prop{name: name} }
func pd(name string, def string) prop { return prop{name: name, def: json.RawMessage(def)} }
func pOptional(name string) prop      { return prop{name: name, skipWhenNull: true} }
func names(ps []prop) []string        { return mapSlice(ps, func(x prop) string { return x.name }) }
func mapSlice[T, U any](in []T, f func(T) U) []U {
	out := make([]U, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}

// The properties in .NET declaration order (Altinn.Platform.Storage.Interface.Models and Altinn.App.Core.Models).
var (
	appProps = []prop{
		p("id"), pd("features", "{}"), p("onEntry"), p("logo"), pd("altinnNugetVersion", `"`+AltinnNugetVersion+`"`),
		p("promptForParty"), pd("externalApiIds", "[]"), p("onProcessEnd"),
		p("versionId"), p("org"), p("title"), p("validFrom"), p("validTo"), p("processId"), p("dataTypes"),
		p("partyTypesAllowed"), pd("autoDeleteOnProcessEnd", "false"), p("preventInstanceDeletionForDays"),
		p("presentationFields"), p("dataFields"), p("eFormidling"), p("messageBoxConfig"), p("copyInstanceSettings"),
		p("apiScopes"), p("storageAccountNumber"), pd("disallowUserInstantiation", "false"), p("homepage"),
		p("keywords"), p("description"), p("access"), p("contactPoints"), p("status"),
		p("created"), p("createdBy"), p("lastChanged"), p("lastChangedBy"),
	}
	onEntryProps  = []prop{p("instanceSelection"), pd("show", `"new-instance"`)}
	dataTypeProps = []prop{
		p("id"), p("description"), p("allowedContentTypes"), p("allowedContributers"), p("allowedContributors"),
		p("actionRequiredToRead"), p("actionRequiredToWrite"), p("appLogic"), p("taskId"), pOptional("taskIds"),
		p("maxSize"), pd("maxCount", "0"), pd("minCount", "0"), p("grouping"), pOptional("enablePdfCreation"),
		pd("enableFileScan", "false"), pd("validationErrorOnPendingFileScan", "false"),
		pd("enabledFileAnalysers", "[]"), pd("enabledFileValidators", "[]"), p("allowedKeysForUserDefinedMetadata"),
	}
	appLogicProps = []prop{
		p("autoCreate"), p("classRef"), p("schemaRef"), pd("allowAnonymousOnStateless", "false"),
		pd("autoDeleteOnProcessEnd", "false"), pd("disallowUserCreate", "false"), pd("disallowUserDelete", "false"),
		p("shadowFields"),
	}
	partyTypesProps = []prop{
		pd("bankruptcyEstate", "false"), pd("organisation", "false"), pd("person", "false"), pd("subUnit", "false"),
	}
)

func isNull(v json.RawMessage) bool { return len(v) == 0 || string(bytes.TrimSpace(v)) == "null" }

// typedObject is what System.Text.Json makes of a .NET type: the known properties in declaration order with their
// defaults, unknown ones dropped. A null is written as null when includeNulls, and left out otherwise.
func typedObject(raw map[string]json.RawMessage, props []prop, includeNulls bool, nested map[string]func(json.RawMessage) any) orderedObject {
	raw = canonicalKeys(raw, names(props), false)
	out := make(orderedObject, 0, len(props))
	for _, pr := range props {
		v := raw[pr.name]
		if isNull(v) {
			v = pr.def
		}
		if !isNull(v) {
			if f := nested[pr.name]; f != nil {
				out = append(out, member{pr.name, f(v)})
			} else {
				out = append(out, member{pr.name, v})
			}
			continue
		}
		if includeNulls && !pr.skipWhenNull {
			out = append(out, member{pr.name, nil})
		}
	}
	return out
}

func objectOf(v json.RawMessage) (map[string]json.RawMessage, bool) {
	var m map[string]json.RawMessage
	if json.Unmarshal(v, &m) != nil || m == nil {
		return nil, false
	}
	return m, true
}

// ApplicationMetadata returns the metadata as the runtime serves it: the file, plus what app-lib adds (feature
// toggles, altinnNugetVersion, the entry default) and the defaults of the non-nullable properties, in the order and
// with the nested defaults .NET writes. With includeNulls the unset properties appear as null, as on the REST
// endpoint; the global data omits them. Unknown top-level properties follow the known ones, sorted by name; unknown
// properties of dataTypes, appLogic and onEntry are dropped, as the typed .NET model does.
func (f *Files) ApplicationMetadata(features map[string]bool, includeNulls bool) *Metadata {
	raw := map[string]json.RawMessage{}
	for k, v := range f.metadata {
		raw[k] = v
	}
	fb, _ := json.Marshal(nonNil(features))
	raw["features"] = fb
	raw["externalApiIds"] = json.RawMessage(`[]`) // AppMetadata sets it from the registered external APIs; the Go runtime has none
	raw["altinnNugetVersion"] = json.RawMessage(`"` + AltinnNugetVersion + `"`)
	if isNull(raw["onEntry"]) {
		raw["onEntry"] = json.RawMessage(`{}`) // the frontend reads onEntry.show without a guard
	}

	nested := map[string]func(json.RawMessage) any{
		"onEntry": func(v json.RawMessage) any {
			m, ok := objectOf(v)
			if !ok {
				return v
			}
			return typedObject(m, onEntryProps, includeNulls, nil)
		},
		"partyTypesAllowed": func(v json.RawMessage) any {
			m, ok := objectOf(v)
			if !ok {
				return v
			}
			return typedObject(m, partyTypesProps, includeNulls, nil)
		},
		"dataTypes": func(v json.RawMessage) any {
			var items []json.RawMessage
			if json.Unmarshal(v, &items) != nil {
				return v
			}
			out := make([]any, 0, len(items))
			for _, it := range items {
				m, ok := objectOf(it)
				if !ok {
					out = append(out, it)
					continue
				}
				out = append(out, typedObject(m, dataTypeProps, includeNulls, map[string]func(json.RawMessage) any{
					"appLogic": func(v json.RawMessage) any {
						m, ok := objectOf(v)
						if !ok {
							return v
						}
						return typedObject(m, appLogicProps, includeNulls, nil)
					},
				}))
			}
			return out
		},
	}
	known := typedObject(raw, appProps, includeNulls, nested)

	// ApplicationMetadata.UnmappedProperties: whatever else the file has, written last.
	var extra []string
	for k, v := range raw {
		if !slices.ContainsFunc(appProps, func(pr prop) bool { return strings.EqualFold(pr.name, k) }) && !isNull(v) {
			extra = append(extra, k)
		}
	}
	slices.Sort(extra)
	for _, k := range extra {
		known = append(known, member{k, raw[k]})
	}
	return &Metadata{members: known}
}

func nonNil(m map[string]bool) map[string]bool {
	if m == nil {
		return map[string]bool{}
	}
	return m
}
