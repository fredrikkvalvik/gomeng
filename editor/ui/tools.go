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

// toolboxes are the tools of the game that are open in a window. The mu of the workbench
// guards all of it.
type toolboxes struct {
	open []*toolbox             // the user opens one at a time, beside the one that stays
	kept map[string][]api.Field // what the user has set the controls of each to, by the name of its box

	// remembered is what tools and previews have from script.Remember, by the table that they
	// are for, or by the name of the box if that is on a script.
	remembered map[string][]api.Field

	handles   []api.PreviewHandle // those of the preview
	preview3D bool                // it is in 3D

	looks int // counts how often there was something else to see
}

// named returns the box of an open tool, or nil.
func (b *toolboxes) named(name string) *toolbox {
	if at := slices.IndexFunc(b.open, func(o *toolbox) bool { return o.name == name }); at >= 0 {
		return b.open[at]
	}
	return nil
}

// remember keeps some values for later, beside those that it has.
func (b *toolboxes) remember(of string, values ...api.Field) {
	if b.remembered == nil {
		b.remembered = map[string][]api.Field{}
	}
	all := slices.Clone(b.remembered[of]) // the game may still be told about the others
	for _, v := range values {
		all = withField(all, v.Name, v.Value)
	}
	b.remembered[of] = all
	b.looks++
}

// sharedAs returns what a tool in this box remembers things for, when it is used at a place.
func (b *toolbox) sharedAs(at session.ToolPlace) string {
	if at.Table != "" {
		return at.Table
	}
	return b.name
}

// toolbox is one open tool.
type toolbox struct {
	name     string   // see toolTarget.name
	stays    bool     // it is that of the window's own panels, see showOwnPanels
	mode     string   // the one in use, if the window has some
	selected []string // the names of handles and spots, see api.ToolCall

	asked   toolAsked
	of      toolAsked // what the look is the answer to
	look    api.ToolAnswer
	problem string

	// The game answers one use at a time. Until then, a newer look replaces one that waits.
	waiting bool
	queue   []toolUse
	held    *toolAsked      // what the tool was used on when the drag began that goes on
	tried   map[string]bool // the fields that the drag has changed in the running game
}

// toolUse is something to send to the game.
type toolUse struct {
	act api.ToolAct
	try bool // it is only shown
}

// toolAsked is what a tool shows its controls for.
type toolAsked struct {
	at       session.ToolPlace
	call     api.ToolCall
	types    any            // tells the types of these scripts apart from those of others
	data     *session.Table // the same for all data, which a tool can look at: see workbench.tablesOf
	entities int            // how many there are, as a tool can say something about them
}

// toolTarget is a value that tools can be used on.
type toolTarget struct {
	at     session.ToolPlace
	in3D   bool             // it is in the 3D world; for an entry, its preview says so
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
	return filled(valueIn(o.fields, field), valueIn(o.fresh, field))
}

// filled is orStart for the fields of a struct too, which can be missing one by one.
func filled(v, start api.Value) api.Value {
	if v.Kind != api.KindStruct || start.Kind != api.KindStruct {
		return orStart(v, start)
	}
	fields := slices.Clone(start.Fields)
	for _, f := range v.Fields {
		fields = withField(fields, f.Name, filled(f.Value, valueIn(start.Fields, f.Name)))
	}
	v.Fields = fields
	return v
}

// filledIn is filled for a value that stays missing if it is.
func filledIn(v, start api.Value) api.Value {
	if v.Kind == 0 {
		return v
	}
	return filled(v, start)
}

// addTools adds a row for each tool of a value, and the controls of the open one below it.
func (f *form) addTools(tools []api.ToolType, of toolTarget) {
	if f.folded || f.readOnly {
		return
	}
	for _, tool := range tools {
		box := f.m.tools.named(of.name(tool))
		f.rows = append(f.rows, row{kind: toolRow, key: of.place + "/tool/" + of.name(tool), label: tool.Name, of: of.at.Field, tool: of.name(tool), open: box != nil})
		if box != nil && f.m.askTool(box, tool.ID, of) {
			f.addControls(of.place+"/tool/"+box.name+"/", box, box.look.Controls, of)
		}
	}
}

