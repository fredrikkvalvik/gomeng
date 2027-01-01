package ui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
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
	wordsRow  // a list of words, written with commas
	choiceRow // a text from a menu
	referenceRow
	spriteRow  // the picture of a Sprite
	paletteRow // the tiles of a Tilemap
	addRow     // the button for a new component
	itemsRow   // an itemList
	useRow     // a place that uses the entry, to go there
	noteRow    // a text
	blocksRow  // a field with blocks, and the menu to add one
	blockRow   // the kind of a block; its fields follow
	vector3Row
	templateRow // the template that an entity comes from
	curveRow    // a curve, which opens in place
	toolRow     // a tool of the game; if it is open, its controls follow
	toolButtonRow
	toolMenuRow
	toolTextRow
	toolSelectRow
	sectionRow // the header of a section of a tool; its controls follow
	groupRow   // the title of some fields
	problemRow // what is wrong with the open tool
	colorRow
)

// row is a line in the inspector. It holds no values: those are in the field
// with the same key, so that rows only change when the shape of what they show does.
type row struct {
	key      elementID
	kind     rowKind
	label    string
	comment  string                 // what the code says about the field or the component, or about the field that a toolRow is for
	options  []fluidui.SelectOption // for a choiceRow
	refers   api.RefKind            // what a referenceRow refers to
	required bool                   // it is a mistake if that is nothing
	owner    session.Place          // the entry with that referenceRow, if it is one that can be edited
	path     api.FieldPath          // what leads from there to that
	clears   bool                   // the value can be taken away, and then what the field starts with counts
	lines    int                    // how many an itemsRow has, or blocks that a field has
	blocks   blockField             // for a blocksRow and a blockRow
	at       int                    // the place of a blockRow
	inside   bool                   // it belongs to a block
	open     bool                   // for a curveRow: the large picture is there; for a toolRow: its controls are; for a toolSelectRow: it is selected
	of       api.FieldName          // the field that a toolRow is for, if it is for one
	tool     toolName               // which one a toolRow is, or has a toolButtonRow, a toolMenuRow, a toolSelectRow or a sectionRow
	control  api.ControlID          // the button, the menu or the section of that
	selects  api.MarkName           // for a toolSelectRow
	low      float64                // where the slider of a number begins and ends; without one, both are 0
	high     float64
	to       session.Place   // where a useRow leads, or the entry of a header that can open its workbench
	locked   string          // the window that the entry of a header is open in, if that is another one
	template api.TemplateRef // the one that the field can follow, or that a templateRow is about

	// For a header, and the last two for a palette.
	folded    bool           // the rows below it are left out
	readOnly  bool           // the component cannot be removed; for a spriteRow, a referenceRow and a colorRow, nothing else can be chosen
	script    api.ScriptName // the one that the header is for, if it is for one
	entity    api.EntityID
	component int      // its index, or scene.TransformIndex
	overlays  []string // the names of those for the component
}

// numbers says how many a row has next to each other, or 0 if it is no such row.
func (k rowKind) numbers() int {
	switch k {
	case vectorRow:
		return 2
	case vector3Row:
		return 3
	default:
	}
	return 0
}

// kindOfShape says which row a value of a shape gets. The value alone cannot say it:
// speed = 2 is a number with decimals too, and an empty list has no words yet.
func kindOfShape(shape api.Shape) rowKind {
	switch shape.Kind {
	case api.KindBool:
		return boolRow
	case api.KindInt:
		return intRow
	case api.KindFloat:
		return floatRow
	case api.KindString:
		switch {
		case shape.Refers != api.RefKind{}:
			return referenceRow
		case len(shape.Choices) > 0:
			return choiceRow
		case shape.Color:
			return colorRow
		}
		return stringRow
	case api.KindEntity:
		return referenceRow
	case api.KindList:
		switch shape.Numbers() {
		case 2:
			return vectorRow
		case 3:
			return vector3Row
		}
		if shape.Curve {
			return curveRow
		}
		if isWords(shape) {
			return wordsRow
		}
	case api.KindStruct:
		if shape.Sprite {
			return spriteRow
		}
	}
	return readOnlyRow
}

