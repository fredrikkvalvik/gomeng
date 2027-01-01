package script

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Tool is what a tool in the editor shows and does. Its methods show a control and return
// what the user has done with it, so a tool is written from top to bottom like its panel.
type Tool struct {
	call   api.ToolCall
	target reflect.Value // the struct that the tool is for
	group  string        // what the IDs of controls begin with
	part   string        // the beginning of that which is the mode or the panel
	panel  string        // of a workbench, or empty
	heard  bool          // the part of a workbench that runs now was told what the user did
	failed bool          // that part did not get to its end
	seen   map[api.ControlID]bool
	memory memory

	controls []api.ToolControl
	data     []api.ToolEntry
	marks    []api.ToolMark
	stroke   bool
	brush    float64

	spawn, move []api.ToolChild
	remove      []EntityID
	selected    []MarkName
	selects     bool // the tool has chosen that
}

// toolType is a tool for one type.
type toolType struct {
	api.ToolType
	typ   reflect.Type
	by    any        // a function of who has registered it
	fresh func() any // returns a pointer
	run   func(t *Tool, v any)

	brought func(api.ToolCall) (api.ToolAnswer, error) // of a compiled package, instead of the last two
}

// tools has those of each type, in the order in which they are registered.
var tools = map[reflect.Type][]toolType{}

// RegisterTool adds a tool to the editor of a struct type T: a type of data, a script, or
// the type of a field, which then has it wherever there is such a field. Call it from init.
// Only the editor calls run: when something is selected, and again after everything that
// the user does. v is a copy, and the editor stores what run changes in it after a click.
func RegisterTool[T any](name string, run func(t *Tool, v *T)) {
	typ := typeOf[T]()
	if typ.Kind() != reflect.Struct {
		panic(fmt.Sprintf("script: the tool %s is for %s, which is not a struct", name, typ))
	}
	for _, other := range tools[typ] {
		if other.Name == name {
			panic(fmt.Sprintf("script: two tools for %s are named %s", fullName(typ), name))
		}
	}
	tools[typ] = append(tools[typ], toolType{
		ID: api.NewToolID(fullName(typ) + "/" + name), Name: name,
		typ:   typ,
		by:    run,
		fresh: func() any { return new(T) },
		run:   func(t *Tool, v any) { run(t, v.(*T)) },
	})
}

// toolsOf describes the tools of a type.
func toolsOf(typ reflect.Type) (all []api.ToolType) {
	for _, t := range tools[typ] {
		all = append(all, t.ToolType)
	}
	return all
}

func toolWith(id api.ToolID) (toolType, bool) {
	for _, b := range workbenches {
		if b.ID == id {
			return b.toolType, true
		}
	}
	for _, all := range tools {
		for _, t := range all {
			if t.ID == id {
				return t, true
			}
		}
	}
	return toolType{}, false
}

// start returns a pointer to what a value of the type is where nothing says otherwise.
func (t toolType) start() (any, error) {
	for _, create := range registry {
		if s := create(); reflect.TypeOf(s) == reflect.PointerTo(t.typ) {
			return s, nil
		}
	}
	v := t.fresh()
	table, ok := dataTables[t.typ]
	if !ok {
		return v, nil
	}
	fields, err := table.fresh()
	if err != nil {
		return nil, err
	}
	return v, value.Fill(v, fields)
}

// RunTool lets a tool act if the user has done something with it, and says what it looks
// like then.
func (h *Host) RunTool(call api.ToolCall) (api.ToolAnswer, error) { return runTool(call) }

