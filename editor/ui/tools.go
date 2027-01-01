package ui

import (
	"reflect"
	"slices"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// toolboxes are the tools of the game that are open in a window. The mu of the workbench
// guards all of it.
type toolboxes struct {
	open []*toolbox               // the user opens one at a time, beside the one that stays
	kept map[toolName][]api.Field // what the user has set the controls of each to

	remembered map[sharedBy][]api.Field // what tools and previews have from script.Remember

	handles   []api.PreviewHandle // those of the preview
	preview3D bool                // it is in 3D

	looks int // counts how often there was something else to see
}

// toolName tells apart what can be open: a tool, and the field that it is for, if it is for one.
// It is the same for all entries of a table.
type toolName struct {
	tool  api.ToolID
	field api.FieldName
}

// String is for the keys of rows.
func (n toolName) String() string { return string(n.tool) + "/" + string(n.field) }

// sharedBy says what remembers the same things: all that is for a table, or else one tool on a
// script.
type sharedBy struct {
	table api.TableName
	tool  toolName
}

// named returns the box of an open tool, or nil.
func (b *toolboxes) named(name toolName) *toolbox {
	if at := slices.IndexFunc(b.open, func(o *toolbox) bool { return o.name == name }); at >= 0 {
		return b.open[at]
	}
	return nil
}

// remember keeps some values for later, beside those that it has.
func (b *toolboxes) remember(of sharedBy, values ...api.Field) {
	if b.remembered == nil {
		b.remembered = map[sharedBy][]api.Field{}
	}
	all := slices.Clone(b.remembered[of]) // the game may still be told about the others
	for _, v := range values {
		all = data.WithField(all, v.Name, v.Value)
	}
	b.remembered[of] = all
	b.looks++
}

// sharedAs returns what a tool in this box remembers things for, when it is used at a place.
func (b *toolbox) sharedAs(at session.ToolPlace) sharedBy {
	if at.Table.IsSet() {
		return sharedBy{table: at.Table}
	}
	return sharedBy{tool: b.name}
}

// toolbox is one open tool.
type toolbox struct {
	name     toolName
	stays    bool                             // it is that of the window's own panels, see showOwnPanels
	mode     string                           // the one in use, if the window has some
	selected []api.MarkName                   // see api.ToolCall
	section  *fluidui.Property[api.ControlID] // the group that has the gizmos, or NoControl for all, see sections.go

	asked   toolAsked
	of      toolAsked // what the look is the answer to
	look    api.ToolAnswer
	problem string

	// The game answers one use at a time. Until then, a newer look replaces one that waits.
	waiting bool
	queue   []toolUse
	held    *toolAsked             // what the tool was used on when the drag began that goes on
	tried   map[api.FieldName]bool // the fields that the drag has changed in the running game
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

// addTools adds a row for each tool of a value, and the controls of the open one below it.
func (f *form) addTools(tools []api.ToolType, of target) {
	if f.folded || f.readOnly {
		return
	}
	field, _ := of.all.At(of.types, api.PathTo(of.at.Field))
	comment := f.m.comments.Get().Of(field.FieldShape)
	for _, tool := range tools {
		name := of.toolName(tool)
		box, key := f.m.tools.named(name), of.place+"/tool/"+elementID(name.String())
		f.rows = append(f.rows, row{kind: toolRow, key: key, label: tool.Name, of: of.at.Field, comment: comment, tool: name, open: box != nil})
		if box != nil && f.m.askTool(box, tool.ID, of) {
			f.addControls(key+"/", box, box.look.Controls, of)
		}
	}
}

// askTool asks the game what a tool looks like, if that can have changed. It returns false
// if the look of the box is for something else. Call it with mu held.
func (m *workbench) askTool(box *toolbox, tool api.ToolID, of target) bool {
	if box.held == nil && box.asked.at != of.at {
		box.selected = nil // another value has other marks
	}
	call := api.ToolCall{Tool: tool, Key: of.at.Key, Fields: of.all.Value.Fields, Kept: m.tools.kept[box.name], Remembered: m.tools.remembered[box.sharedAs(of.at)], Selected: box.selected, Mode: box.mode}
	if of.at.Table.IsSet() {
		call.Handles, call.In3D = m.tools.handles, m.tools.preview3D
	} else {
		call.In3D = of.in3D
	}
	if of.at.Field.IsSet() {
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
func (f *form) addControls(place elementID, box *toolbox, controls []api.ToolControl, of target) {
	if box.problem != "" {
		f.rows = append(f.rows, row{kind: problemRow, key: place + "problem", label: box.problem})
	}
	folded := api.NoControl // the group that is left out now
	for i, c := range controls {
		if folded.IsSet() && c.ID.IsIn(folded) {
			continue
		}
		key := place + elementID(c.ID)
		keep := func(v api.Value) error { f.m.keepControl(box.name, c.ID, v); return nil }
		switch c.Kind {
		case api.ToolField:
			f.addToolField(place, box, c, of)
		case api.ToolSlider:
			f.add(rowSpec{
				key: key, name: c.Label, kind: floatRow, inside: !box.stays, value: c.Value,
				low: c.Low, high: c.High, limits: api.Limits{Least: c.Low, Most: c.High},
				change: func(v api.Value) error { return keep(valueOf(min(max(v.Float, c.Low), c.High))) },
			})
		case api.ToolSwitch:
			f.add(rowSpec{key: key, name: c.Label, kind: boolRow, inside: !box.stays, value: c.Value, change: keep})
		case api.ToolChoice:
			shape := api.Shape{Kind: api.KindString, Choices: c.Choices}
			f.add(rowSpec{key: key, name: c.Label, kind: choiceRow, inside: !box.stays, value: c.Value, options: optionsFor(shape, c.Value), change: keep})
		case api.ToolButton:
			f.rows = append(f.rows, row{kind: toolButtonRow, key: key, label: c.Label, tool: box.name, control: c.ID, inside: !box.stays})
		case api.ToolMenu:
			var options []fluidui.SelectOption
			for _, o := range c.Choices {
				options = append(options, fluidui.SelectOption{Value: o, Label: o})
			}
			f.rows = append(f.rows, row{kind: toolMenuRow, key: key, label: c.Label, tool: box.name, control: c.ID, options: options, inside: !box.stays})
		case api.ToolRow:
			f.rows = append(f.rows, row{kind: toolSelectRow, key: key, label: c.Label, tool: box.name, selects: c.Name, open: c.Value.Bool, inside: !box.stays})
		case api.ToolText:
			// It is a value, so that the rows stay as they are when it changes.
			f.add(rowSpec{key: place + "text" + elementID(strconv.Itoa(i)), kind: toolTextRow, inside: !box.stays, value: valueOf(c.Label)})
		case api.ToolGroup:
			header := row{kind: sectionRow, key: key, label: c.Label, tool: box.name, control: c.ID, inside: !box.stays}
			name := header.foldName()
			if _, seen := f.m.folded[name]; !seen {
				f.m.folded[name] = c.Folded
			}
			if header.folded = f.m.folded[name]; header.folded {
				folded = c.ID
			}
			f.rows = append(f.rows, header)
		case api.ToolProblem:
			f.rows = append(f.rows, row{kind: problemRow, key: place + "problem" + elementID(strconv.Itoa(i)), label: c.Label})
		}
	}
}

// addToolField adds the row of a field that a tool shows, which can be inside another one.
func (f *form) addToolField(place elementID, box *toolbox, c api.ToolControl, of target) {
	key := place + elementID(c.ID)
	if c.Remembered != "" {
		inner, _ := data.Spot{Value: c.Value}.At(api.Types{}, c.Path)
		now := orStart(inner.Value, data.EmptyOf(c.Shape))
		f.add(rowSpec{
			key: key, name: inWords(c.Label), comment: f.m.comments.Get().Of(api.FieldShape{In: c.In, Name: api.NewFieldName(c.Label)}), kind: kindOfShape(c.Shape), inside: !box.stays, refers: c.Shape.Refers,
			options: optionsFor(c.Shape, now), value: now,
			change: func(v api.Value) error {
				f.m.changeRemembered(box.name, c.ID, v)
				return nil
			},
		})
		return
	}
	path := c.Path
	if of.at.Field.IsSet() {
		path = api.PathTo(of.at.Field).Join(path)
	}
	known, ok := of.all.At(of.types, path)
	if !ok {
		return // the answer is from before the scripts changed
	}
	if box.stays && len(path) == 1 && len(known.Shape.Tools) > 0 {
		on := of.ofField(known.Name)
		on.place = place // the inspector has them too
		f.addTools(known.Shape.Tools, on)
		return
	}
	f.addField(of, path, rowSpec{key: key, inside: !box.stays})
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
		if !ask.call.Tool.IsSet() {
			ask = box.of
		}
		ask.call.Selected = box.selected
		box.held, box.tried = &ask, map[api.FieldName]bool{}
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
		case ask.at.Table.IsSet() && (!use.try || !going):
			m.endTry()
		case use.try && going:
			m.tryFields(box, ask, answer.Changed)
		}
	})
}

// tryFields shows other values for the fields of what a tool is used on. What was tried
// before, and is not among them, goes back.
func (m *workbench) tryFields(box *toolbox, ask toolAsked, changed []api.Field) {
	if field := ask.at.Field; field.IsSet() {
		now := ask.call.Fields
		for _, f := range changed {
			now = data.WithField(slices.Clone(now), f.Name, f.Value)
		}
		changed = []api.Field{{Name: field, Value: api.Value{Kind: api.KindStruct, Fields: now}}}
	}
	if !ask.at.Table.IsSet() {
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
		if !ask.at.Field.IsSet() && box.tried[f.Name] && data.ValueIn(changed, f.Name).Kind == 0 {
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
		if ask.at.Table.IsSet() {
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

// toggleTool shows the controls of a tool, or hides them. The one that was open closes.
func (m *workbench) toggleTool(name toolName) {
	m.mu.Lock()
	was := m.tools.named(name)
	m.tools.closeOpened()
	if was == nil {
		m.tools.open = append(m.tools.open, newToolbox(name, false))
	}
	m.mu.Unlock()
	m.refresh()
}

// closeOpened closes the tool that the user has opened. Call it with the mu of the workbench held.
func (b *toolboxes) closeOpened() {
	b.open = slices.DeleteFunc(b.open, func(o *toolbox) bool { return !o.stays })
	b.looks++
}

// closeTool closes the tool that the user has opened.
func (m *workbench) closeTool() {
	m.mu.Lock()
	m.tools.closeOpened()
	m.mu.Unlock()
	m.refresh()
}

// keepControl remembers what the user has set a control of a tool to.
func (m *workbench) keepControl(name toolName, id api.ControlID, v api.Value) {
	m.mu.Lock()
	if m.tools.kept == nil {
		m.tools.kept = map[toolName][]api.Field{}
	}
	m.tools.kept[name] = data.WithField(slices.Clone(m.tools.kept[name]), api.NewFieldName(string(id)), v)
	m.mu.Unlock()
	m.refresh()
}

// changeRemembered stores what the user has set the field of something remembered to. The
// newest look of the tool has the rest of that.
func (m *workbench) changeRemembered(name toolName, id api.ControlID, v api.Value) {
	m.mu.Lock()
	if box := m.tools.named(name); box != nil {
		if at := slices.IndexFunc(box.look.Controls, func(c api.ToolControl) bool { return c.ID == id }); at >= 0 {
			c := box.look.Controls[at]
			m.tools.remember(box.sharedAs(box.of.at), api.Field{Name: api.NewFieldName(c.Remembered), Value: data.Spot{Value: c.Value}.With(api.Types{}, c.Path, v)})
		}
	}
	m.mu.Unlock()
	m.refresh()
}

// clickTool clicks a button of an open tool.
func (m *workbench) clickTool(name toolName, button api.ControlID) {
	m.mu.Lock()
	box := m.tools.named(name)
	m.mu.Unlock()
	if box != nil {
		m.actTool(box, api.ToolAct{Kind: api.ToolClick, ID: button}, false)
	}
}

// selectRow selects what a row of an open tool is about. In a workbench, the keys are then for
// that, such as the one for Delete.
func (m *workbench) selectRow(tool toolName, name api.MarkName) {
	m.mu.Lock()
	box := m.tools.named(tool)
	m.mu.Unlock()
	if box == nil {
		return
	}
	if box.stays {
		m.focusSurface()
	}
	m.choose(func(other *toolbox) []api.MarkName {
		if other == box {
			return []api.MarkName{name}
		}
		return nil
	})
}

func toolElement(m *workbench, r row) fluidui.Element {
	look := fluidui.Outline
	if r.open {
		look = fluidui.Secondary
	}
	button := fluidui.Button(r.label).ID(string(r.key)).Variant(look).Height(fluidui.Px(rowHeight)).Grow(1).OnClick(func() { m.toggleTool(r.tool) })
	if !r.of.IsSet() {
		return lineOf(r, button)
	}
	return lineOf(r, rowLabel(m, row{label: inWords(r.of), comment: r.comment}), button)
}

func toolMenu(m *workbench, r row) fluidui.Element {
	return lineOf(r, fluidui.NewDropdownMenu(r.label, fluidui.DropdownMenuProps{
		Variant: fluidui.Outline, Options: r.options, OnAction: func(picked string) { m.clickTool(r.tool, api.NewControlID(picked).In(r.control)) },
	}).ID(string(r.key)).Height(fluidui.Px(rowHeight)).Grow(1))
}

func toolButton(m *workbench, r row) fluidui.Element {
	return lineOf(r, fluidui.Button(r.label).ID(string(r.key)).Variant(fluidui.Outline).Height(fluidui.Px(rowHeight)).Grow(1).OnClick(func() { m.clickTool(r.tool, r.control) }))
}

// toolSelect is a row that selects something of a tool.
func toolSelect(m *workbench, r row) fluidui.Element {
	button := wideButton(r.key, r.label, func() { m.selectRow(r.tool, r.selects) }).Checked(r.open)
	button.Widget.Accessibility.Role = fluidui.AccessibilityListItem // which can be selected
	line := lineOf(r, button, fluidui.Text(r.label).Truncate().Grow(1))
	if r.open {
		line = line.Background(paint(fluidui.ColorSecondary))
	}
	return line
}

// toolText is a text of a tool, which can change at any time.
func toolText(r row, f *field) fluidui.Element {
	return lineOf(r, fluidui.Text("").ID(string(r.key)).BindText(f.inputs[0].text).Muted().Truncate().Grow(1))
}

// problemElement shows all of a problem, however long it is.
func problemElement(r row) fluidui.Element {
	return fluidui.FlexRow(fluidui.Text(r.label).ID(string(r.key)).Tone(fluidui.ToneDestructive).Grow(1).Basis(fluidui.Px(0))).Padding(space, 2*space).NoShrink()
}

// toolsOfData returns the tools for the entries of a table. Call it with mu held.
func (m *workbench) toolsOfData(table api.TableName) []api.ToolType {
	if at := slices.IndexFunc(m.types.Data, func(t api.DataType) bool { return t.Name == table }); at >= 0 {
		return m.types.Data[at].Tools
	}
	return nil
}

// toolsOfScript returns the tools for a script. Call it with mu held.
func (m *workbench) toolsOfScript(name api.ScriptName) []api.ToolType {
	if at := slices.IndexFunc(m.types.Scripts, func(t api.ScriptType) bool { return t.Name == name }); at >= 0 {
		return m.types.Scripts[at].Tools
	}
	return nil
}
