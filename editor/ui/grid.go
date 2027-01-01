package ui

import (
	"fmt"
	"image/color"
	"math"
	"reflect"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// keyColumn is the first one. No field has this name, because theirs have a capital.
const keyColumn api.FieldName = "key"

// entryGrid shows entries as rows that can be edited: those of the open table, or
// what one of them has a list of. It is for the UI thread only.
type entryGrid struct {
	m     *workbench
	id    elementID                       // of the DataGrid
	entry *fluidui.Property[api.EntryKey] // the selected one

	keyTitle string
	keyWidth float64
	// These make an edit, or show why that is not possible.
	change func(key api.EntryKey, field api.FieldName, v api.Value) error
	rename func(key, to api.EntryKey) error // nil if the keys are not the user's
	choose func(key api.EntryKey)           // what a click on an entry does; nil to only select it

	about func(key api.EntryKey) thing // what commands are about if this has the focus; the key can be empty
	// place returns the entry that a cell is in, and the path from there to its value; nil if no
	// cell refers to anything.
	place func(key api.EntryKey, field api.FieldName) (session.Place, api.FieldPath)

	grid    *fluidui.DataGrid // nil while there is no table
	shown   session.Table
	columns []fluidui.DataGridColumn
	widths  map[api.TableName][]fluidui.DataGridColumnLayout // what the user has made of them
	tried   triedColor
}

// triedColor is the color that a cell shows while the user drags in the picker for it.
type triedColor struct {
	key   api.EntryKey
	field api.FieldName
	color api.HexColor
}

// rowsID is the part of the DataGrid that has the focus and scrolls.
func (g *entryGrid) rowsID() elementID { return g.id + "::rows" }

// cellsID is what FluidUI calls the part in there that has all rows.
func (g *entryGrid) cellsID() string { return string(g.rowsID() + "::rows") }

// in puts the grid of a table at the end of a pane, and keeps both the same.
func (g *entryGrid) in(pane fluidui.Element, table fluidui.Ref[session.Table]) fluidui.Element {
	pane = bind(pane, table, fluidui.Target[session.Table]{
		Name: "table", OneWay: true,
		Apply: func(ui *fluidui.UI, pane *fluidui.Widget, t session.Table) error { return g.show(ui, pane.ID, t) },
	})
	return bind(pane, g.entry, fluidui.Target[api.EntryKey]{
		Name: "entry", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, api.EntryKey) error { g.selectEntry(); return nil },
	})
}

// show takes over a new version of the table. A grid keeps its columns, so
// other fields need a new one.
func (g *entryGrid) show(ui *fluidui.UI, pane string, t session.Table) error {
	bodyID := string(g.id + "-body")
	before := g.shown
	g.shown = t
	if g.grid != nil && t.Name == before.Name && t.ReadOnly == before.ReadOnly && reflect.DeepEqual(t.Fields, before.Fields) {
		g.fill()
		return nil
	}
	if g.grid != nil {
		g.grid = nil
		if err := ui.Remove(bodyID); err != nil {
			return err
		}
	}
	if !t.Name.IsSet() {
		return nil
	}
	if err := ui.AddChildTree(pane, g.newGrid(t).ID(bodyID)); err != nil {
		return err
	}
	g.paintOver(ui)
	g.fill()
	return nil
}

// fill shows the entries as they are now. The grid has changed a cell already when
// the user edits it, also if the edit is refused.
func (g *entryGrid) fill() {
	g.grid.Select("") // the grid crashes if the selected row was the last and is gone
	g.grid.SetRows(g.rows())
	g.selectEntry()
}

// pick is for when the user selects an entry.
func (g *entryGrid) pick(key api.EntryKey) {
	g.entry.Set(key)
	if g.choose != nil {
		g.choose(key)
	}
}

// selected returns the entry whose row has the focus, which the DataGrid knows first.
func (g *entryGrid) selected() api.EntryKey { return api.NewEntryKey(g.grid.Selected()) }

