package data

import (
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// UsesOf returns where fields refer to an entry, at any depth: a path for each
// place, as in a Problem. known describes the fields; what it does not have is left
// out.
func UsesOf(types api.Types, known []api.FieldShape, fields []api.Field, table, key string) (paths [][]string) {
	var look func(path []string, shape api.Shape, v api.Value)
	inside := func(path []string, known []api.FieldShape, fields []api.Field) {
		for _, f := range fields {
			if at := slices.IndexFunc(known, func(s api.FieldShape) bool { return s.Name == f.Name }); at >= 0 {
				look(append(slices.Clone(path), f.Name), known[at].Shape, f.Value)
			}
		}
	}
	look = func(path []string, shape api.Shape, v api.Value) {
		switch {
		case v.Kind != shape.Kind || shape.Vec2:
		case shape.Kind == api.KindList:
			for i, item := range v.List {
				look(append(slices.Clone(path), itemName(i)), *shape.Item, item)
			}
		case shape.Kind == api.KindStruct:
			inside(path, types.Structs[shape.Struct].Fields, v.Fields)
		case shape.RefersTo == table && v.String == key:
			paths = append(paths, path)
		}
	}
	inside(nil, known, fields)
	return paths
}

// itemName is what an item of a list is called in a path.
func itemName(i int) string { return fmt.Sprintf("item %d", i+1) }
