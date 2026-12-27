package scene

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// encodeTOML writes a document in a fixed order, so that saving an unchanged
// scene changes nothing. It is written by hand because the TOML library cannot
// put small structs on one line.
func encodeTOML(doc Document) []byte {
	var w tomlWriter
	w.field("format", tomlInt(int64(doc.Format)))
	w.fields(doc.Unknown)
	for _, e := range doc.Entities {
		w.header("entity")
		w.field("id", tomlString(e.ID))
		w.field("name", tomlString(e.Name))
		if e.Parent != "" {
			w.field("parent", tomlString(e.Parent))
		}
		w.field("position", tomlVec2(e.Transform.Position))
		if e.Transform.Rotation != 0 {
			w.field("rotation", tomlFloat(e.Transform.Rotation))
		}
		if scale := e.Transform.Scale; scale != NewTransform().Scale {
			w.field("scale", tomlVec2(scale))
		}
		if e.Transform.Layer != 0 {
			w.field("layer", tomlInt(int64(e.Transform.Layer)))
		}
		if e.Transform.Hidden {
			w.field("hidden", "true")
		}
		if e.Transform.Tint != "" {
			w.field("tint", tomlString(e.Transform.Tint))
		}
		if groups := e.Transform.Groups; len(groups) > 0 {
			list := make([]string, len(groups))
			for i, group := range groups {
				list[i] = tomlString(group)
			}
			w.field("groups", "["+strings.Join(list, ", ")+"]")
		}
		w.fields(e.Unknown)
		for _, c := range e.Components {
			w.header("entity.component")
			w.field("type", tomlString(c.Type))
			w.fields(fileNames(c.Fields))
		}
	}
	return w.Bytes()
}

type tomlWriter struct{ bytes.Buffer }

func (w *tomlWriter) header(name string) { fmt.Fprintf(w, "\n[[%s]]\n", name) }

func (w *tomlWriter) field(key, value string) { fmt.Fprintf(w, "%s = %s\n", tomlKey(key), value) }

// fields writes fields in the order given.
func (w *tomlWriter) fields(fields []api.Field) {
	for _, f := range fields {
		if f.Value.Kind != 0 {
			w.field(f.Name, tomlRows(f.Value))
		}
	}
}

// fileNames gives component fields their name in files: Go's Image is image.
func fileNames(fields []api.Field) []api.Field {
	renamed := slices.Clone(fields)
	for i := range renamed {
		renamed[i].Name = lowerFirst(renamed[i].Name)
	}
	return renamed
}

// tomlRows is tomlValue for a whole field: a list of lists, like the rows of a
// map, gets a line for each.
func tomlRows(v api.Value) string {
	if v.Kind != api.KindList || len(v.List) == 0 || v.List[0].Kind != api.KindList {
		return tomlValue(v)
	}
	var b strings.Builder
	b.WriteString("[\n")
	for _, item := range v.List {
		b.WriteString("  " + tomlValue(item) + ",\n")
	}
	return b.String() + "]"
}

func tomlValue(v api.Value) string {
	switch v.Kind {
	case api.KindBool:
		return strconv.FormatBool(v.Bool)
	case api.KindInt:
		return tomlInt(v.Int)
	case api.KindFloat:
		return tomlFloat(v.Float)
	case api.KindString:
		return tomlString(v.String)
	case api.KindList:
		var items []string
		for _, item := range v.List {
			items = append(items, tomlValue(item))
		}
		return "[" + strings.Join(items, ", ") + "]"
	case api.KindStruct:
		return tomlStruct(v.Fields)
	}
	panic(fmt.Sprintf("scene: value of unknown kind %d", v.Kind))
}

// tomlStruct writes fields sorted by name, because reading TOML loses their
// order.
func tomlStruct(fields []api.Field) string {
	fields = slices.SortedFunc(slices.Values(fields), func(a, b api.Field) int { return strings.Compare(a.Name, b.Name) })
	var items []string
	for _, f := range fields {
		if f.Value.Kind != 0 {
			items = append(items, tomlKey(f.Name)+" = "+tomlValue(f.Value))
		}
	}
	if len(items) == 0 {
		return "{}"
	}
	return "{ " + strings.Join(items, ", ") + " }"
}

func tomlVec2(v api.Vec2) string { return "[" + tomlFloat(v.X) + ", " + tomlFloat(v.Y) + "]" }

func tomlInt(i int64) string { return strconv.FormatInt(i, 10) }

func tomlFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	s := strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(s, ".e") {
		s += ".0" // without it, TOML reads an int
	}
	return s
}

func tomlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < ' ' || r == 0x7f:
			fmt.Fprintf(&b, `\u%04X`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func tomlKey(key string) string {
	plain := key != "" && strings.IndexFunc(key, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-')
	}) < 0
	if plain {
		return key
	}
	return tomlString(key)
}
