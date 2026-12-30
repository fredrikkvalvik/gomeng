package data

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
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
func Check(types api.Types, tables []api.DataTable) []Problem {
	c := checker{types: types, tables: tables}
	c.check()
	return c.problems
}

func (c *checker) check() {
	for _, table := range c.tables {
		c.table, c.key = table.Name, ""
		at := slices.IndexFunc(c.types.Data, func(t api.DataType) bool { return t.Name == table.Name })
		if at < 0 {
			c.fail(nil, "the game has no type of data with that name")
			continue
		}
		for _, e := range table.Entries {
			c.key = e.Key
			c.fields(nil, c.types.Structs[c.types.Data[at].Struct].Fields, e.Fields)
		}
	}
}

// MissingFiles says which files the tables name that are not there. That is no mistake in
// the data, because one can name a file before making it. has says if there is a file, by
// its kind, such as api.RefImage, and by what a field has for it.
func MissingFiles(types api.Types, tables []api.DataTable, has func(kind, name string) bool) []Problem {
	c := checker{types: types, tables: tables, hasFile: has}
	c.check()
	return c.missing
}

type checker struct {
	types    api.Types
	tables   []api.DataTable
	problems []Problem

	hasFile func(kind, name string) bool // can be nil
	missing []Problem

	table, key string // of the entry that is being checked
}

func (c *checker) fail(path []string, problem string, args ...any) {
	c.problems = append(c.problems, Problem{Table: c.table, Key: c.key, Path: path, Text: fmt.Sprintf(problem, args...)})
}

func (c *checker) fields(path []string, known []api.FieldShape, fields []api.Field) {
	for _, f := range fields {
		at := slices.IndexFunc(known, func(s api.FieldShape) bool { return s.Name == f.Name })
		if at < 0 {
			c.fail(path, "there is no field %s", f.Name)
			continue
		}
		path := append(slices.Clone(path), f.Name)
		before := len(c.problems)
		c.value(path, known[at].Shape, f.Value)
		if len(c.problems) > before {
			continue
		}
		if limits := known[at].Limits; limits != nil {
			if number := numberOf(f.Value); !limits.Allows(number) {
				c.fail(path, "it must be %v, not %v", limits, number)
			}
		}
		if c.table == api.SettingsTable && f.Name == "ID" && f.Value.String != "" {
			if err := CheckName(f.Value.String); err != nil {
				c.fail(path, "%v", err)
			}
		}
	}
}

func numberOf(v api.Value) float64 {
	if v.Kind == api.KindInt {
		return float64(v.Int)
	}
	return v.Float
}

func (c *checker) value(path []string, shape api.Shape, v api.Value) {
	fits := v.Kind == shape.Kind || v.Kind == api.KindInt && shape.Kind == api.KindFloat
	if count := shape.Numbers(); count > 0 {
		fits = len(v.List) == count
		for _, n := range v.List {
			fits = fits && (n.Kind == api.KindFloat || n.Kind == api.KindInt)
		}
		if !fits {
			c.fail(path, "it must be %s numbers", map[int]string{2: "two", 3: "three"}[count])
		}
		return
	}
	switch {
	case !fits:
		c.fail(path, "it must be %s, not %s", nameOf(shape.Kind), nameOf(v.Kind))
	case shape.Kind == api.KindInt:
		if least, most := WholeLimits(shape); v.Int < least || v.Int > most {
			c.fail(path, "it must be from %d to %d", least, most)
		}
	case shape.Kind == api.KindFloat:
		if shape.Bits == 32 && math.Abs(v.Float) > math.MaxFloat32 && !math.IsInf(v.Float, 0) {
			c.fail(path, "it is too large")
		}
	case shape.Kind == api.KindList:
		for i, item := range v.List {
			c.value(append(slices.Clone(path), itemName(i)), *shape.Item, item)
		}
		if shape.Curve {
			c.curve(path, v)
		}
	case shape.Block > 0:
		kind, ok := BlockKind(c.types, shape, v)
		if !ok {
			c.fail(path, "%s", c.noKind(shape, value.KindOf(v)))
			return
		}
		c.fields(path, c.types.Structs[kind.Struct].Fields, withoutKind(v.Fields))
	case shape.Kind == api.KindStruct:
		c.fields(path, c.types.Structs[shape.Struct].Fields, v.Fields)
	case shape.Refers.What == api.RefData && v.String != "" && !c.has(shape.Refers.Table, v.String):
		c.fail(path, "there is no %q in %s", v.String, shape.Refers.Table)
	case shape.Refers.IsFile() && v.String != "" && c.hasFile != nil && !c.hasFile(shape.Refers.What, v.String):
		c.missing = append(c.missing, Problem{Table: c.table, Key: c.key, Path: path, Text: fmt.Sprintf("there is no %s %q", shape.Refers.What, v.String)})
	case len(shape.Choices) > 0 && v.String != "" && !slices.Contains(shape.Choices, v.String):
		const many = 20 // are too long for a message
		if len(shape.Choices) > many {
			c.fail(path, "%q is none of the choices, such as %s", v.String, strings.Join(shape.Choices[:3], ", "))
			return
		}
		c.fail(path, "it must be one of %s, not %q", strings.Join(shape.Choices, ", "), v.String)
	}
}

func (c *checker) curve(path []string, v api.Value) {
	var curve api.Curve
	if value.Into(v, &curve) != nil {
		return // the points themselves have a problem
	}
	if problem := curve.Problem(); problem != "" {
		c.fail(path, "%s", problem)
	}
}

// WholeLimits returns the least and the most that a KindInt can be. The most of an unsigned
// one of 64 bits is what a Value can hold.
func WholeLimits(shape api.Shape) (least, most int64) {
	bits := cmp.Or(shape.Bits, 64)
	if !shape.Unsigned {
		return math.MinInt64 >> (64 - bits), math.MaxInt64 >> (64 - bits)
	}
	return 0, math.MaxInt64 >> max(0, 63-bits)
}

func (c *checker) noKind(shape api.Shape, name string) string {
	var names []string
	for _, k := range c.types.Blocks[shape.Block-1].Kinds {
		names = append(names, k.Name)
	}
	fitting := "no kind of block fits here"
	if len(names) > 0 {
		fitting = "it can be " + strings.Join(names, ", ")
	}
	if name == "" {
		return "a block needs a kind: " + fitting
	}
	return fmt.Sprintf("there is no kind %q for this: %s", name, fitting)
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
	case api.KindEntity:
		return "an entity"
	}
	return "nothing"
}