func (g *entryGrid) selectEntry() {
	if key := g.entry.Get(); g.grid != nil && g.selected() != key {
		g.grid.Select(string(key))
	}
}

func (g *entryGrid) rows() []fluidui.DataGridRow {
	rows := make([]fluidui.DataGridRow, len(g.shown.Entries))
	for i, e := range g.shown.Entries {
		id := string(e.Key)
		cells, sorted := []string{id}, []string{id}
		for _, f := range g.shown.Fields {
			value, start := data.ValueIn(e.Fields, f.Name), data.ValueIn(g.shown.Fresh, f.Name)
			value = filledIn(value, start)
			cells = append(cells, g.cellText(f, value))
			sorted = append(sorted, g.cellText(f, orStart(value, start)))
		}
		rows[i] = fluidui.DataGridRow{ID: id, Cells: cells, SortKeys: sorted}
	}
	return rows
}

// cellText is what a cell says, which is nothing if the value is missing.
func (g *entryGrid) cellText(f api.FieldShape, v api.Value) string {
	kind := kindOfShape(f.Shape)
	_, hasBlocks := blockShape(f.Shape)
	switch {
	case v.Kind == 0:
		return ""
	case hasBlocks:
		return blockNames(v)
	case kind == referenceRow:
		return g.m.titleOf(assetIn(f.Shape.Refers, v.String))
	case kind == boolRow && v.Bool:
		return "yes"
	case kind == boolRow:
		return "no"
	case kind.numbers() > 0 && len(v.List) == kind.numbers():
		return strings.Trim(format(v), "[]")
	}
	return textOf(inWords(f.Name), kind, v)
}

// newGrid makes a grid with a column for each field.
func (g *entryGrid) newGrid(t session.Table) fluidui.Element {
	g.columns = []fluidui.DataGridColumn{{ID: string(keyColumn), Title: g.keyTitle, Width: g.keyWidth, Muted: true}}
	if t.ReadOnly == "" && g.rename != nil {
		g.columns[0].Editor = fluidui.DataGridTextEditor
	}
	for _, f := range t.Fields {
		column := columnOf(f)
		if t.ReadOnly == "" {
			g.makeEditable(&column, f)
		}
		g.columns = append(g.columns, column)
	}
	for i, column := range g.columns {
		if column.Editor != nil {
			g.columns[i].Editor = func(id, text string) fluidui.Element {
				if g.isLocked(g.selected(), api.NewFieldName(column.ID)) {
					return fluidui.Element{} // so no editor opens
				}
				return column.Editor(id, text)
			}
		}
	}
	const scrollbar = 10
	width := float64(scrollbar)
	for _, c := range g.columns {
		width += c.Width
	}
	layout := g.widths[t.Name]
	if layout == nil {
		// Without a layout, the grid has no widths until it is first laid out, and
		// a screen reader that asks for them before that crashes the editor.
		layout = []fluidui.DataGridColumnLayout{{ID: g.columns[0].ID, Width: g.columns[0].Width}}
	}
	grid := fluidui.NewDataGrid(fluidui.DataGridOptions{
		Columns: g.columns, ColumnLayout: layout,
		RowHeight: rowHeight, FixedRowHeight: true, PageSize: math.MaxInt32, Empty: "There are no entries yet",
		OnSelect:        func(id string) { g.pick(api.NewEntryKey(id)) },
		OnCellCommit:    func(id, column, text string) { g.commit(api.NewEntryKey(id), column, text) },
		OnColumnsChange: g.keepOrder,
	}).ID(string(g.id)).Into(&g.grid).Grow(1).WithBeforeLayout(func(ui *fluidui.UI, _ *fluidui.Widget) {
		if footer, ok := ui.Lookup(string(g.id + "::footer")); ok {
			footer.Hidden = true // one page has all rows
		}
	})
	withTitles := fluidui.FlexColumn(append([]fluidui.Element{grid}, g.titles(t.Fields)...)...).Grow(1).Width(fluidui.Percent(100))
	menu := g.m.commandMenu(g.id+"-menu", withTitles, func(x, y float64) thing {
		key := g.entryAt(g.m.ui.Load(), x, y)
		if key.IsSet() {
			g.pick(key)
			g.selectEntry()
		}
		return g.about(key)
	})
	// The grid squeezes its columns when it is narrow, so it is as wide as they need
	// and scrolls in something else.
	return fluidui.ScrollArea(
		fluidui.FlexColumn(menu).Height(fluidui.Percent(100)).MinWidth(fluidui.Px(width)),
	).Grow(1).Width(fluidui.Percent(100))
}

