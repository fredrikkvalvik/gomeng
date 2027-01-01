package data

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Lack is a reference that is empty although its field is not optional, or that points to
// something that is not there.
type Lack struct {
	To   Target   // without a name if it is empty
	Path []string // to the field, as in a Problem
}

// Text says what is wrong.
func (l Lack) Text() string {
	switch {
	case l.To.Name == "":
		return "it is empty"
	case l.To.Kind.What == api.RefEntity:
		return "the entity is not there"
	}
	text := fmt.Sprintf("there is no %s %q", l.To.Kind.Title(), l.To.Name)
	if kind, owner, ok := l.To.Kind.Owner(l.To.Name); ok && owner == l.To.Name { // from an older file
		first := "the path of its model and a colon"
		if kind.What == api.RefData {
			first = "the key of its entry of " + kind.Table + " and a slash"
		}
		text += ": write " + first + " in front"
	}
	return text
}

// Lacks returns what the references in the fields of an entry, a script or a component lack.
// fresh is what counts where fields says nothing, and has says if something is there.
func Lacks(types api.Types, known []api.FieldShape, fields, fresh []api.Field, has func(Target) bool) (all []Lack) {
	var look func(s Spot, path []string)
	look = func(s Spot, path []string) {
		now := s.Now()
		switch {
		case s.Shape.Numbers() > 0:
		case s.Shape.Kind == api.KindList:
			for i := range now.List {
				item, _ := s.step(types, strconv.Itoa(i))
				look(item, append(slices.Clone(path), itemName(i)))
			}
		case s.Shape.Kind == api.KindStruct:
			for _, f := range s.Fields(types) {
				inner, _ := s.step(types, string(f.Name))
				look(inner, append(slices.Clone(path), string(f.Name)))
			}
		case s.Shape.Refers != (api.RefKind{}) && now.Kind == s.Shape.Kind: // Check has those of another one
			to := Target{Kind: s.Shape.Refers, Name: now.String}
			if to.Name == "" && !s.Optional || to.Name != "" && !has(to) {
				all = append(all, Lack{to, path})
			}
		}
	}
	look(SpotOf(known, fields, fresh), nil)
	return all
}

// LacksIn is Lacks for all entries of some tables, but without references to entries that are
// gone. Those do not fit the types, so Check has them.
func LacksIn(types api.Types, tables []api.DataTable, has func(Target) bool) (problems []Problem) {
	for _, table := range tables {
		at := slices.IndexFunc(types.Data, func(t api.DataType) bool { return t.Name == table.Name })
		if at < 0 {
			continue
		}
		typ := types.Data[at]
		for _, e := range table.Entries {
			for _, lack := range Lacks(types, types.Structs[typ.Struct].Fields, e.Fields, typ.Fresh, has) {
				if lack.To.Kind.What != api.RefData || lack.To.Name == "" {
					problems = append(problems, Problem{Table: table.Name, Key: e.Key, Path: lack.Path, Text: lack.Text()})
				}
			}
		}
	}
	return problems
}

// Has returns what says if something is there that a reference points to. hasFile says so for
// a file, and for what is inside one. An entity is up to its scene.
func Has(tables []api.DataTable, hasFile func(Target) bool) func(Target) bool {
	return func(to Target) bool {
		if to.Kind.What == api.RefData {
			return hasEntry(tables, to.Kind.Table, to.Name)
		}
		if kind, owner, ok := to.Kind.Owner(to.Name); ok && kind.What == api.RefData {
			e, ok := entryIn(tables, kind.Table, owner)
			return ok && slices.Contains(Inside(kind.Table, e), to)
		}
		return hasFile(to)
	}
}

func hasEntry(tables []api.DataTable, table, key string) bool {
	_, ok := entryIn(tables, table, key)
	return ok
}

func entryIn(tables []api.DataTable, table, key string) (api.DataEntry, bool) {
	for _, t := range tables {
		if t.Name != table {
			continue
		}
		if at := slices.IndexFunc(t.Entries, func(e api.DataEntry) bool { return e.Key == key }); at >= 0 {
			return t.Entries[at], true
		}
	}
	return api.DataEntry{}, false
}