// askTool asks the game what a tool looks like, if that can have changed. It returns false
// if the look of the box is for something else. Call it with mu held.
func (m *workbench) askTool(box *toolbox, tool string, of toolTarget) bool {
	if box.held == nil && box.asked.at != of.at {
		box.selected = nil // another value has other marks
	}
	call := api.ToolCall{Tool: tool, Key: of.at.Key, Fields: of.fields, Kept: m.tools.kept[box.name], Remembered: m.tools.remembered[box.sharedAs(of.at)], Selected: box.selected, Mode: box.mode}
	if of.at.Table != "" {
		call.Handles, call.In3D = m.tools.handles, m.tools.preview3D
	} else {
		call.In3D = of.in3D
	}
	if of.at.Field != "" {
		call.Fields = of.value(of.at.Field).Fields
	}
	ask := toolAsked{at: of.at, call: call, data: m.tablesOf, entities: len(m.entities.Get())}
	ask.types = typesID(m.types)
	if box.held == nil && !ask.is(box.asked) {
		box.asked = ask
		box.add(toolUse{})
		go m.nextTool(box) // the session may be waiting for this to end
	}
	return box.of.at == of.at && box.of.call.Tool == tool // or else the answer is on its way
}

// addControls adds the rows of a tool. place is what their keys begin with.
func (f *form) addControls(place string, box *toolbox, controls []api.ToolControl, of toolTarget) {
	if box.problem != "" {
		f.rows = append(f.rows, row{kind: problemRow, key: place + "problem", label: box.problem})
	}
	for i, c := range controls {
		keep := func(v api.Value) error { f.m.keepControl(box.name, c.ID, v); return nil }
		switch c.Kind {
		case api.ToolField:
			f.addToolField(place, box, c, of)
		case api.ToolSlider:
			f.add(rowSpec{
				key: place + c.ID, name: c.Label, kind: sliderRow, inside: !box.stays, value: c.Value,
				low: c.Low, high: c.High, limits: scene.Limits{Least: c.Low, Most: c.High},
				change: func(v api.Value) error { return keep(valueOf(min(max(v.Float, c.Low), c.High))) },
			})
		case api.ToolSwitch:
			f.add(rowSpec{key: place + c.ID, name: c.Label, kind: boolRow, inside: !box.stays, value: c.Value, change: keep})
		case api.ToolChoice:
			shape := api.Shape{Kind: api.KindString, Choices: c.Choices}
			f.add(rowSpec{key: place + c.ID, name: c.Label, kind: choiceRow, inside: !box.stays, value: c.Value, options: f.m.optionsFor(shape, c.Value), change: keep})
		case api.ToolButton:
			f.rows = append(f.rows, row{kind: toolButtonRow, key: place + c.ID, label: c.Label, tool: box.name, control: c.ID, inside: !box.stays})
		case api.ToolMenu:
			var options []fluidui.SelectOption
			for _, o := range c.Choices {
				options = append(options, fluidui.SelectOption{Value: o, Label: o})
			}
			f.rows = append(f.rows, row{kind: toolMenuRow, key: place + c.ID, label: c.Label, tool: box.name, control: c.ID, options: options, inside: !box.stays})
		case api.ToolText:
			// It is a value, so that the rows stay as they are when it changes.
			f.add(rowSpec{key: place + "text" + strconv.Itoa(i), kind: toolTextRow, inside: !box.stays, value: valueOf(c.Label)})
		case api.ToolGroup:
			f.rows = append(f.rows, row{kind: groupRow, key: place + c.ID, label: c.Label, inside: !box.stays})
		case api.ToolProblem:
			f.rows = append(f.rows, row{kind: problemRow, key: place + "problem" + strconv.Itoa(i), label: c.Label})
		}
	}
}

// addToolField adds the row of a field that a tool shows, which can be inside another one.
func (f *form) addToolField(place string, box *toolbox, c api.ToolControl, of toolTarget) {
	if c.Remembered != "" {
		now := orStart(valueAt(c.Value, c.Path), emptyOf(c.Shape))
		f.add(rowSpec{
			key: place + c.ID, name: c.Label, kind: kindOfShape(c.Shape), inside: !box.stays, table: c.Shape.RefersTo, file: c.Shape.File,
			options: f.m.optionsFor(c.Shape, now), value: now,
			change: func(v api.Value) error {
				f.m.changeRemembered(box.name, c.ID, v)
				return nil
			},
		})
		return
	}
	path := c.Path
	if of.at.Field != "" {
		path = slices.Concat([]string{of.at.Field}, path)
	}
	known, ok := shapeAt(f.m.types, of.known, path)
	if !ok {
		return // the answer is from before the scripts changed
	}
	if box.stays && len(path) == 1 && len(known.Shape.Tools) > 0 {
		on := of.ofField(path[0])
		on.place = place // the inspector has them too
		f.addTools(known.Shape.Tools, on)
		return
	}
	now := orStart(valueAt(of.value(path[0]), path[1:]), emptyOf(known.Shape))
	f.add(rowSpec{
		key: place + c.ID, name: known.Name, kind: kindOfShape(known.Shape), inside: !box.stays, table: known.Shape.RefersTo, file: known.Shape.File, limits: limitsOf("", known),
		options: f.m.optionsFor(known.Shape, now), value: now,
		change: func(v api.Value) error {
			f.m.mu.Lock()
			whole := orStart(valueIn(of.now(), path[0]), valueIn(of.fresh, path[0]))
			f.m.mu.Unlock()
			return of.set(path[0], changedAt(whole, path[1:], v))
		},
	})
}