func columnOf(f api.FieldShape) fluidui.DataGridColumn {
	column := fluidui.DataGridColumn{ID: string(f.Name), Title: inWords(f.Name)}
	if f.Name == valueColumn {
		column.Title = "Value"
	}
	switch kindOfShape(f.Shape) {
	case boolRow:
		column.Width = 50
	case intRow, floatRow:
		column.Width, column.Right = 60, true
	case stringRow, wordsRow:
		column.Width = 130
	case colorRow:
		column.Width = 120
	default:
		column.Width = 90
	}
	const letter, around = 7, 40 // the title has a grip and an arrow next to it
	column.Width = max(column.Width, float64(len(column.Title)*letter+around))
	return column
}

// fitsCell says if all that one does with a value of a shape can be done in a cell.
func fitsCell(shape api.Shape) bool {
	switch kindOfShape(shape) {
	case stringRow, wordsRow, intRow, floatRow, boolRow, choiceRow, referenceRow, colorRow:
		return true
	default:
	}
	return false
}

// makeEditable lets the user edit the cells of a column, if one line is enough for
// that. The form has the rest.
func (g *entryGrid) makeEditable(column *fluidui.DataGridColumn, f api.FieldShape) {
	kind := kindOfShape(f.Shape)
	withHint := func(editor fluidui.DataGridCellEditor) fluidui.DataGridCellEditor {
		return func(id, text string) fluidui.Element {
			_, start := g.valueOf(g.selected(), f.Name)
			return editor(id, text).Placeholder(g.cellText(f, start))
		}
	}
	switch kind {
	case stringRow, wordsRow:
		column.Editor = withHint(fluidui.DataGridTextEditor)
	case intRow, floatRow:
		column.Editor = withHint(fluidui.DataGridNumberEditor)
		column.Validate = func(text string) error {
			if text == "" {
				return nil // it takes the value away
			}
			_, err := parse(inWords(f.Name), kind, text)
			g.m.report(err)
			return err
		}
	case boolRow:
		column.Editor = func(string, string) fluidui.Element {
			key := g.selected()
			on := orStart(g.valueOf(key, f.Name)).Bool
			// The grid is not done with this cell yet.
			g.m.ui.Load().Post(func() { g.set(key, f.Name, api.Value{Kind: api.KindBool, Bool: !on}) })
			return fluidui.Element{} // so no editor opens
		}
	case choiceRow:
		column.Editor = func(id, _ string) fluidui.Element { return g.menuEditor(id, f) }
	case referenceRow:
		column.Editor = func(string, string) fluidui.Element {
			key := g.selected()
			g.m.ui.Load().Post(func() { g.chooseFor(key, f) })
			return fluidui.Element{} // so no editor opens
		}
	case colorRow:
		column.Editor = func(string, string) fluidui.Element {
			key := g.selected()
			g.m.ui.Load().Post(func() { g.pickColor(key, f.Name) })
			return fluidui.Element{} // so no editor opens
		}
	default:
	}
}