// kindOf is kindOfShape for a value whose shape is not known.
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
		// This is how a Vec2 and a Vec3 look as a Value.
		if !slices.ContainsFunc(v.List, func(v api.Value) bool { return v.Kind != api.KindFloat }) {
			switch len(v.List) {
			case 2:
				return vectorRow
			case 3:
				return vector3Row
			}
		}
		isWord := func(v api.Value) bool { return v.Kind == api.KindString }
		if len(v.List) > 0 && !slices.ContainsFunc(v.List, func(v api.Value) bool { return !isWord(v) }) {
			return wordsRow
		}
	default:
	}
	return readOnlyRow
}

func transformFields(t scene.Transform) []api.Field {
	fields, _ := value.Fields(&t) // a Transform always converts
	return fields
}

// field is the value behind one row.
type field struct {
	model      *workbench
	name       string
	kind       rowKind
	change     func(api.Value) error             // gives it a value, or shows why that is not possible
	changeItem func(v api.Value, item int) error // see rowSpec
	optional   bool                              // it can have no value, as in data
	strict     bool                              // see rowSpec
	gizmo      elementID                         // guarded by the model's mu: its gizmo in the preview, or empty
	inputs     []*input
	on         *fluidui.Property[bool]
	chosen     *fluidui.Property[string]
	missing    *fluidui.Property[bool] // it has no value, so it shows start
	own        *fluidui.Property[bool] // it could follow a template, and does not
	follow     func()                  // makes it do that
	curve      *curveEditor            // for a curveRow

	mu     sync.Mutex
	value  api.Value  // the newest from the session; without a kind if there is none
	start  api.Value  // what counts then
	limits api.Limits // where a drag stops
}

// input is one text on screen. The mutex of its field guards it.
type input struct {
	text    *fluidui.Property[string]
	hint    *fluidui.Property[string] // shows where text is empty
	editing bool                      // the user is in it or drags it, so new values wait
	entered bool                      // the press that comes now gave it the focus; for the UI thread only
	before  string                    // the text as of the last commit
}

func newField(m *workbench, id elementID, name string, kind rowKind, optional bool, change func(api.Value) error) *field {
	f := &field{
		model: m, name: name, kind: kind, optional: optional, change: change,
		on: fluidui.NewProperty(false), chosen: fluidui.NewProperty(""), missing: fluidui.NewProperty(false), own: fluidui.NewProperty(false),
	}
	for range max(kind.numbers(), 1) {
		f.inputs = append(f.inputs, &input{text: fluidui.NewProperty(""), hint: fluidui.NewProperty("")})
	}
	if kind == curveRow {
		f.curve = newCurveEditor(m, id, name, func(c api.Curve) error {
			v, err := value.Of(c)
			if err != nil {
				return err
			}
			return f.change(v)
		})
	}
	return f
}

// show takes over a new value, what counts if there is none, and which numbers fit. A text the user is
// editing stays as it is.
func (f *field) show(v, start api.Value, limits api.Limits) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.value, f.start, f.limits = v, start, limits
	f.missing.Set(v.Kind == 0)
	f.on.Set(f.current().Bool)
	f.chosen.Set(choiceOf(f.current().String))
	if f.curve != nil {
		var curve api.Curve
		_ = value.Into(f.current(), &curve) // what does not fit is marked in the table
		f.curve.show(curve)
	}
	for i, in := range f.inputs {
		in.hint.Set(f.textIn(f.start, i))
		if f.kind == readOnlyRow || f.kind == referenceRow || f.kind == spriteRow {
			in.text.Set(f.textIn(f.current(), i)) // it has no place for a hint
		} else if !in.editing {
			in.text.Set(f.textIn(f.value, i))
		}
	}
}