func runTool(call api.ToolCall) (answer api.ToolAnswer, err error) {
	defer catch(&err)
	tool, ok := toolWith(call.Tool)
	if !ok {
		return answer, fmt.Errorf("there is no tool %q", call.Tool)
	}
	if tool.brought != nil {
		return tool.brought(call)
	}
	v, err := tool.valueOf(call)
	if err != nil {
		return answer, err
	}
	run := func() *Tool {
		t := &Tool{call: call, selected: call.Selected, target: reflect.ValueOf(v).Elem(), seen: map[api.ControlID]bool{}, memory: memory{kept: call.Remembered}}
		tool.run(t, v)
		return t
	}
	var failed []api.ToolControl // what is wrong with a panel that did not do what it was asked
	var during []api.ToolMark    // what it shows only while the user draws
	if call.Act.Kind != 0 {
		before, err := value.DataFields(v)
		if err != nil {
			return answer, err
		}
		acted := run()
		if acted.failed {
			for _, c := range acted.controls {
				if c.Kind == api.ToolProblem {
					failed = append(failed, c)
				}
			}
			acted = &Tool{} // none of it counts
			if v, err = tool.valueOf(call); err != nil {
				return answer, err
			}
		}
		after, err := value.DataFields(v)
		if err != nil {
			return answer, err
		}
		var changed []api.Field
		for i := range after {
			if !reflect.DeepEqual(before[i], after[i]) {
				changed = append(changed, after[i])
			}
		}
		answer.Changed, answer.Data = changed, acted.data
		if answer.Remembered, err = acted.memory.changed(); err != nil {
			return answer, err
		}
		call.Remembered = with(call.Remembered, answer.Remembered)
		answer.Spawn, answer.Move, answer.Remove = acted.spawn, acted.move, acted.remove
		if acted.selects {
			answer.Selected, answer.Selects = acted.selected, true
			call.Selected = acted.selected
		}
		if call.Act.GoesOn {
			during = acted.marks
		}
		call.Act = api.ToolAct{} // what it looks like can depend on what it did
	}
	look := run()
	answer.Controls, answer.Marks, answer.Stroke, answer.Brush = look.controls, look.marks, look.stroke, look.brush
	if during != nil {
		answer.Marks = during // such as a line to where the pointer is
	}
	for _, problem := range failed {
		same := func(c api.ToolControl) bool { return c.Kind == problem.Kind && c.Panel == problem.Panel }
		if !slices.ContainsFunc(look.controls, same) { // it can fail again
			answer.Controls = append(answer.Controls, problem)
		}
	}
	return answer, nil
}

// valueOf returns a pointer to the value that a tool is used on.
func (t toolType) valueOf(call api.ToolCall) (any, error) {
	v, err := t.start()
	if err != nil {
		return nil, err
	}
	return v, value.FillRaw(v, call.Fields) // it is stored again
}

// Entry returns the entry of data that the tool is used on. With it, a tool finds what refers
// to the entry. T is the type of data. It is empty for the tool of a script.
func (t *Tool) Entry[T any]() Ref[T] { return refTo[T](t.call.Key) }

// add shows a control and returns its ID.
func (t *Tool) add(name string, c api.ToolControl) api.ControlID {
	c.ID, c.Panel = t.idOf(name), t.panel
	t.controls = append(t.controls, c)
	return c.ID
}

// idOf returns the ID of a control or a mark with a name.
func (t *Tool) idOf(name string) api.ControlID {
	id := api.NewControlID(t.group + name)
	if t.seen[id] {
		panic(fmt.Sprintf("two controls are named %q: put them in groups", id))
	}
	t.seen[id] = true
	return id
}

// did returns the places of an act, if that is what the user has done now.
func (t *Tool) did(kind api.ToolActKind, id api.ControlID) ([]Vec3, bool) {
	is := t.call.Act.Kind == kind && t.call.Act.ID == id
	t.heard = t.heard || is
	return t.call.Act.Places, is
}

// kept returns what the user has set a control to, or start.
func (t *Tool) kept(label string, start api.Value) api.Value {
	for _, k := range t.call.Kept {
		if string(k.Name) == t.group+label && k.Value.Kind == start.Kind {
			return k.Value
		}
	}
	return start
}

// Field shows the row that the inspector has for a field. field is a pointer to it in the
// value of the tool, such as &v.Size or &v.Waves[0].Count, or what Remember has returned.
func (t *Tool) Field(field any) {
	path, ok := pathTo(t.target, reflect.ValueOf(field))
	if !ok && t.rememberedField(reflect.ValueOf(field)) {
		return
	}
	if !ok {
		panic(fmt.Sprintf("%T does not point to a field of the %s that the tool got", field, t.target.Type()))
	}
	t.add(path.ID(), api.ToolControl{Kind: api.ToolField, Label: path.Last().String(), Path: path})
}

