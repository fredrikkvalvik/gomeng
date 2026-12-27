package data

import (
	"fmt"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Problem is something in an entry that does not fit its type.
type Problem struct {
	Table string
	Key   string   // empty if it is about the whole table
	Path  []string // to the value: the field, and what is inside it
	Text  string
}

func (p Problem) String() string {
	name := p.Table
	if p.Key != "" {
		name += " " + p.Key
	}
	return strings.Join(append([]string{name}, p.Path...), ", ") + ": " + p.Text
}

// Check says what in the tables does not fit the types. A game leaves that out,
// but it stays in the files.
func Check(types api.Types, tables []api.DataTable) (problems []Problem) {
	c := checker{types: types, tables: tables}
	for _, table := range tables {
		c.table, c.key = table.Name, ""
		at := slices.IndexFunc(types.Data, func(t api.DataType) bool { return t.Name == table.Name })
		if at < 0 {
			c.fail(nil, "the game has no type of data with that name")
			continue
		}
		for _, e := range table.Entries {
			c.key = e.Key
			c.fields(nil, types.Data[at].Struct, e.Fields)
		}
	}
	return c.problems
}

type checker struct {
	types    api.Types
	tables   []api.DataTable
	problems []Problem

	table, key string // of the entry that is being checked
}

func (c *checker) fail(path []string, problem string, args ...any) {
	c.problems = append(c.problems, Problem{Table: c.table, Key: c.key, Path: path, Text: fmt.Sprintf(problem, args...)})
}

func (c *checker) fields(path []string, structs int, fields []api.Field) {
	known := c.types.Structs[structs].Fields
	for _, f := range fields {
		at := slices.IndexFunc(known, func(s api.FieldShape) bool { return s.Name == f.Name })
		if at < 0 {
			c.fail(path, "there is no field %s", f.Name)
			continue
		}
		c.value(append(slices.Clone(path), f.Name), known[at].Shape, f.Value)
	}
}

func (c *checker) value(path []string, shape api.Shape, v api.Value) {
	fits := v.Kind == shape.Kind || v.Kind == api.KindInt && shape.Kind == api.KindFloat
	if shape.Vec2 {
		fits = len(v.List) == 2
		for _, n := range v.List {
			fits = fits && (n.Kind == api.KindFloat || n.Kind == api.KindInt)
		}
		if !fits {
			c.fail(path, "it must be two numbers")
		}
		return
	}
	switch {
	case !fits:
		c.fail(path, "it must be %s, not %s", nameOf(shape.Kind), nameOf(v.Kind))
	case shape.Kind == api.KindList:
		for i, item := range v.List {
			c.value(append(slices.Clone(path), fmt.Sprintf("item %d", i+1)), *shape.Item, item)
		}
	case shape.Kind == api.KindStruct:
		c.fields(path, shape.Struct, v.Fields)
	case shape.RefersTo != "" && v.String != "" && !c.has(shape.RefersTo, v.String):
		c.fail(path, "there is no %q in %s", v.String, shape.RefersTo)
	case len(shape.Choices) > 0 && v.String != "" && !slices.Contains(shape.Choices, v.String):
		c.fail(path, "it must be one of %s, not %q", strings.Join(shape.Choices, ", "), v.String)
	}
}

func (c *checker) has(table, key string) bool {
	return slices.ContainsFunc(c.tables, func(t api.DataTable) bool {
		return t.Name == table && slices.ContainsFunc(t.Entries, func(e api.DataEntry) bool { return e.Key == key })
	})
}

func nameOf(kind api.Kind) string {
	switch kind {
	case api.KindBool:
		return "true or false"
	case api.KindInt:
		return "a whole number"
	case api.KindFloat:
		return "a number"
	case api.KindString:
		return "text"
	case api.KindList:
		return "a list"
	case api.KindStruct:
		return "a group of fields"
	}
	return "nothing"
}