// current returns the value that counts. Call it with mu held.
func (f *field) current() api.Value { return orStart(f.value, f.start) }

// textIn returns the text of input i for a value, or nothing if that is missing.
func (f *field) textIn(v api.Value, i int) string {
	if f.kind.numbers() == 0 {
		return textOf(f.name, f.kind, v)
	}
	if i >= len(v.List) {
		return ""
	}
	return format(v.List[i])
}

// textOf writes the value of a field. If the kind of row can be edited, parse reads
// that text.
func textOf(name string, kind rowKind, v api.Value) string {
	switch {
	case kind == spriteRow:
		return nameOfSprite(spriteOf(v))
	case kind == curveRow && v.Kind == api.KindList:
		return countOf("Points", len(v.List))
	case kind == wordsRow || v.Kind == api.KindList && len(v.List) > 0 && v.List[0].Kind == api.KindString:
		return strings.TrimSuffix(strings.TrimPrefix(format(v), "["), "]")
	case v.Kind == api.KindList && (len(v.List) == 0 || v.List[0].Kind == api.KindStruct):
		return countOf(name, len(v.List)) // all of it is too long to read
	}
	return format(v)
}

// countOf says how many there are of what a list is named after: "3 levels".
func countOf(list string, count int) string {
	if count == 1 {
		list = oneOf(list)
	}
	return fmt.Sprintf("%d %s", count, strings.ToLower(list))
}

// oneOf returns what one of the things in a list is called: "Level".
func oneOf(list string) string {
	if stem, ok := strings.CutSuffix(list, "ies"); ok {
		return stem + "y"
	}
	return strings.TrimSuffix(list, "s")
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
	f.inputs[i].text.Set(f.textIn(f.value, i))
}

// cancel takes back what the user typed in input i.
func (f *field) cancel(i int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inputs[i].text.Set(f.inputs[i].before)
}

// retype replaces what the user typed in input i with what became of it.
func (f *field) retype(i int, text string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inputs[i].before = text
	f.inputs[i].text.Set(text)
}

func (f *field) isNumber() bool {
	return f.kind == intRow || f.kind == floatRow || f.kind.numbers() > 0
}

