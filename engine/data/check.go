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
	Table api.TableName
	Key   api.EntryKey  // empty if it is about the whole table
	Path  api.FieldPath // to the value in the entry
	Text  string
}

func (p Problem) String() string {
	name := string(p.Table)
	if p.Key.IsSet() {
		name += " " + string(p.Key)
	}
	if len(p.Path) > 0 {
		name += ", " + p.Path.String()
	}
	return name + ": " + p.Text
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
		c.at = api.DataID{Table: table.Name}
		at := slices.IndexFunc(c.types.Data, func(t api.DataType) bool { return t.Name == table.Name })
		if at < 0 {
			c.fail(nil, "the game has no type of data with that name")
			continue
		}
		for _, e := range table.Entries {
			c.at.Key = e.Key
			c.fields(nil, c.types.Structs[c.types.Data[at].Struct].Fields, e.Fields)
		}
	}
}

type checker struct {
	types    api.Types
	tables   []api.DataTable
	problems []Problem

	at api.DataID // the entry that is being checked
}

func (c *checker) fail(path api.FieldPath, problem string, args ...any) {
	c.problems = append(c.problems, Problem{Table: c.at.Table, Key: c.at.Key, Path: path, Text: fmt.Sprintf(problem, args...)})
}

func (c *checker) fields(path api.FieldPath, known []api.FieldShape, fields []api.Field) {
	const playerFolder api.FieldName = "PlayerFolder" // of the settings
	for _, f := range fields {
		at := slices.IndexFunc(known, func(s api.FieldShape) bool { return s.Name == f.Name })
		if at < 0 {
			c.fail(path, "there is no field %s", f.Name)
			continue
		}
		path := path.Into(f.Name)
		before := len(c.problems)
		c.value(path, known[at].Shape, f.Value)
		if len(c.problems) > before {
			continue
		}
		if limits := known[at].Limits; limits != nil {
			for _, number := range value.Numbers(f.Value) {
				if !limits.Allows(number) {
					c.fail(path, "it must be %v, not %v", limits, number)
					break
				}
			}
		}
		if c.at.Table == api.SettingsTable && f.Name == playerFolder && f.Value.String != "" {
			if err := CheckName(f.Value.String); err != nil {
				c.fail(path, "%v", err)
			}
		}
	}
}

func (c *checker) value(path api.FieldPath, shape api.Shape, v api.Value) {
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
			c.value(path.At(i), *shape.Item, item)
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
	case shape.Refers.What == api.RefData && v.String != "" && !hasEntry(c.tables, shape.Refers.Entry(api.NewRefName(v.String))):
		c.fail(path, "there is no %q in %s", v.String, shape.Refers.Table)
	case shape.Color:
		if err := api.HexColor(v.String).Check(); err != nil {
			c.fail(path, "%v", err)
		}
	case len(shape.Choices) > 0 && v.String != "" && !slices.Contains(shape.Choices, v.String):
		const many = 20 // are too long for a message
		if len(shape.Choices) > many {
			c.fail(path, "%q is none of the choices, such as %s", v.String, strings.Join(shape.Choices[:3], ", "))
			return
		}
		c.fail(path, "it must be one of %s, not %q", strings.Join(shape.Choices, ", "), v.String)
	}
}

func (c *checker) curve(path api.FieldPath, v api.Value) {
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
