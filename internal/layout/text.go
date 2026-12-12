package layout

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// maxTextDepth bounds text variables with the data source "text" that refer to each other.
const maxTextDepth = 32

// maxTextBytes limits one translated text. Variables with the data source "text" can make a text several
// times longer at each level, and running out of memory in Go ends the whole process.
const maxTextBytes = 1 << 20

// Translate returns the text resource with the key in the language of the user, with its variables filled in
// from the context, as the text function and .NET TranslationService do. A key without a text resource is
// returned as it is. The built-in texts of .NET (BuiltInTextResources) are not included.
func (s *State) Translate(key string, c *Context) (string, error) {
	text, found, err := s.translate(key, s.orDefault(c), 0)
	if err != nil || !found {
		return key, err
	}
	return text, nil
}

// translate returns the text and whether there is a text resource for the key.
func (s *State) translate(key string, c *Context, depth int) (string, bool, error) {
	if depth > maxTextDepth {
		return "", false, fmt.Errorf("text resource %q: variables with the data source \"text\" nest more than %d levels", key, maxTextDepth)
	}
	res, err := s.textResource(key)
	if err != nil || res == nil {
		return "", false, err
	}
	value := res.Value
	for i, v := range res.Variables {
		replacement, ok, err := s.textVariable(res.ID, v, c, depth)
		if err != nil {
			return "", false, err
		}
		if !ok {
			replacement = v.Key
			if v.DefaultValue != nil {
				replacement = *v.DefaultValue
			}
		}
		placeholder := "{" + strconv.Itoa(i) + "}"
		size := len(value) + strings.Count(value, placeholder)*(len(replacement)-len(placeholder))
		if size > maxTextBytes {
			return "", false, fmt.Errorf("text resource %q: the text is larger than %d bytes", key, maxTextBytes)
		}
		value = strings.ReplaceAll(value, placeholder, replacement)
	}
	return value, true, nil
}

// textResource finds the text resource of the key in the language of the user, in the texts of nb when the
// language has none. "appName" falls back to "ServiceName" and then to the app name of the instance.
func (s *State) textResource(key string) (*TextResource, error) {
	if s.data == nil {
		return nil, nil
	}
	lang := s.language()
	texts, err := s.data.TextResources(lang)
	if err != nil {
		return nil, err
	}
	if texts == nil && lang != "nb" {
		if texts, err = s.data.TextResources("nb"); err != nil {
			return nil, err
		}
	}
	find := func(id string) *TextResource {
		for i := range texts {
			if texts[i].ID == id {
				return &texts[i]
			}
		}
		return nil
	}
	if r := find(key); r != nil {
		return r, nil
	}
	if key == "appName" {
		if r := find("ServiceName"); r != nil {
			return r, nil
		}
		if inst := s.instance(); inst != nil && inst.AppName() != "" {
			return &TextResource{ID: "appName", Value: inst.AppName()}, nil
		}
	}
	return nil, nil
}

// indexMarker is the [{0}] of a data model path in a text variable, which is not needed since the context has
// the row indexes.
var indexMarker = regexp.MustCompile(`\[\{\d+\}\]`)

// textVariable evaluates a variable of a text resource; ok is false when it has no value.
func (s *State) textVariable(resourceID string, v TextVariable, c *Context, depth int) (string, bool, error) {
	if dataType, isModel := strings.CutPrefix(v.DataSource, "dataModel."); isModel {
		if dataType == "default" {
			if s.model == nil {
				return "", false, fmt.Errorf("Text resource '%s' uses 'dataModel.default' but no layout-set is available to determine the default data type. Use an explicit data type name instead (e.g., 'dataModel.MyDataType').", resourceID)
			}
			dataType = s.model.DefaultDataType()
		}
		value, err := s.ModelData(Binding{Field: indexMarker.ReplaceAllString(v.Key, ""), DataType: dataType}, c)
		if err != nil {
			// As in .NET, data that cannot be read does not break the text.
			return "", false, nil
		}
		text, ok := value.Text()
		return text, ok, nil
	}
	switch v.DataSource {
	case "instanceContext":
		text, err := s.instanceContext(v.Key)
		return text, err == nil, err
	case "applicationSettings":
		text, ok := s.frontendSetting(v.Key)
		return text, ok, nil
	case "text":
		if v.Key == resourceID {
			return "", false, nil
		}
		return s.translate(v.Key, c, depth+1)
	}
	// customTextParameters (none in an expression) and unknown data sources have no value.
	return "", false, nil
}