// stepped returns the number in input i some steps further, or that of the limit in between. It
// reports false if there is no number.
func (f *field) stepped(i int, steps float64) (text string, ok bool) {
	if !f.isNumber() {
		return "", false
	}
	in := f.inputs[i]
	if text = in.text.Get(); text == "" {
		text = in.hint.Get()
	}
	v, err := parse(f.name, f.kind, text)
	if err != nil {
		return "", false
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if v.Kind == api.KindInt {
		limits := f.limits
		limits.Whole = true
		from := float64(v.Int)
		v.Int += int64(nextNumber(from, steps, limits) - from) // a large one is not exact as a float64
	} else {
		v.Float = nextNumber(v.Float, steps, f.limits)
	}
	return format(v), true
}

// commitText makes the edit the user typed in input i, if there is one. It returns false if
// the text does not fit.
func (f *field) commitText(i int) bool {
	in := f.inputs[i]
	text := in.text.Get()
	f.mu.Lock()
	unchanged := text == in.before
	in.before = text
	v, err := f.withText(i, text)
	if number, bad := parse(f.name, f.kind, text); f.strict && bad == nil && err == nil && !f.limits.Allows(inFloats(number).Float) {
		err = fmt.Errorf("%s must be %v, not %s", f.name, f.limits, text)
	}
	f.mu.Unlock()
	if unchanged {
		f.model.report(nil) // what was wrong with a text before is gone
		return true         // the text may be rounded, so it must not replace the value
	}
	if err != nil {
		f.model.reportTyped(err)
		return false
	}
	return f.put(v, i) == nil // it shows the error
}

// put gives the field a value in which input i is new.
func (f *field) put(v api.Value, i int) error {
	if f.kind.numbers() > 0 && f.changeItem != nil {
		return f.changeItem(v, i+1)
	}
	return f.change(v)
}

func (f *field) commitBool(on bool) { f.commit(api.Value{Kind: api.KindBool, Bool: on}) }

func (f *field) commitChoice(choice string) {
	f.mu.Lock()
	start := f.start
	f.mu.Unlock()
	f.commit(chosenValue(valueOf(textOfChoice(choice)), start))
}

// clear takes the value away.
func (f *field) clear() { f.commit(api.Value{}) }

func (f *field) commit(v api.Value) {
	_ = f.change(v) // it shows the error
}

// withText returns the field's value with the text of input i in it.
func (f *field) withText(i int, text string) (api.Value, error) {
	if f.optional && text == "" {
		return api.Value{}, nil
	}
	if f.kind.numbers() == 0 {
		return changed(f.name, f.kind, f.current(), text)
	}
	number, err := parse(f.name, f.kind, text)
	if err != nil {
		return api.Value{}, err
	}
	return f.withNumber(i, number), nil
}

// withNumber returns the field's value with another number in input i.
func (f *field) withNumber(i int, number api.Value) api.Value {
	if f.kind.numbers() == 0 {
		return number
	}
	list := make([]api.Value, f.kind.numbers())
	for n := range list {
		list[n].Kind = api.KindFloat
	}
	copy(list, f.current().List)
	list[i] = number
	return api.Value{Kind: api.KindList, List: list}
}

// changed returns the value that a text stands for, in place of an old one.
func changed(name string, kind rowKind, old api.Value, text string) (api.Value, error) {
	if kind == wordsRow {
		// The text of such a list does not say where a word ends.
		if words, _ := parse(name, kind, textOf(name, kind, old)); len(words.List) != len(old.List) {
			return old, fmt.Errorf("%s has a text with a comma or without letters, so change it in the file", name)
		}
	}
	return parse(name, kind, text)
}

// parse reads the text of a row, or of one of the numbers in a vectorRow or a vector3Row.
func parse(name string, kind rowKind, text string) (v api.Value, err error) {
	switch kind {
	case intRow:
		v.Kind = api.KindInt
		if v.Int, err = strconv.ParseInt(strings.TrimSpace(text), 10, 64); err != nil {
			return v, fmt.Errorf("%s must be a whole number, not %q", name, text)
		}
	case floatRow, vectorRow, vector3Row:
		v.Kind = api.KindFloat
		v.Float, err = strconv.ParseFloat(strings.TrimSpace(text), 64)
		if err != nil || math.IsNaN(v.Float) || math.IsInf(v.Float, 0) {
			return v, fmt.Errorf("%s must be a number, not %q", name, text)
		}
	case wordsRow:
		v.Kind = api.KindList
		for word := range strings.SplitSeq(text, ",") {
			if word = strings.TrimSpace(word); word != "" {
				v.List = append(v.List, api.Value{Kind: api.KindString, String: word})
			}
		}
	case colorRow:
		v = api.Value{Kind: api.KindString, String: strings.TrimSpace(text)}
		if _, err := api.NewHexColor(v.String); err != nil {
			return v, fmt.Errorf("%s: %w", name, err)
		}
	default:
		v = api.Value{Kind: api.KindString, String: text}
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
	case api.KindString, api.KindEntity:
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
			parts[i] = string(f.Name) + ": " + format(f.Value)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return ""
}

// formatFloat rounds to three decimals, or to four digits for small numbers,
// so that moving values can be read.
func formatFloat(f float64) string {
	if math.Abs(f) >= 1e12 {
		return strconv.FormatFloat(f, 'g', -1, 64) // it has no decimals that matter
	}
	if math.Abs(f) >= 1 {
		f = math.Round(f*1000) / 1000
	} else if rounded, err := strconv.ParseFloat(strconv.FormatFloat(f, 'g', 4, 64), 64); err == nil {
		f = rounded
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}
