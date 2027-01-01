package toml

import (
	"bytes"
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Writer writes a file by hand, because the TOML library cannot put small structs
// on one line.
type Writer struct{ bytes.Buffer }

// Header begins a table that is written as [[name]].
func (w *Writer) Header(name string) { fmt.Fprintf(w, "\n[[%s]]\n", name) }

// Field writes a value that is text already, from Int, String and so on.
func (w *Writer) Field(key, value string) { fmt.Fprintf(w, "%s = %s\n", keyText(key), value) }

// Fields writes fields in the order given.
func (w *Writer) Fields(fields []api.Field) {
	for _, f := range fields {
		if f.Value.Kind != 0 {
			w.Field(string(f.Name), rows(f.Value))
		}
	}
}

// FileNames gives component fields their name in files: Go's Image is image.
func FileNames(fields []api.Field) []api.Field {
	renamed := slices.Clone(fields)
	for i := range renamed {
		renamed[i].Name = LowerFirst(renamed[i].Name)
	}
	return renamed
}

// rows is valueText for a whole field: a list of lists or of structs, like the
// rows of a map or the points of a curve, gets a line for each. So does one that is
// directly in a struct, such as the fields of a script.
func rows(v api.Value) string {
	if v.Kind == api.KindStruct {
		return structText(v.Fields, rows)
	}
	if v.Kind != api.KindList || len(v.List) == 0 || v.List[0].Kind != api.KindList && v.List[0].Kind != api.KindStruct {
		return valueText(v)
	}
	var b strings.Builder
	b.WriteString("[\n")
	for _, item := range v.List {
		b.WriteString("  " + valueText(item) + ",\n")
	}
	return b.String() + "]"
}

func valueText(v api.Value) string {
	switch v.Kind {
	case api.KindBool:
		return strconv.FormatBool(v.Bool)
	case api.KindInt:
		return Int(v.Int)
	case api.KindFloat:
		return Float(v.Float)
	case api.KindString:
		return String(v.String)
	case api.KindEntity:
		return "{ " + entityKey + " = " + String(v.String) + " }"
	case api.KindList:
		var items []string
		for _, item := range v.List {
			items = append(items, valueText(item))
		}
		return "[" + strings.Join(items, ", ") + "]"
	case api.KindStruct:
		return structText(v.Fields, valueText)
	}
	panic(fmt.Sprintf("toml: value of unknown kind %d", v.Kind))
}

// structText writes fields sorted by name, because reading TOML loses their
// order. The kind of a block comes first. text writes the values.
func structText(fields []api.Field, text func(api.Value) string) string {
	fields = slices.SortedFunc(slices.Values(fields), func(a, b api.Field) int {
		if kind := LowerFirst(api.BlockKindField); a.Name != b.Name && (a.Name == kind || b.Name == kind) {
			if a.Name == kind {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.Name, b.Name)
	})
	var items []string
	for _, f := range fields {
		if f.Value.Kind != 0 {
			items = append(items, keyText(string(f.Name))+" = "+text(f.Value))
		}
	}
	if len(items) == 0 {
		return "{}"
	}
	return "{ " + strings.Join(items, ", ") + " }"
}

// Vec2 is how a Vec2 is written.
func Vec2(v api.Vec2) string { return "[" + Float(v.X) + ", " + Float(v.Y) + "]" }

// Int is how a whole number is written.
func Int(i int64) string { return strconv.FormatInt(i, 10) }

// Float is how a number is written.
func Float(f float64) string {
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

// String is how text is written.
func String(s string) string {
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

func keyText(key string) string {
	plain := key != "" && strings.IndexFunc(key, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-')
	}) < 0
	if plain {
		return key
	}
	return String(key)
}