// pickColor opens the picker for a cell.
func (g *entryGrid) pickColor(key api.EntryKey, field api.FieldName) {
	g.m.colors.ask(colorSpot{
		optional: true, focus: g.rowsID(),
		bounds: func(ui *fluidui.UI) (fluidui.Rect, bool) {
			cell, ok := g.cellAt(ui, key, field)
			return swatchIn(cell), ok && !g.isLocked(key, field)
		},
		value:  func() (value, start api.Value) { return g.valueOf(key, field) },
		change: func(v api.Value) error { return g.change(key, field, v) },
		try:    func(c api.HexColor) { g.tried = triedColor{key, field, c} },
		tried:  func() { g.tried = triedColor{} },
	})
}

// cellAt returns where a cell is in the window, or false if it is not there.
func (g *entryGrid) cellAt(ui *fluidui.UI, key api.EntryKey, field api.FieldName) (fluidui.Rect, bool) {
	rows, ok := ui.Bounds(g.cellsID())
	if g.grid == nil || !ok || !ui.Visible(string(g.rowsID())) {
		return fluidui.Rect{}, false
	}
	row := slices.IndexFunc(g.grid.Visible(), func(r fluidui.DataGridRow) bool { return r.ID == string(key) })
	cell := fluidui.Rect{X: rows.X, Y: rows.Y + float64(row*rowHeight), H: rowHeight}
	for _, column := range g.grid.ColumnLayout() {
		cell.W = column.Width
		if column.ID == string(field) {
			return cell, row >= 0
		}
		cell.X += cell.W
	}
	return fluidui.Rect{}, false
}

// chooseFor lets the user choose what a cell refers to.
func (g *entryGrid) chooseFor(key api.EntryKey, f api.FieldShape) {
	value, start := g.valueOf(key, f.Name)
	kind := f.Shape.Refers
	ask := choice{title: inWords(f.Name), now: assetIn(kind, orStart(value, start).String), take: func(name api.RefName) { g.set(key, f.Name, chosenValue(kind.Value(name), start)) }}
	if at, path := g.place(key, f.Name); at.Table.IsSet() && kind.Table.IsSet() {
		ask.add = func() { g.m.addReferred(at, path, kind.Table) }
	}
	g.m.picker.ask(ask)
}

// menuEditor is the menu in a cell. It opens by itself, and choosing ends the edit.
func (g *entryGrid) menuEditor(id string, f api.FieldShape) fluidui.Element {
	value, start := g.valueOf(g.selected(), f.Name)
	menu := fluidui.NewNativeSelect(fluidui.NativeSelectProps{Value: choiceOf(orStart(value, start).String), Options: optionsFor(f.Shape, value, start)}).ID(id)
	w := menu.Widget
	w.Text = w.Choice // the grid reads it from there
	w.OnEvent = func(event fluidui.Event) {
		if event.Type == fluidui.Change {
			w.Text, _ = event.Value.(string)
			w.OnEvent(fluidui.Event{Type: fluidui.Commit}) // the grid listens to that
		}
	}
	ui := g.m.ui.Load()
	ui.Post(func() {
		if ui.Focused() == id {
			ui.KeyDown(fluidui.KeySpace, false)
			ui.KeyUp(fluidui.KeySpace, false)
		}
	})
	return menu
}

// commit is called with the text of a cell when the user is done with it.
func (g *entryGrid) commit(key api.EntryKey, columnID, text string) {
	defer g.fill()
	column := api.NewFieldName(columnID)
	if column == keyColumn {
		if to := api.NewEntryKey(text); to != key {
			_ = g.rename(key, to) // it shows the error
		}
		return
	}
	at := slices.IndexFunc(g.shown.Fields, func(f api.FieldShape) bool { return f.Name == column })
	f := g.shown.Fields[at]
	value, start := g.valueOf(key, column)
	present := orStart(value, start)
	kind := kindOfShape(f.Shape)
	switch {
	case kind == choiceRow:
		if text != choiceOf(present.String) {
			g.set(key, column, chosenValue(valueOf(textOfChoice(text)), start))
		}
	case text == g.cellText(f, value): // nobody has changed it, and it may be rounded
	case text == "":
		g.set(key, column, api.Value{})
	default:
		v, err := changed(columnID, kind, present, text)
		if err != nil {
			g.m.report(err)
			return
		}
		g.set(key, column, v)
	}
}