// typesID tells types apart. The game sends all of them again when its code has changed.
func typesID(types api.Types) any {
	switch {
	case len(types.Data) > 0:
		return &types.Data[0]
	case len(types.Scripts) > 0:
		return &types.Scripts[0]
	}
	return nil
}

func (a toolAsked) is(b toolAsked) bool {
	return a.at == b.at && a.types == b.types && a.data == b.data && a.entities == b.entities && reflect.DeepEqual(a.call, b.call)
}

// add puts something in the queue. Call it with the mu of the workbench held.
func (b *toolbox) add(use toolUse) {
	b.queue = append(slices.DeleteFunc(b.queue, func(u toolUse) bool { return u.try || u.act.Kind == 0 }), use)
}

// nextTool sends the next use of a tool to the game, if that has answered the one before.
func (m *workbench) nextTool(box *toolbox) {
	m.mu.Lock()
	if box.waiting || len(box.queue) == 0 || !slices.Contains(m.tools.open, box) {
		m.mu.Unlock()
		return
	}
	use := box.queue[0]
	box.queue, box.waiting = box.queue[1:], true
	ask := box.asked
	if box.held != nil {
		ask = *box.held
	}
	m.mu.Unlock()
	call := ask.call
	call.Act = use.act
	m.session().UseTool(ask.at, call, use.try, func(answer api.ToolAnswer, problem string) {
		m.mu.Lock()
		box.waiting = false
		if use.act.Kind != 0 && !use.try {
			box.held, box.tried = nil, nil
			if len(answer.Remembered) > 0 {
				m.tools.remember(box.sharedAs(ask.at), answer.Remembered...)
			}
		}
		if problem == "" {
			box.look = answer // with a problem, the last one stays
		}
		box.of, box.problem = ask, problem
		m.tools.looks++
		if answer.Selects && !use.try {
			box.selected = answer.Selected
		}
		m.mu.Unlock()
		if use.act.Kind != 0 {
			m.showTry(box, ask, use, answer)
		}
		m.refresh()
		m.nextTool(box)
	})
}

// actTool lets an open tool act. With try, it only shows what that would do.
func (m *workbench) actTool(box *toolbox, act api.ToolAct, try bool) {
	m.mu.Lock()
	if try && box.held == nil {
		ask := box.asked
		if ask.call.Tool == "" {
			ask = box.of
		}
		ask.call.Selected = box.selected
		box.held, box.tried = &ask, map[string]bool{}
	}
	box.add(toolUse{act: act, try: try})
	m.mu.Unlock()
	m.nextTool(box)
}

// showTry shows in the running game what a drag does to the value, or ends that.
func (m *workbench) showTry(box *toolbox, ask toolAsked, use toolUse, answer api.ToolAnswer) {
	ui := m.ui.Load()
	if ui == nil {
		return
	}
	ui.Post(func() {
		m.mu.Lock()
		going := box.held != nil
		m.mu.Unlock()
		switch {
		case ask.at.Table != "" && (!use.try || !going):
			m.endTry()
		case use.try && going:
			m.tryFields(box, ask, answer.Changed)
		}
	})
}

// tryFields shows other values for the fields of what a tool is used on. What was tried
// before, and is not among them, goes back.
func (m *workbench) tryFields(box *toolbox, ask toolAsked, changed []api.Field) {
	if field := ask.at.Field; field != "" {
		now := ask.call.Fields
		for _, f := range changed {
			now = withField(slices.Clone(now), f.Name, f.Value)
		}
		changed = []api.Field{{Name: field, Value: api.Value{Kind: api.KindStruct, Fields: now}}}
	}
	if ask.at.Table == "" {
		m.try(box, ask, changed)
		return
	}
	m.shownEntry.try, m.shownEntry.stale = nil, true
	m.tryOut(func() {
		for _, f := range changed {
			_ = m.setEntryField(ask.at.Place, f.Name, f.Value)
		}
	})
}

// tryOnEntity is tryFields for a script of an entity in the running game.
func (m *model) tryOnEntity(box *toolbox, ask toolAsked, changed []api.Field) {
	var all scene.Together
	set := func(f api.Field) {
		all.Edits = append(all.Edits, scene.SetField{Entity: ask.at.Entity, Component: ask.at.Component, Field: f.Name, Value: f.Value})
	}
	m.mu.Lock()
	for _, f := range ask.call.Fields {
		if ask.at.Field == "" && box.tried[f.Name] && valueIn(changed, f.Name).Kind == 0 {
			set(f)
		}
	}
	for _, f := range changed {
		set(f)
		if box.tried != nil {
			box.tried[f.Name] = true
		}
	}
	m.mu.Unlock()
	if len(all.Edits) > 0 {
		m.session().Preview(all)
	}
}

