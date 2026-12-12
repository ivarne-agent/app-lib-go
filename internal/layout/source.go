package layout

import (
	"fmt"
	"strings"
	"time"

	"altinn.studio/app-lib-go/internal/expr"
)

// source is the expr.Source of one context.
type source struct {
	state *State
	ctx   *Context
}

var _ expr.Source = (*source)(nil)

func (src *source) DataModel(field, dataType string) (expr.Value, error) {
	return src.state.ModelData(Binding{Field: field, DataType: dataType}, src.ctx)
}

// Component reads the simpleBinding of the component closest to the context. The lookup happens among the
// contexts of the data element of the calling context with row indexes that are a prefix of its own; the value
// is read with the binding of the target but the row indexes and data element of the calling context, as .NET
// does.
func (src *source) Component(id string) (expr.Value, error) {
	s, c := src.state, src.ctx
	target, err := s.FindContext(id, c.rows, c.dataElement)
	if err != nil {
		return expr.Undefined, err
	}
	if target == nil {
		info := ""
		if len(c.rows) > 0 {
			info = " with row indices " + joinInts(c.rows)
		}
		return expr.Undefined, fmt.Errorf("Unable to find component with identifier %s%s", id, info)
	}
	if target.hasChildren {
		return expr.Undefined, fmt.Errorf("Component lookup for components that are groups is not implemented")
	}
	binding, ok := target.component.Binding("simpleBinding")
	if !ok {
		return expr.Undefined, fmt.Errorf("component lookup requires the target component to have a simpleBinding")
	}
	hidden, err := target.Hidden()
	if err != nil {
		return expr.Undefined, err
	}
	if hidden {
		return expr.Null, nil
	}
	return s.ModelData(binding, c)
}

func (src *source) CountDataElements(dataType string) int {
	inst := src.state.instance()
	if inst == nil {
		return 0
	}
	n := 0
	for _, d := range inst.Data {
		if d.DataType == dataType {
			n++
		}
	}
	return n
}

func (src *source) InstanceContext(key string) (string, error) { return src.state.instanceContext(key) }

func (s *State) instanceContext(key string) (string, error) {
	inst := s.instance()
	switch key {
	case "instanceOwnerPartyId":
		if inst == nil || inst.InstanceOwner.PartyID == "" {
			return "", fmt.Errorf("InstanceOwner or PartyId is null")
		}
		return inst.InstanceOwner.PartyID, nil
	case "appId":
		if inst == nil || inst.AppID == "" {
			return "", fmt.Errorf("AppId is null")
		}
		return inst.AppID, nil
	case "instanceId":
		if inst == nil || inst.ID == "" {
			return "", fmt.Errorf("InstanceId is null")
		}
		return inst.ID, nil
	case "instanceOwnerPartyType":
		if inst == nil {
			return "unknown", nil
		}
		owner := inst.InstanceOwner
		switch {
		case strings.TrimSpace(owner.OrganisationNumber) != "":
			return "org", nil
		case strings.TrimSpace(owner.PersonNumber) != "":
			return "person", nil
		case strings.TrimSpace(owner.Username) != "":
			return "selfIdentified", nil
		}
		return "unknown", nil
	}
	return "", fmt.Errorf("Unknown Instance context property %s", key)
}

func (src *source) FrontendSetting(key string) (string, bool) { return src.state.frontendSetting(key) }

func (s *State) frontendSetting(key string) (string, bool) {
	if s.data == nil {
		return "", false
	}
	v, ok := s.data.FrontendSettings()[key]
	return v, ok
}

func (src *source) Text(key string) (string, error) {
	text, found, err := src.state.translate(key, src.ctx, 0)
	if err != nil || !found {
		return key, err
	}
	return text, nil
}

func (src *source) Language() string { return src.state.language() }

func (s *State) language() string {
	if s.data == nil || s.data.Language() == "" {
		return "nb"
	}
	return s.data.Language()
}

func (src *source) GatewayAction() (string, bool) {
	if src.state.data == nil {
		return "", false
	}
	a := src.state.data.GatewayAction()
	return a, a != ""
}

func (src *source) TimeZone() *time.Location {
	if src.state.data == nil {
		return nil
	}
	return src.state.data.TimeZone()
}
