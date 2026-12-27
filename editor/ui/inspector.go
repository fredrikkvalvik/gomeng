package ui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// rowKind decides which controls a row has.
type rowKind int

const (
	headerRow rowKind = iota
	readOnlyRow
	boolRow
	intRow
	floatRow
	stringRow
	vectorRow
	wordsRow   // a list of words, written with commas
	paletteRow // the tiles of a Tilemap
	addRow     // the menu for a new component
)

// row is a line in the inspector. It holds no values: those are in the field
// with the same key, so that rows only change when the entity's shape does.
type row struct {
	key   string
	kind  rowKind
	label string

	// For a header, and the last two for a palette.
	folded    bool // the rows below it are left out
	readOnly  bool
	entity    string
	component int // its index, or scene.TransformIndex
}

func kindOf(v api.Value) rowKind {
	switch v.Kind {
	case api.KindBool:
		return boolRow
	case api.KindInt:
		return intRow
	case api.KindFloat:
		return floatRow
	case api.KindString:
		return stringRow
	case api.KindList:
		// This is how a Vec2 looks as a Value.
		if len(v.List) == 2 && v.List[0].Kind == api.KindFloat && v.List[1].Kind == api.KindFloat {
			return vectorRow
		}
		isWord := func(v api.Value) bool { return v.Kind == api.KindString }
		if len(v.List) > 0 && !slices.ContainsFunc(v.List, func(v api.Value) bool { return !isWord(v) }) {
			return wordsRow
		}
	}
	return readOnlyRow
}

func transformFields(t scene.Transform) []api.Field {
	fields, _ := value.Fields(&t) // a Transform always converts
	return fields
}

// field is the value behind one row.
type field struct {
	model  *model
	name   string
	kind   rowKind
	change func(api.Value) scene.Edit // the edit that gives it a value
	inputs []*input
	on     *fluidui.Property[bool]

	mu    sync.Mutex
	value api.Value // the newest from the session
}

// input is one text on screen. The mutex of its field guards it.
type input struct {
	text    *fluidui.Property[string]
	editing bool   // the user is in it, so new values wait
	before  string // the text as of the last commit
}

func newField(m *model, name string, kind rowKind, change func(api.Value) scene.Edit) *field {
	f := &field{model: m, name: name, kind: kind, change: change, on: fluidui.NewProperty(false)}
	count := 1
	if kind == vectorRow {
		count = 2
	}
	for range count {
		f.inputs = append(f.inputs, &input{text: fluidui.NewProperty("")})
	}
	return f
}

// show takes over a new value. A text the user is editing stays as it is.
func (f *field) show(v api.Value) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.value = v
	f.on.Set(v.Bool)
	for i, in := range f.inputs {
		if !in.editing {
			in.text.Set(f.textOf(i))
		}
	}
}

func (f *field) textOf(i int) string {
	if f.kind == vectorRow {
		return format(f.value.List[i])
	}
	if f.kind == wordsRow {
		return strings.Trim(format(f.value), "[]")
	}
	return format(f.value)
}

// begin is called when the user enters input i.
func (f *field) begin(i int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inputs[i].editing = true
	f.inputs[i].before = f.inputs[i].text.Get()
}

// end is called when the user has left input i. It shows the live value again.
func (f *field) end(i int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inputs[i].editing = false
	f.inputs[i].text.Set(f.textOf(i))
}

// cancel takes back what the user typed in input i.
func (f *field) cancel(i int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inputs[i].text.Set(f.inputs[i].before)
}

func (f *field) isNumber() bool {
	return f.kind == intRow || f.kind == floatRow || f.kind == vectorRow
}

// stepped returns the number in input i plus step. It reports false if there
// is no number.
func (f *field) stepped(i int, step float64) (text string, ok bool) {
	if !f.isNumber() {
		return "", false
	}
	kind := api.KindFloat
	if f.kind == intRow {
		kind = api.KindInt
	}
	v, err := f.parse(kind, f.inputs[i].text.Get())
	if err != nil {
		return "", false
	}
	v.Int += int64(step)
	v.Float += step
	return format(v), true
}

// commitText makes the edit the user typed in input i, if there is one.
func (f *field) commitText(i int) {
	in := f.inputs[i]
	text := in.text.Get()
	f.mu.Lock()
	unchanged := text == in.before
	in.before = text
	v, err := f.withText(i, text)
	f.mu.Unlock()
	if unchanged {
		return // the text may be rounded, so it must not replace the value
	}
	if err != nil {
		f.model.report(err)
		return
	}
	f.commit(v)
}

func (f *field) commitBool(on bool) { f.commit(api.Value{Kind: api.KindBool, Bool: on}) }

func (f *field) commit(v api.Value) {
	_ = f.model.edit(f.change(v)) // edit shows the error
}

// withText returns the field's value with the text of input i in it.
func (f *field) withText(i int, text string) (api.Value, error) {
	if f.kind == vectorRow {
		number, err := f.parse(api.KindFloat, text)
		if err != nil {
			return api.Value{}, err
		}
		list := append([]api.Value(nil), f.value.List...)
		list[i] = number
		return api.Value{Kind: api.KindList, List: list}, nil
	}
	if f.kind == wordsRow {
		list := api.Value{Kind: api.KindList}
		for word := range strings.SplitSeq(text, ",") {
			if word = strings.TrimSpace(word); word != "" {
				list.List = append(list.List, api.Value{Kind: api.KindString, String: word})
			}
		}
		return list, nil
	}
	return f.parse(f.value.Kind, text)
}

func (f *field) parse(kind api.Kind, text string) (api.Value, error) {
	v := api.Value{Kind: kind}
	var err error
	switch kind {
	case api.KindInt:
		if v.Int, err = strconv.ParseInt(strings.TrimSpace(text), 10, 64); err != nil {
			return v, fmt.Errorf("%s must be a whole number, not %q", f.name, text)
		}
	case api.KindFloat:
		v.Float, err = strconv.ParseFloat(strings.TrimSpace(text), 64)
		if err != nil || math.IsNaN(v.Float) || math.IsInf(v.Float, 0) {
			return v, fmt.Errorf("%s must be a number, not %q", f.name, text)
		}
	default:
		v.String = text
	}
	return v, nil
}

// format writes a value the way the inspector shows it.
func format(v api.Value) string {
	switch v.Kind {
	case api.KindBool:
		return strconv.FormatBool(v.Bool)
	case api.KindInt:
		return strconv.FormatInt(v.Int, 10)
	case api.KindFloat:
		return formatFloat(v.Float)
	case api.KindString:
		return v.String
	case api.KindList:
		parts := make([]string, len(v.List))
		for i, item := range v.List {
			parts[i] = format(item)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case api.KindStruct:
		parts := make([]string, len(v.Fields))
		for i, f := range v.Fields {
			parts[i] = f.Name + ": " + format(f.Value)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return ""
}

// formatFloat rounds to three decimals, or to four digits for small numbers,
// so that moving values can be read.
func formatFloat(f float64) string {
	if math.Abs(f) >= 1 {
		f = math.Round(f*1000) / 1000
	} else if rounded, err := strconv.ParseFloat(strconv.FormatFloat(f, 'g', 4, 64), 64); err == nil {
		f = rounded
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}