// putBackTool ends a drag without an edit.
func (m *workbench) putBackTool(box *toolbox) {
	m.mu.Lock()
	ask := box.held
	m.mu.Unlock()
	if ask != nil {
		if ask.at.Table != "" {
			m.endTry()
		} else {
			m.tryFields(box, *ask, nil)
		}
	}
	m.mu.Lock()
	box.held, box.tried, box.asked = nil, nil, toolAsked{at: box.asked.at} // so that it is asked again
	m.mu.Unlock()
	m.refresh()
}

// openTool shows the controls of a tool, or hides them. The one that was open closes.
func (m *workbench) openTool(name string) {
	m.mu.Lock()
	was := m.tools.named(name)
	m.tools.open = slices.DeleteFunc(m.tools.open, func(o *toolbox) bool { return !o.stays })
	if was == nil && name != "" {
		m.tools.open = append(m.tools.open, &toolbox{name: name})
	}
	m.tools.looks++
	m.mu.Unlock()
	m.refresh()
}

// keepControl remembers what the user has set a control of a tool to.
func (m *workbench) keepControl(name, id string, v api.Value) {
	m.mu.Lock()
	if m.tools.kept == nil {
		m.tools.kept = map[string][]api.Field{}
	}
	m.tools.kept[name] = withField(slices.Clone(m.tools.kept[name]), id, v)
	m.mu.Unlock()
	m.refresh()
}

// changeRemembered stores what the user has set the field of something remembered to. The
// newest look of the tool has the rest of that.
func (m *workbench) changeRemembered(name, id string, v api.Value) {
	m.mu.Lock()
	if box := m.tools.named(name); box != nil {
		if at := slices.IndexFunc(box.look.Controls, func(c api.ToolControl) bool { return c.ID == id }); at >= 0 {
			c := box.look.Controls[at]
			m.tools.remember(box.sharedAs(box.of.at), api.Field{Name: c.Remembered, Value: changedAt(c.Value, c.Path, v)})
		}
	}
	m.mu.Unlock()
	m.refresh()
}

// clickTool clicks a button of an open tool.
func (m *workbench) clickTool(name, button string) {
	m.mu.Lock()
	box := m.tools.named(name)
	m.mu.Unlock()
	if box != nil {
		m.actTool(box, api.ToolAct{Kind: api.ToolClick, ID: button}, false)
	}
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

// emptyOf returns what a value of a shape is where a list or a struct says nothing about it.
func emptyOf(shape api.Shape) api.Value {
	v := api.Value{Kind: shape.Kind}
	for range shape.Numbers() {
		v.List = append(v.List, api.Value{Kind: api.KindFloat})
	}
	return v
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

func toolElement(m *workbench, r row) fluidui.Element {
	look := fluidui.Outline
	if r.open {
		look = fluidui.Secondary
	}
	button := fluidui.Button(r.label).ID(r.key).Variant(look).Height(fluidui.Px(rowHeight)).Grow(1).OnClick(func() { m.openTool(r.tool) })
	if r.of == "" {
		return lineOf(r, button)
	}
	return lineOf(r, rowLabel(row{label: r.of}), button)
}

func toolMenu(m *workbench, r row) fluidui.Element {
	return lineOf(r, fluidui.NewDropdownMenu(r.label, fluidui.DropdownMenuProps{
		Variant: fluidui.Outline, Options: r.options, OnAction: func(picked string) { m.clickTool(r.tool, r.control+"/"+picked) },
	}).ID(r.key).Height(fluidui.Px(rowHeight)).Grow(1))
}

func toolButton(m *workbench, r row) fluidui.Element {
	return lineOf(r, fluidui.Button(r.label).ID(r.key).Variant(fluidui.Outline).Height(fluidui.Px(rowHeight)).Grow(1).OnClick(func() { m.clickTool(r.tool, r.control) }))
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
func sliderElement(m *workbench, r row, f *field) fluidui.Element {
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
func (m *workbench) toolsOfData(table string) []api.ToolType {
	if at := slices.IndexFunc(m.types.Data, func(t api.DataType) bool { return t.Name == table }); at >= 0 {
		return m.types.Data[at].Tools
	}
	return nil
}

// toolsOfScript returns the tools for a script. Call it with mu held.
func (m *workbench) toolsOfScript(name string) []api.ToolType {
	if at := slices.IndexFunc(m.types.Scripts, func(t api.ScriptType) bool { return t.Name == name }); at >= 0 {
		return m.types.Scripts[at].Tools
	}
	return nil
}
