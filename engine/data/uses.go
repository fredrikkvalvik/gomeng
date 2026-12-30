package data

import (
	"slices"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Reference is a place that refers to an entry.
type Reference struct {
	Table, Key string   // of the entry
	Path       []string // to the place, as in a Problem
}

// References returns everything that fields refer to, at any depth. known describes
// the fields; what it does not have is left out.
func References(types api.Types, known []api.FieldShape, fields []api.Field) (all []Reference) {
	walk(types, nil, known, fields, func(path []string, shape api.Shape, key string) string {
		if shape.RefersTo != "" && key != "" {
			all = append(all, Reference{Table: shape.RefersTo, Key: key, Path: path})
		}
		return key
	})
	return all
}

// FileReferences returns the paths to everything in fields that names a file, at any depth.
// kind is that of the file, such as FileScene.
func FileReferences(types api.Types, known []api.FieldShape, fields []api.Field, kind, name string) (paths [][]string) {
	walk(types, nil, known, fields, func(path []string, shape api.Shape, named string) string {
		if shape.File == kind && named == name {
			paths = append(paths, path)
		}
		return named
	})
	return paths
}

// Redirect makes everything in fields that refers to some entries of a table refer to
// others: keys has the new key for each old one. It returns only the fields that this
// changes, with their whole new values.
func Redirect(types api.Types, known []api.FieldShape, fields []api.Field, table string, keys map[string]string) (changed []api.Field) {
	for _, f := range fields {
		hit := false
		edited := walk(types, nil, known, []api.Field{f}, func(_ []string, shape api.Shape, key string) string {
			to, ok := keys[key]
			if shape.RefersTo != table || !ok {
				return key
			}
			hit = true
			return to
		})
		if hit {
			changed = append(changed, edited...)
		}
	}
	return changed
}

// walk calls see for each text in fields that names an entry or a file, and returns a copy of them with what
// see returns in its place.
func walk(types api.Types, path []string, known []api.FieldShape, fields []api.Field, see func(path []string, shape api.Shape, name string) string) []api.Field {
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
		case shape.RefersTo != "" || shape.File != "":
			v.String = see(path, shape, v.String)
		}
		return v
	}
	fields = slices.Clone(fields)
	for i, f := range fields {
		if at := slices.IndexFunc(known, func(s api.FieldShape) bool { return s.Name == f.Name }); at >= 0 {
			fields[i].Value = look(append(slices.Clone(path), f.Name), known[at].Shape, f.Value)
		}
	}
	return fields
}

// ItemPrefix is what the names of items begin with. Those of fields have no spaces.
const ItemPrefix = "item "

// itemName is what an item of a list is called in a path.
func itemName(i int) string { return ItemPrefix + strconv.Itoa(i+1) }
