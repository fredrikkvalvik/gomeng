package scene

import (
	"errors"
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Edit is one change to a scene, as plain data: SetField, Together or one of the
// types in edit_structure.go. The editor makes the same edit to its own scene and to the
// running game's.
type Edit interface {
	// apply makes the edit and returns the one that undoes it. If it fails, the
	// scene is unchanged.
	apply(s *Scene) (undo Edit, err error)
}

// Apply makes an edit and returns the one that undoes it. If it fails, the
// scene is unchanged.
func (s *Scene) Apply(edit Edit) (undo Edit, err error) {
	if edit == nil {
		return nil, errors.New("there is no edit to make")
	}
	return edit.apply(s)
}

// TransformIndex is the Component of a SetField that changes the transform.
const TransformIndex = -1

// SetField changes one field of an entity.
type SetField struct {
	Entity    api.EntityID
	Component int           // index in Entity.Components, or TransformIndex
	Field     api.FieldName // for a Script component, a field of the script itself
	// Value is the new value. One without a kind is for what counts if nobody has set the
	// field: the default of the script, or what a new component has.
	Value api.Value
	// Item says that only one number of a vector changes, from 1, or is 0. The others
	// stay what they are where the edit is made: scripts can have changed them in the
	// running game, and that is not part of the edit. Value still has all of them, for
	// a field that has no value yet.
	Item int
	// Follow says that Value comes from the template of an entity that is placed with one,
	// and that the field follows it from now on. Otherwise the value is the entity's own.
	Follow bool
}

// Over returns what the field gets where it now is old.
func (edit SetField) Over(old api.Value) api.Value {
	at := edit.Item - 1
	if at < 0 || at >= len(old.List) || len(edit.Value.List) != len(old.List) {
		return edit.Value
	}
	old.List = slices.Clone(old.List)
	old.List[at] = edit.Value.List[at]
	return old
}

func (edit SetField) apply(s *Scene) (undo Edit, err error) {
	e, err := s.find(edit.Entity)
	if err != nil {
		return nil, err
	}
	if e.placed != nil && !edit.Follow && edit.Value.Kind == 0 {
		return nil, fmt.Errorf("entity %s: %s must have a value of its own, or follow its template", e, edit.Field)
	}
	own := e.IsOwn(edit.Component, edit.Field)
	old, err := e.set(edit, s.types)
	if err != nil {
		return nil, fmt.Errorf("entity %s: %w", e, err)
	}
	e.setOwn(edit.Component, edit.Field, !edit.Follow)
	edit.Value, edit.Follow = old, !own
	return edit, nil
}

// Together makes several edits in order, or none if one of them fails. It is also for values
// that only fit together: the running game checks what they are in the end.
type Together struct{ Edits []Edit }

func (edit Together) apply(s *Scene) (undo Edit, err error) {
	var back Together // in the order to make them
	for _, e := range edit.Edits {
		undo, err := s.Apply(e)
		if err != nil {
			_, _ = back.apply(s) // it cannot fail right after what it undoes
			return nil, err
		}
		back.Edits = slices.Insert(back.Edits, 0, undo)
	}
	return back, nil
}

// find returns the entity with the given ID, or an error.
func (s *Scene) find(id api.EntityID) (*Entity, error) {
	if e := s.byID[id]; e != nil {
		return e, nil
	}
	return nil, fmt.Errorf("there is no entity %s", id)
}

// set returns the old value.
func (e *Entity) set(edit SetField, types *Catalogue) (old api.Value, err error) {
	if edit.Component == TransformIndex {
		if by := e.PlacedBy(); by != "" && edit.Field == api.PositionField {
			return old, fmt.Errorf("it cannot be moved, because %s places it", by)
		}
		if e.Is3D() && (edit.Field == api.RotationField || edit.Field == api.ScaleField) {
			return old, fmt.Errorf("its %s in 2D does not count: change that of its Transform3D", edit.Field)
		}
		return replace(&e.Transform, edit)
	}
	if edit.Component < 0 || edit.Component >= len(e.Components) {
		return old, fmt.Errorf("there is no component %d", edit.Component)
	}
	c := e.Components[edit.Component]
	if _, ok := c.Data.(*Script); !ok && edit.Value.Kind == 0 {
		// The editor made this edit when it did not know the type yet.
		edit.Value, edit.Item = find(types.types[c.Type].fresh, edit.Field), 0
	}
	switch data := c.Data.(type) {
	case nil:
		old = find(c.unknown, edit.Field)
		c.unknown = setField(c.unknown, edit.Field, edit.Over(old))
	case *Script:
		old = find(data.Fields.Fields, edit.Field)
		fields := setField(data.Fields.Fields, edit.Field, edit.Over(old))
		data.Fields = api.Value{} // without any, as in a file that says nothing about them
		if len(fields) > 0 {
			data.Fields = api.Value{Kind: api.KindStruct, Fields: fields}
		}
	default:
		if old, err = replace(data, edit); err != nil {
			return old, fmt.Errorf("component %s: %w", c.Type, err)
		}
		// The new value replaces a stored one that did not fit.
		c.unknown = setField(c.unknown, edit.Field, api.Value{})
	}
	return old, nil
}

// replace sets a field of the struct data points to and returns its old value.
func replace(data any, edit SetField) (old api.Value, err error) {
	fields, err := value.Fields(data)
	if err != nil {
		return old, err
	}
	old = find(fields, edit.Field)
	return old, value.SetField(data, edit.Field, edit.Over(old))
}

// find returns the value of a field, or one without a kind.
func find(fields []api.Field, name api.FieldName) api.Value {
	if i := indexOf(fields, name); i >= 0 {
		return fields[i].Value
	}
	return api.Value{}
}

// indexOf returns where a field is, or -1.
func indexOf(fields []api.Field, name api.FieldName) int {
	return slices.IndexFunc(fields, func(f api.Field) bool { return f.Name == name })
}

// setField returns fields with one of them changed, added or, for a value
// without a kind, removed. It leaves the slice it is given alone, because that
// may be shared.
func setField(fields []api.Field, name api.FieldName, v api.Value) []api.Field {
	fields = slices.Clone(fields)
	i := indexOf(fields, name)
	switch {
	case i >= 0 && v.Kind == 0:
		return slices.Delete(fields, i, i+1)
	case i >= 0:
		fields[i].Value = v
	case v.Kind != 0:
		fields = append(fields, api.Field{Name: name, Value: v})
	}
	return fields
}
