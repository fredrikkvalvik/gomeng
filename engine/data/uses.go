package data

import (
	"slices"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Target is something that a field can refer to: a file, an entry of data and so on.
type Target struct {
	Kind api.RefKind
	Name string // as files have it
	In   string // for an entity: the scene or template that it is in, which References does not know
}

// IsIn says if a target is another one, or inside it, as an animation is in its sheet.
func (t Target) IsIn(whole Target) bool {
	kind, owner, ok := t.Kind.Owner(t.Name)
	return t == whole || ok && kind == whole.Kind && owner == whole.Name
}

// Inside returns what is in an entry that fields can refer to: the animations of a sheet.
func Inside(table string, e api.DataEntry) (all []Target) {
	if table != api.SheetTable {
		return nil
	}
	var sheet api.Sheet
	_ = value.Fill(&sheet, e.Fields) // Check says what does not fit
	for _, a := range sheet.Animations {
		if a.Name != "" {
			ref := api.AnimationOf(api.RefTo[api.SheetRef](e.Key), a.Name)
			all = append(all, Target{Kind: ref.RefersTo(), Name: ref.String()})
		}
	}
	return all
}

// Reference is a place that refers to something.
type Reference struct {
	To   Target
	Path []string // to the place, as in a Problem
}

// References returns everything that fields refer to, at any depth. known describes
// the fields; what it does not have is left out.
func References(types api.Types, known []api.FieldShape, fields []api.Field) (all []Reference) {
	walk(types, nil, known, fields, func(path []string, kind api.RefKind, name string) string {
		if name != "" {
			all = append(all, Reference{To: Target{Kind: kind, Name: name}, Path: path})
		}
		return name
	})
	return all
}

// Redirect makes everything in fields that refers to some things of a kind refer to
// others: names has the new name for each old one. What refers to something inside them
// follows. It returns only the fields that this changes, with their whole new values.
func Redirect(types api.Types, known []api.FieldShape, fields []api.Field, kind api.RefKind, names map[string]string) (changed []api.Field) {
	for _, f := range fields {
		hit := false
		edited := walk(types, nil, known, []api.Field{f}, func(_ []string, of api.RefKind, name string) string {
			if to, ok := names[name]; ok && of == kind {
				hit = true
				return to
			}
			if ownerKind, owner, ok := of.Owner(name); ok && ownerKind == kind {
				if to, ok := names[owner]; ok {
					hit = true
					return of.In(to, name)
				}
			}
			return name
		})
		if hit {
			changed = append(changed, edited...)
		}
	}
	return changed
}

// walk calls see for each reference in fields, with the name that it has, and returns a copy
// of them with what see returns in its place.
func walk(types api.Types, path []string, known []api.FieldShape, fields []api.Field, see func(path []string, kind api.RefKind, name string) string) []api.Field {
	var look func(path []string, shape api.Shape, v api.Value) api.Value
	look = func(path []string, shape api.Shape, v api.Value) api.Value {
		switch {
		case v.Kind != shape.Kind || shape.Numbers() > 0:
		case shape.Kind == api.KindList:
			v.List = slices.Clone(v.List)
			for i, item := range v.List {
				v.List[i] = look(append(slices.Clone(path), itemName(i)), *shape.Item, item)
			}
		case shape.Block > 0:
			if kind, ok := BlockKind(types, shape, v); ok {
				v.Fields = walk(types, path, types.Structs[kind.Struct].Fields, v.Fields, see)
			}
		case shape.Kind == api.KindStruct:
			v.Fields = walk(types, path, types.Structs[shape.Struct].Fields, v.Fields, see)
		case shape.Refers != (api.RefKind{}):
			v.String = see(path, shape.Refers, v.String)
		}
		return v
	}
	fields = slices.Clone(fields)
	for i, f := range fields {
		if at := slices.IndexFunc(known, func(s api.FieldShape) bool { return s.Name == f.Name }); at >= 0 {
			fields[i].Value = look(append(slices.Clone(path), string(f.Name)), known[at].Shape, f.Value)
		}
	}
	return fields
}

// ItemPrefix is what the names of items begin with. Those of fields have no spaces.
const ItemPrefix = "item "

// itemName is what an item of a list is called in a path.
func itemName(i int) string { return ItemPrefix + strconv.Itoa(i+1) }
