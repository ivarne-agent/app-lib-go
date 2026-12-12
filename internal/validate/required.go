package validate

import (
	"errors"
	"slices"
	"strings"
	"unicode"

	"altinn.studio/app-lib-go/internal/expr"
	"altinn.studio/app-lib-go/internal/layout"
	"altinn.studio/app-lib-go/validation"
)

// The required issue (.NET BuiltInValidationIssues.RequiredDefinition).
const (
	RequiredCode    = "required"
	RequiredTextKey = "validation_errors.required"
)

// Required returns an error for every data model binding of a required component that is empty: null or missing,
// a string of only whitespace, or an empty list. Hidden components and everything inside them are skipped.
// The issues are in the order of the contexts, a component's children before the component itself.
//
// Each issue has the code "required", the text key "validation_errors.required", the data element and the
// indexed field of the binding, the component id and the row indexes of the context, and the custom text
// parameters field, layoutId, pageId, componentId, bindingName, pageName (the page id translated as a text key)
// and componentTitle (the title text resource binding translated, only when it is a string and not an
// expression). A state without a model gives no issues.
func Required(state *layout.State) ([]validation.Issue, error) {
	if state.Model() == nil {
		return nil, nil
	}
	pages, err := state.Contexts()
	if err != nil {
		return nil, err
	}
	var issues []validation.Issue
	for _, p := range pages {
		if issues, err = requiredRecurse(state, p, issues); err != nil {
			return nil, err
		}
	}
	return issues, nil
}

var errNoComponent = errors.New("context without component")

func requiredRecurse(state *layout.State, c *layout.Context, issues []validation.Issue) ([]validation.Issue, error) {
	comp := c.Component()
	if comp == nil {
		return nil, errNoComponent
	}
	hidden, err := c.Hidden()
	if err != nil || hidden {
		return issues, err
	}
	for _, child := range c.Children() {
		if issues, err = requiredRecurse(state, child, issues); err != nil {
			return nil, err
		}
	}
	required, err := c.Required()
	if err != nil || !required {
		return issues, err
	}
	for _, nb := range comp.Bindings() {
		value, err := state.ModelData(nb.Binding, c)
		if err != nil {
			return nil, err
		}
		if !isEmpty(value) {
			continue
		}
		issue, err := requiredIssue(state, c, nb)
		if err != nil {
			return nil, err
		}
		issues = append(issues, issue)
	}
	return issues, nil
}

// isEmpty is the emptiness test of .NET: null, a string that is empty or only whitespace, or an empty list.
func isEmpty(v expr.Value) bool {
	switch v.Kind() {
	case expr.KindNull, expr.KindUndefined:
		return true
	case expr.KindString:
		s, _ := v.AsString()
		return strings.TrimFunc(s, unicode.IsSpace) == ""
	case expr.KindArray:
		return v.JSON() == "[]"
	}
	return false
}

func requiredIssue(state *layout.State, c *layout.Context, nb layout.NamedBinding) (validation.Issue, error) {
	comp := c.Component()
	ref, err := state.ResolveBinding(nb.Binding, c)
	if err != nil {
		return validation.Issue{}, err
	}
	pageName, err := state.Translate(comp.PageID(), c)
	if err != nil {
		return validation.Issue{}, err
	}
	params := map[string]string{
		"field":       ref.Field,
		"layoutId":    comp.LayoutSetID(),
		"pageId":      comp.PageID(),
		"componentId": comp.ID(),
		"bindingName": nb.Name,
		"pageName":    pageName,
	}
	if title, ok := comp.TextResourceBinding("title"); ok && title.IsLiteralString() {
		key, _ := title.Value().AsString()
		text, err := state.Translate(key, c)
		if err != nil {
			return validation.Issue{}, err
		}
		params["componentTitle"] = text
	}
	issue := validation.Issue{
		Severity:             validation.SeverityError,
		DataElementID:        ref.DataElementID,
		Field:                ref.Field,
		ComponentID:          comp.ID(),
		RowIndexes:           slices.Clone(c.RowIndices()),
		Code:                 RequiredCode,
		CustomTextKey:        RequiredTextKey,
		CustomTextParameters: params,
	}
	return issue, nil
}
