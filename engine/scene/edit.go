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
	// Value is the new value. In a script, one without a kind removes the field,
	// so that the script's own default counts again.
	Value api.Value
}

// Apply makes an edit and returns the one that undoes it. If it fails, the
// scene is unchanged.
func (s *Scene) Apply(edit Edit) (undo Edit, err error) {
	e := s.Entity(edit.Entity)
	if e == nil {
		return Edit{}, fmt.Errorf("there is no entity %s", edit.Entity)
	}
	undo = edit
	if undo.Value, err = e.apply(edit); err != nil {
		return Edit{}, fmt.Errorf("entity %s: %w", e, err)
	}
	return undo, nil
}

// apply returns the old value.
func (e *Entity) apply(edit Edit) (old api.Value, err error) {
	if edit.Component == TransformIndex {
		return replace(&e.Transform, edit)
	}
	if edit.Component < 0 || edit.Component >= len(e.Components) {
		return old, fmt.Errorf("there is no component %d", edit.Component)
	}
	c := e.Components[edit.Component]
	switch data := c.Data.(type) {
	case nil:
		old = find(c.unknown, edit.Field)
		c.unknown = setField(c.unknown, edit.Field, edit.Value)
	case *Script:
		old = find(data.Fields.Fields, edit.Field)
		fields := setField(data.Fields.Fields, edit.Field, edit.Value)
		data.Fields = api.Value{Kind: api.KindStruct, Fields: fields}
	default:
		if old, err = replace(data, edit); err != nil {
			return old, fmt.Errorf("component %s: %w", c.Type, err)
		}
		// The new value replaces a stored one that did not fit.
		c.unknown = slices.DeleteFunc(c.unknown, func(f api.Field) bool { return f.Name == edit.Field })
	}
	return old, nil
}

// replace sets a field of the struct data points to and returns its old value.
func replace(data any, edit Edit) (old api.Value, err error) {
	fields, err := value.Fields(data)
	if err != nil {
		return old, err
	}
	return find(fields, edit.Field), value.SetField(data, edit.Field, edit.Value)
}

// find returns the value of a field, or one without a kind.
func find(fields []api.Field, name string) api.Value {
	if i := slices.IndexFunc(fields, func(f api.Field) bool { return f.Name == name }); i >= 0 {
		return fields[i].Value
	}
	return api.Value{}
}

// setField returns fields with one of them changed, added or, for a value
// without a kind, removed. It leaves the slice it is given alone, because that
// may be shared.
func setField(fields []api.Field, name string, v api.Value) []api.Field {
	fields = slices.Clone(fields)
	if v.Kind == 0 {
		return slices.DeleteFunc(fields, func(f api.Field) bool { return f.Name == name })
	}
	if i := slices.IndexFunc(fields, func(f api.Field) bool { return f.Name == name }); i >= 0 {
		fields[i].Value = v
		return fields
	}
	return append(fields, api.Field{Name: name, Value: v})
}