func (g *entryGrid) set(key api.EntryKey, field api.FieldName, v api.Value) {
	_ = g.change(key, field, v) // it shows the error
}

// valueOf returns a value of an entry, and what counts if there is none.
func (g *entryGrid) valueOf(key api.EntryKey, field api.FieldName) (value, start api.Value) {
	if at := data.EntryIndex(g.shown.Entries, key); at >= 0 {
		value = data.ValueIn(g.shown.Entries[at].Fields, field)
	}
	return value, data.ValueIn(g.shown.Fresh, field)
}

// keepOrder lets the user change the widths of the columns, but not their order:
// after that, a double click edits another cell than the one below the pointer.
func (g *entryGrid) keepOrder(layout []fluidui.DataGridColumnLayout) {
	place := func(l fluidui.DataGridColumnLayout) int {
		return slices.IndexFunc(g.columns, func(c fluidui.DataGridColumn) bool { return c.ID == l.ID })
	}
	slices.SortFunc(layout, func(a, b fluidui.DataGridColumnLayout) int { return place(a) - place(b) })
	g.widths[g.shown.Name] = layout
	g.grid.SetColumnLayout(layout)
}

// entryAt returns the key of the row at a point in the window, or nothing.
func (g *entryGrid) entryAt(ui *fluidui.UI, x, y float64) api.EntryKey {
	bounds, _ := ui.Bounds(string(g.rowsID()))
	rows, ok := ui.Lookup(string(g.rowsID()))
	if !ok || !bounds.Contains(x, y) {
		return api.NoKey
	}
	visible := g.grid.Visible()
	at := int((y - bounds.Y + rows.ScrollY) / rowHeight)
	if at >= len(visible) {
		return api.NoKey
	}
	return api.NewEntryKey(visible[at].ID)
}

// mayMove says if the rows are in their own order, so that moving one makes sense.
// Otherwise it shows why not.
func (g *entryGrid) mayMove() bool {
	by := g.grid.State().SortColumn
	at := slices.IndexFunc(g.columns, func(c fluidui.DataGridColumn) bool { return c.ID == by })
	if at < 0 {
		return true
	}
	g.m.report(fmt.Errorf("the table is sorted by %s, so nothing in it can be moved; click that header until its arrow is gone", g.columns[at].Title))
	return false
}

// isLocked says if a cell belongs to an entry that is open in another window. What a list
// refers to is not in that entry.
func (g *entryGrid) isLocked(key api.EntryKey, column api.FieldName) bool {
	return column != refersColumn && g.shown.Locked[key] != ""
}

// typing says if a cell is being edited.
func (g *entryGrid) typing() bool {
	if g.grid == nil {
		return false
	}
	_, _, editing := g.grid.Editing()
	return editing
}

// paintOver draws what a grid has no way to show: greyed starting values where the
// file has none, and marks on what does not fit.
func (g *entryGrid) paintOver(ui *fluidui.UI) {
	rows, ok := ui.Lookup(g.cellsID())
	if !ok {
		return
	}
	paintRows := rows.Paint
	rows.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		paintRows(r, bounds)
		if g.grid == nil {
			return
		}
		area, ok := ui.Lookup(string(g.rowsID()))
		if !ok {
			return
		}
		visible, layout := g.grid.Visible(), g.grid.ColumnLayout()
		first := max(0, int(area.ScrollY/rowHeight))
		last := min(len(visible), int((area.ScrollY+area.Bounds.H)/rowHeight)+1)
		for i := first; i < last; i++ {
			cell := fluidui.Rect{X: bounds.X, Y: bounds.Y + float64(i*rowHeight), H: rowHeight}
			for j, column := range layout {
				cell.W = column.Width
				g.paintCell(r, cell, api.NewEntryKey(visible[i].ID), g.columns[j])
				cell.X += cell.W
			}
		}
	}
}