// pathTo finds the field in a value that a pointer points to.
func pathTo(in, field reflect.Value) (api.FieldPath, bool) {
	inside := func(step api.FieldPath, v reflect.Value) (api.FieldPath, bool) {
		// Yaegi has another Pointer for a field with a type of the engine, such as a Sprite.
		if v.Addr().Interface() == field.Interface() {
			return step, true
		}
		rest, ok := pathTo(v, field)
		return step.Join(rest), ok
	}
	switch in.Kind() {
	case reflect.Struct:
		for i := 0; i < in.NumField(); i++ {
			if f := in.Type().Field(i); f.IsExported() {
				if path, ok := inside(api.PathTo(api.NewFieldName(f.Name)), in.Field(i)); ok {
					return path, true
				}
			}
		}
	case reflect.Slice:
		for i := 0; i < in.Len(); i++ {
			if path, ok := inside(api.FieldPath{}.At(i), in.Index(i)); ok {
				return path, true
			}
		}
	}
	return nil, false
}

// Slider shows a number of the tool itself, from low to high. It is start until the user
// changes it.
func (t *Tool) Slider(label string, start, low, high float64) float64 {
	v := t.kept(label, api.Value{Kind: api.KindFloat, Float: start})
	t.add(label, api.ToolControl{Kind: api.ToolSlider, Label: label, Value: v, Low: low, High: high})
	return v.Float
}

// Switch shows something of the tool itself that is on or off.
func (t *Tool) Switch(label string, start bool) bool {
	v := t.kept(label, api.Value{Kind: api.KindBool, Bool: start})
	t.add(label, api.ToolControl{Kind: api.ToolSwitch, Label: label, Value: v})
	return v.Bool
}

// Choice shows a menu and returns what is chosen, which is the first choice at the start.
func (t *Tool) Choice(label string, choices ...string) string {
	if len(choices) == 0 {
		panic(fmt.Sprintf("%q has no choices", label))
	}
	v := t.kept(label, api.Value{Kind: api.KindString, String: choices[0]})
	fits := false
	for _, c := range choices {
		fits = fits || c == v.String
	}
	if !fits {
		v.String = choices[0]
	}
	t.add(label, api.ToolControl{Kind: api.ToolChoice, Label: label, Value: v, Choices: choices})
	return v.String
}

// Button shows a button, and returns true when it was clicked.
func (t *Tool) Button(label string) bool {
	_, clicked := t.did(api.ToolClick, t.add(label, api.ToolControl{Kind: api.ToolButton, Label: label}))
	return clicked
}

// Menu shows a button that opens a menu. It returns what the user has picked in it, and is
// true only then: unlike a Choice, it remembers nothing.
func (t *Tool) Menu(label string, options ...string) (picked string, ok bool) {
	id := t.add(label, api.ToolControl{Kind: api.ToolMenu, Label: label, Choices: options})
	for _, o := range options {
		if _, ok := t.did(api.ToolClick, api.NewControlID(o).In(id)); ok {
			return o, true
		}
	}
	return "", false
}

// Row shows a row that selects a name when the user clicks it, as a Spot does on the surface: see
// Selected. It returns if that is selected now. label is what the user reads.
func (t *Tool) Row(name MarkName, label string) (selected bool) {
	of := t.nameOf(name)
	selected = slices.Contains(t.selected, of)
	t.add(string(name), api.ToolControl{Kind: api.ToolRow, Label: label, Name: of, Value: api.Value{Kind: api.KindBool, Bool: selected}})
	return selected
}

// Text shows a line of text.
func (t *Tool) Text(text string) {
	t.controls = append(t.controls, api.ToolControl{Kind: api.ToolText, Label: text, ID: api.NewControlID(t.group), Panel: t.panel})
}

// Group shows controls together below a title, such as those for one item of a list.
// Controls in different groups can have the same name. What show draws belongs to the group too:
// when the user selects one, what is drawn in the others is faint, and cannot be dragged.
func (t *Tool) Group(title string, show func()) { t.section(title, false, show) }

// FoldedGroup is a Group that shows only its title until the user unfolds it, for what is
// seldom needed.
func (t *Tool) FoldedGroup(title string, show func()) { t.section(title, true, show) }

func (t *Tool) section(title string, folded bool, show func()) {
	before := t.group
	t.group = string(t.add(title, api.ToolControl{Kind: api.ToolGroup, Label: title, Folded: folded})) + "/"
	show()
	t.group = before
}

// SetData stores an entry of data, which can be a new one, and returns a reference to it. The
// entry is there when the tool is done.
func (t *Tool) SetData[T any](key EntryKey, entry T) Ref[T] {
	fields, err := value.DataFields(&entry)
	if err != nil {
		panic(err)
	}
	t.data = append(t.data, api.ToolEntry{Table: tableOf[T]().name, Key: key, Fields: fields})
	return refTo[T](key)
}
