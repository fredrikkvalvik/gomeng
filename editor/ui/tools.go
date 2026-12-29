package ui

import (
	"math"
	"reflect"
	"slices"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// toolbox has the tool of the game that is open, if there is one. The mu of the model
// guards it.
type toolbox struct {
	open string                 // which one, see toolTarget.name
	kept map[string][]api.Field // what the user has set the controls of each to

	asked    toolAsked
	of       toolAsked // what the rest is the answer to
	controls []api.ToolControl
	problem  string
}

// toolAsked is what a tool shows its controls for.
type toolAsked struct {
	at    session.ToolPlace
	call  api.ToolCall
	types any // tells the types of these scripts apart from those of others
}

// toolTarget is a value that tools can be used on.
type toolTarget struct {
	at     session.ToolPlace
	place  string           // what the keys of its rows begin with
	known  []api.FieldShape // of the entry or the script
	fields []api.Field      // the same; what is missing starts with fresh
	fresh  []api.Field
	set    func(field string, v api.Value) error
	now    func() []api.Field // the newest fields, for when the user changes something later
}

// name tells apart what can be open. It is the same for all entries of a table.
func (o toolTarget) name(tool api.ToolType) string { return tool.ID + "/" + o.at.Field }

func (o toolTarget) value(field string) api.Value {
	return orStart(valueIn(o.fields, field), valueIn(o.fresh, field))
}

// addTools adds a row for each tool of a value, and the controls of the open one below it.
func (f *form) addTools(tools []api.ToolType, of toolTarget) {
	if f.folded || f.readOnly {
		return
	}
	for _, tool := range tools {
		open := f.m.tools.open == of.name(tool)
		f.rows = append(f.rows, row{kind: toolRow, key: of.place + "/tool/" + of.name(tool), label: tool.Name, tool: of.name(tool), open: open})
		if open {
			f.addControls(tool, of)
		}
	}
}

func (f *form) addControls(tool api.ToolType, of toolTarget) {
	box, name := &f.m.tools, of.name(tool)
	call := api.ToolCall{Tool: tool.ID, Fields: of.fields, Kept: box.kept[name]}
	if of.at.Field != "" {
		call.Fields = of.value(of.at.Field).Fields
	}
	ask := toolAsked{at: of.at, call: call}
	switch types := f.m.types; { // the game sends all of them again when its code has changed
	case len(types.Data) > 0:
		ask.types = &types.Data[0]
	case len(types.Scripts) > 0:
		ask.types = &types.Scripts[0]
	}
	if !ask.is(box.asked) {
		box.asked = ask
		go f.m.useTool(ask) // the session may be waiting for this to end
	}
	if box.of.at != of.at || box.of.call.Tool != tool.ID {
		return // the answer is on its way
	}
	place := of.place + "/tool/" + name + "/"
	if box.problem != "" {
		f.rows = append(f.rows, row{kind: problemRow, key: place + "problem", label: box.problem})
	}
	for i, c := range box.controls {
		keep := func(v api.Value) error { f.m.keepControl(name, c.ID, v); return nil }
		switch c.Kind {
		case api.ToolField:
			f.addToolField(place, c, of)
		case api.ToolSlider:
			f.add(rowSpec{
				key: place + c.ID, name: c.Label, kind: sliderRow, inside: true, value: c.Value,
				low: c.Low, high: c.High, limits: scene.Limits{Least: c.Low, Most: c.High},
				change: func(v api.Value) error { return keep(valueOf(min(max(v.Float, c.Low), c.High))) },
			})
		case api.ToolSwitch:
			f.add(rowSpec{key: place + c.ID, name: c.Label, kind: boolRow, inside: true, value: c.Value, change: keep})
		case api.ToolChoice:
			shape := api.Shape{Kind: api.KindString, Choices: c.Choices}
			f.add(rowSpec{key: place + c.ID, name: c.Label, kind: choiceRow, inside: true, value: c.Value, options: f.m.optionsFor(shape, c.Value), change: keep})
		case api.ToolButton:
			f.rows = append(f.rows, row{kind: toolButtonRow, key: place + c.ID, label: c.Label, tool: c.ID, inside: true})
		case api.ToolText:
			// It is a value, so that the rows stay as they are when it changes.
			f.add(rowSpec{key: place + "text" + strconv.Itoa(i), kind: toolTextRow, inside: true, value: valueOf(c.Label)})
		case api.ToolGroup:
			f.rows = append(f.rows, row{kind: groupRow, key: place + c.ID, label: c.Label, inside: true})
		}
	}
}

// addToolField adds the row of a field that a tool shows, which can be inside another one.
func (f *form) addToolField(place string, c api.ToolControl, of toolTarget) {
	path := c.Path
	if of.at.Field != "" {
		path = slices.Concat([]string{of.at.Field}, path)
	}
	known, ok := shapeAt(f.m.types, of.known, path)
	if !ok {
		return // the answer is from before the scripts changed
	}
	now := valueAt(of.value(path[0]), path[1:])
	f.add(rowSpec{
		key: place + c.ID, name: known.Name, kind: kindOfShape(known.Shape), inside: true, table: known.Shape.RefersTo, file: known.Shape.File, limits: limitsOf("", known),
		options: f.m.optionsFor(known.Shape, now), value: now,
		change: func(v api.Value) error {
			f.m.mu.Lock()
			whole := orStart(valueIn(of.now(), path[0]), valueIn(of.fresh, path[0]))
			f.m.mu.Unlock()
			return of.set(path[0], changedAt(whole, path[1:], v))
		},
	})
}

func (a toolAsked) is(b toolAsked) bool {
	return a.at == b.at && a.types == b.types && reflect.DeepEqual(a.call, b.call)
}

// useTool asks the game for the controls of a tool, and to act if the call has a button.
func (m *model) useTool(ask toolAsked) {
	m.session().UseTool(ask.at, ask.call, func(controls []api.ToolControl, problem string) {
		m.mu.Lock()
		if len(controls) > 0 || problem == "" || m.tools.of.call.Tool != ask.call.Tool {
			m.tools.controls = controls // with a problem, the last ones stay
		}
		m.tools.of, m.tools.problem = ask, problem
		m.mu.Unlock()
		m.refresh()
	})
}

// openTool shows the controls of a tool, or hides them.
func (m *model) openTool(name string) {
	m.mu.Lock()
	if m.tools.open == name {
		name = ""
	}
	kept := m.tools.kept
	m.tools = toolbox{open: name, kept: kept}
	m.mu.Unlock()
	m.refresh()
}

// keepControl remembers what the user has set a control of a tool to.
func (m *model) keepControl(name, id string, v api.Value) {
	m.mu.Lock()
	if m.tools.kept == nil {
		m.tools.kept = map[string][]api.Field{}
	}
	m.tools.kept[name] = withField(slices.Clone(m.tools.kept[name]), id, v)
	m.mu.Unlock()
	m.refresh()
}

// clickTool lets the open tool act.
func (m *model) clickTool(button string) {
	m.mu.Lock()
	ask := m.tools.asked
	m.mu.Unlock()
	ask.call.Act = api.ToolAct{Kind: api.ToolClick, ID: button}
	m.useTool(ask)
}

// shapeAt describes the field that a path leads to.
func shapeAt(types api.Types, fields []api.FieldShape, path []string) (known api.FieldShape, ok bool) {
	for i, step := range path {
		if i > 0 && known.Shape.Kind == api.KindList && known.Shape.Item != nil {
			known = api.FieldShape{Name: known.Name, Shape: *known.Shape.Item}
			continue
		}
		if i > 0 {
			if known.Shape.Kind != api.KindStruct || known.Shape.Block > 0 {
				return known, false
			}
			fields = types.Structs[known.Shape.Struct].Fields
		}
		at := slices.IndexFunc(fields, func(f api.FieldShape) bool { return f.Name == step })
		if at < 0 {
			return known, false
		}
		known = fields[at]
	}
	return known, len(path) > 0
}

// valueAt returns what a path leads to inside a value, without a kind if it is not there.
func valueAt(v api.Value, path []string) api.Value {
	for _, step := range path {
		if v.Kind != api.KindList {
			v = valueIn(v.Fields, step)
			continue
		}
		at, err := strconv.Atoi(step)
		if err != nil || at >= len(v.List) {
			return api.Value{}
		}
		v = v.List[at]
	}
	return v
}

// changedAt returns a value with another one where a path leads to.
func changedAt(v api.Value, path []string, to api.Value) api.Value {
	if len(path) == 0 {
		return to
	}
	if v.Kind != api.KindList {
		v.Fields = withField(slices.Clone(v.Fields), path[0], changedAt(valueIn(v.Fields, path[0]), path[1:], to))
		return v
	}
	if at, err := strconv.Atoi(path[0]); err == nil && at < len(v.List) {
		v.List = slices.Clone(v.List)
		v.List[at] = changedAt(v.List[at], path[1:], to)
	}
	return v
}

func toolElement(m *model, r row) fluidui.Element {
	look := fluidui.Outline
	if r.open {
		look = fluidui.Secondary
	}
	return lineOf(r, fluidui.Button(r.label).ID(r.key).Variant(look).Height(fluidui.Px(rowHeight)).Grow(1).OnClick(func() { m.openTool(r.tool) }))
}

func toolButton(m *model, r row) fluidui.Element {
	return lineOf(r, fluidui.Button(r.label).ID(r.key).Variant(fluidui.Outline).Height(fluidui.Px(rowHeight)).Grow(1).OnClick(func() { m.clickTool(r.tool) }))
}

// toolText is a text of a tool, which can change at any time.
func toolText(r row, f *field) fluidui.Element {
	return lineOf(r, fluidui.Text("").ID(r.key).BindText(f.inputs[0].text).Muted().Truncate().Grow(1))
}

// problemElement shows all of a problem, however long it is.
func problemElement(r row) fluidui.Element {
	return fluidui.FlexRow(fluidui.Text(r.label).ID(r.key).Tone(fluidui.ToneDestructive).Grow(1).Basis(fluidui.Px(0))).Padding(space, 2*space).NoShrink()
}

// sliderElement is a number between two others, with a knob for it.
func sliderElement(m *model, r row, f *field) fluidui.Element {
	step := math.Pow(10, math.Floor(math.Log10(math.Max(r.high-r.low, 1e-6)))-2)
	in := f.inputs[0]
	slider := fluidui.NewSlider(fluidui.SliderProps{
		Min: r.low, Max: r.high, Step: step,
		OnChange: func(v float64) { in.text.Set(format(valueOf(roundTo(v, step)))) },
		OnCommit: func(v float64) { _ = f.change(valueOf(roundTo(v, step))) }, // which cannot fail
	}).ID(r.key + "/slider").AccessibleName("Knob of " + r.label).Grow(1).Basis(fluidui.Px(0))
	slider = bind(slider, in.text, fluidui.Target[string]{
		Name: "number", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, text string) error {
			if v, err := parse(f.name, sliderRow, text); err == nil { // or else the user is typing
				w.Value = v.Float
			}
			return nil
		},
	})
	return lineOf(r, rowLabel(r), slider, fluidui.FlexRow(textField(m, r, f, 0)).Width(fluidui.Px(sliderNumber)).NoShrink())
}

// ofField returns the target for the tools of a field.
func (o toolTarget) ofField(name string) toolTarget {
	o.at.Field = name
	return o
}

// toolsOfData returns the tools for the entries of a table. Call it with mu held.
func (m *model) toolsOfData(table string) []api.ToolType {
	if at := slices.IndexFunc(m.types.Data, func(t api.DataType) bool { return t.Name == table }); at >= 0 {
		return m.types.Data[at].Tools
	}
	return nil
}

// toolsOfScript returns the tools for a script. Call it with mu held.
func (m *model) toolsOfScript(name string) []api.ToolType {
	if at := slices.IndexFunc(m.types.Scripts, func(t api.ScriptType) bool { return t.Name == name }); at >= 0 {
		return m.types.Scripts[at].Tools
	}
	return nil
}