func (g *entryGrid) paintCell(r *fluidui.Renderer, cell fluidui.Rect, key api.EntryKey, column fluidui.DataGridColumn) {
	field := api.NewFieldName(column.ID)
	at := slices.IndexFunc(g.shown.Fields, func(f api.FieldShape) bool { return f.Name == field })
	value, start := g.valueOf(key, field)
	if g.hasProblem(key, field) {
		r.WithOpacity(0.3, func() { r.Fill(cell, 0, r.Theme.Destructive) })
	}
	if g.isLocked(key, field) {
		defer r.WithOpacity(0.5, func() { r.Fill(cell, 0, r.Theme.Background) }) // which fades what is in it
	}
	if at >= 0 && kindOfShape(g.shown.Fields[at].Shape) == colorRow {
		g.paintColor(r, swatchIn(cell), key, field)
	}
	if at < 0 || value.Kind != 0 {
		return
	}
	g.paintHint(r, cell, g.cellText(g.shown.Fields[at], start), column.Right, r.Theme.MutedForeground)
}

// paintColor shows the color of a cell, greyed if it is a starting value.
func (g *entryGrid) paintColor(r *fluidui.Renderer, box fluidui.Rect, key api.EntryKey, field api.FieldName) {
	value, start := g.valueOf(key, field)
	switch {
	case g.tried.key == key && g.tried.field == field:
		paintSwatch(r, box, g.tried.color)
	case value.Kind == 0 && start.String != "":
		r.WithOpacity(0.5, func() { paintSwatch(r, box, colorOf(start)) })
	default:
		paintSwatch(r, box, colorOf(value))
	}
}

// paintHint writes a text where the grid would have it.
func (g *entryGrid) paintHint(r *fluidui.Renderer, cell fluidui.Rect, text string, right bool, ink color.Color) {
	const size, weight = 12, 400
	const before, after = 8, 6
	at := cell
	at.X += before
	if right {
		width, _ := r.Measure(text, size, weight)
		at.X = cell.X + cell.W - after - width
	}
	inside := fluidui.Rect{X: cell.X, Y: cell.Y, W: cell.W - after, H: cell.H}
	r.WithOpacity(0.6, func() {
		r.Clip(inside, 0, func() { r.Text(at, text, size, weight, ink, false) })
	})
}

// hasProblem says if something in a cell does not fit. A problem that is about no
// column marks the key.
func (g *entryGrid) hasProblem(key api.EntryKey, column api.FieldName) bool {
	return slices.ContainsFunc(g.shown.Problems, func(p data.Problem) bool {
		if p.Key != key {
			return false
		}
		at := p.Path.First()
		known := at.IsSet() && slices.ContainsFunc(g.columns, func(c fluidui.DataGridColumn) bool { return c.ID == string(at) })
		return known && at == column || !known && column == keyColumn
	})
}

// gridButtons are above a grid that shows a list.
func gridButtons[T any](g *entryGrid, id elementID, list fluidui.Ref[T]) fluidui.Element {
	button := buttonsFor(g.m, list, g.entry, g.about)
	return fluidui.FlexRow(
		button(id+"-add", lucide.Plus, "Add", addVerb.id),
		button(id+"-duplicate", lucide.Copy, "Duplicate", duplicateVerb.id),
		button(id+"-delete", lucide.Trash, "Delete", deleteVerb.id),
		button(id+"-up", lucide.ArrowUp, "Move up", moveUpVerb.id),
		button(id+"-down", lucide.ArrowDown, "Move down", moveDownVerb.id),
	).Gap(space).NoShrink()
}
