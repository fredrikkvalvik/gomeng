package script

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Remembering is a Tool or a Preview.
type Remembering interface{ memoryOf() *memory }

// Remember returns something that the editor keeps for the tools, the workbench and the
// preview of a type, such as what a value is tried out on. All of them get the same for the
// same name. It is start until a tool changes it, or the user does in a row from Tool.Field.
// It is not part of the data, and is gone when the window closes. What a preview changes in
// it, nobody else sees.
func Remember[S any](in Remembering, name string, start S) *S {
	v, ok := in.memoryOf().get(name, &start).(*S)
	if !ok {
		panic(fmt.Sprintf("%q is remembered as something else than a %s", name, typeOf[S]()))
	}
	return v
}

// memory is what is remembered for a tool or a preview.
type memory struct {
	kept []api.Field // what the editor has
	all  []*remembered
}

type remembered struct {
	name       string
	v          any // a pointer
	start, was api.Value
}

// get returns the pointer for a name, which is start if this is the first time.
func (m *memory) get(name string, start any) any {
	for _, r := range m.all {
		if r.name == name {
			return r.v
		}
	}
	first, err := valueAt(start)
	if err != nil {
		panic(fmt.Sprintf("%q cannot be remembered: %v", name, err))
	}
	r := &remembered{name: name, v: start, start: first, was: first}
	r.take(m.kept)
	m.all = append(m.all, r)
	return r.v
}

// take gives it the value that the editor has.
func (r *remembered) take(kept []api.Field) {
	for _, k := range kept {
		if string(k.Name) != r.name {
			continue
		}
		if value.Into(k.Value, r.v) != nil {
			_ = value.Into(r.start, r.v) // the code has changed what it is
		}
		r.was, _ = valueAt(r.v) // it had one before
	}
}

// update takes over what the editor has now, for those where that is something else.
func (m *memory) update(kept []api.Field) {
	if reflect.DeepEqual(kept, m.kept) {
		return
	}
	m.kept = kept
	for _, r := range m.all {
		r.take(kept)
	}
}

// changed returns what is not as it was.
func (m *memory) changed() (all []api.Field, err error) {
	for _, r := range m.all {
		now, err := valueAt(r.v)
		if err != nil {
			return nil, fmt.Errorf("remember %q: %w", r.name, err)
		}
		if !reflect.DeepEqual(now, r.was) {
			all = append(all, api.Field{Name: api.NewFieldName(r.name), Value: now})
		}
	}
	return all, nil
}

func valueAt(ptr any) (api.Value, error) {
	return value.Of(reflect.ValueOf(ptr).Elem().Interface())
}

// with returns fields in which others replace those with the same names.
func with(fields, others []api.Field) []api.Field {
	all := append([]api.Field(nil), others...)
	for _, f := range fields {
		known := false
		for _, o := range others {
			known = known || o.Name == f.Name
		}
		if !known {
			all = append(all, f)
		}
	}
	return all
}

func (t *Tool) memoryOf() *memory { return &t.memory }

func (c previewContext) memoryOf() *memory { return &c.of.memory }

// rememberedField shows the row of a field in something remembered. It returns false if the
// pointer is not one into that.
func (t *Tool) rememberedField(field reflect.Value) bool {
	for _, r := range t.memory.all {
		path, ok := api.FieldPath(nil), r.v == field.Interface()
		if !ok {
			path, ok = pathTo(reflect.ValueOf(r.v).Elem(), field)
		}
		if !ok {
			continue
		}
		shapes := value.NewShapes()
		shape, err := shapes.Of(field.Type().Elem())
		if err == nil && len(shapes.Structs) > 0 {
			err = fmt.Errorf("a struct has no row: show its fields")
		}
		if err != nil {
			panic(fmt.Sprintf("the field %q: %v", r.name, err))
		}
		now, err := valueAt(r.v)
		if err != nil {
			panic(err)
		}
		id, label, in, holder := r.name, r.name, "", reflect.ValueOf(r.v).Elem()
		for _, step := range path {
			id, label = id+"."+step.String(), step.String()
			if step.Item > 0 {
				in, holder = "", holder.Index(step.Item-1)
			} else {
				in, holder = value.NameOf(holder.Type()), holder.FieldByName(string(step.Field))
			}
		}
		t.add(id, api.ToolControl{Kind: api.ToolField, Label: label, Path: path, Remembered: r.name, Value: now, Shape: shape, In: in})
		return true
	}
	return false
}
