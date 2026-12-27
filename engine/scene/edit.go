package scene

import (
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// TransformIndex is the Component of an Edit that changes the transform.
const TransformIndex = -1

// Edit changes one field of an entity. The editor makes the same edit to its
// own scene and to the running game's.
type Edit struct {
	Entity    string // an ID
	Component int    // index in Entity.Components, or TransformIndex
	Field     string // for a Script component, a field of the script itself
	Value     api.Value
}

// Apply makes an edit. If it fails, the scene is unchanged.
func (s *Scene) Apply(edit Edit) error {
	e := s.Entity(edit.Entity)
	if e == nil {
		return fmt.Errorf("there is no entity %s", edit.Entity)
	}
	if err := e.apply(edit); err != nil {
		return fmt.Errorf("entity %s: %w", e, err)
	}
	return nil
}

func (e *Entity) apply(edit Edit) error {
	if edit.Component == TransformIndex {
		return value.SetField(&e.Transform, edit.Field, edit.Value)
	}
	if edit.Component < 0 || edit.Component >= len(e.Components) {
		return fmt.Errorf("there is no component %d", edit.Component)
	}
	c := e.Components[edit.Component]
	switch data := c.Data.(type) {
	case nil:
		c.unknown = setField(c.unknown, edit.Field, edit.Value)
	case *Script:
		fields := setField(data.Fields.Fields, edit.Field, edit.Value)
		data.Fields = api.Value{Kind: api.KindStruct, Fields: fields}
	default:
		if err := value.SetField(data, edit.Field, edit.Value); err != nil {
			return fmt.Errorf("component %s: %w", c.Type, err)
		}
		// The new value replaces a stored one that did not fit.
		c.unknown = slices.DeleteFunc(c.unknown, func(f api.Field) bool { return f.Name == edit.Field })
	}
	return nil
}

// setField returns fields with one of them changed or added. It leaves the
// slice it is given alone, because that may be shared.
func setField(fields []api.Field, name string, v api.Value) []api.Field {
	fields = slices.Clone(fields)
	if i := slices.IndexFunc(fields, func(f api.Field) bool { return f.Name == name }); i >= 0 {
		fields[i].Value = v
		return fields
	}
	return append(fields, api.Field{Name: name, Value: v})
}
