package ui

import (
	"image/color"
	"math"
	"reflect"
	"slices"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

const (
	tableListID = "tables"
	gridID      = "grid"
	gridRowsID  = gridID + "::rows" // the part of a DataGrid that has the focus and scrolls
	keyColumn   = "key"             // no field has this name, because theirs have a capital
	// mostTables is how many types show at once in the list.
	mostTables = 8
)

// tableList is where the user chooses which table to see.
func tableList(m *model) fluidui.Element {
	var view *fluidui.TreeView
	element := fluidui.NewTreeView(fluidui.TreeViewOptions{RowHeight: rowHeight, TextSize: 12, OnSelect: m.openTable}).
		ID(tableListID).Into(&view).NoShrink()
	element = bind(element, m.tables, fluidui.Target[[]session.Table]{
		Name: "tables", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, tables []session.Table) error {
			var nodes []fluidui.TreeNode
			for _, t := range tables {
				nodes = append(nodes, fluidui.TreeNode{ID: t.Name, Text: t.Name, Detail: strconv.Itoa(len(t.Entries)), Muted: t.ReadOnly != ""})
			}
			w.Flex.Height = fluidui.Px(float64(rowHeight * min(len(nodes), mostTables)))
			if err := view.SetTree(nodes, nil); err != nil {
				return err
			}
			return view.Select(m.opened.Get().Name)
		},
	})
	element = bind(element, m.opened, fluidui.Target[session.Table]{
		Name: "opened", OneWay: true,
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, t session.Table) error { return view.Select(t.Name) },
	})
	return fluidui.FlexColumn(
		line(),
		fluidui.FlexRow(fluidui.Text("Data").Weight(600)).Padding(space, 2*space).NoShrink(),
		element,
	).ID("data").NoShrink().Padding(0, 0, space, 0).
		BindVisible(fluidui.Computed(m.tables, func(tables []session.Table) bool { return len(tables) > 0 }))
}

// dataTable shows the table that is open, in place of the scene. It is for the UI
// thread only.
type dataTable struct {
	m       *model
	grid    *fluidui.DataGrid // nil while no table is open
	shown   session.Table
	columns []fluidui.DataGridColumn
	widths  map[string][]fluidui.DataGridColumnLayout // what the user has made of them, by table
}

func (d *dataTable) element() fluidui.Element {
	m := d.m
	readOnly := fluidui.Computed(m.opened, func(t session.Table) string {
		if t.ReadOnly == "" {
			return ""
		}
		return "Read-only: " + t.ReadOnly
	})
	canAdd := fluidui.Computed(m.opened, func(t session.Table) bool { return t.ReadOnly == "" })
	head := fluidui.FlexRow(
		iconButton("table-back", "arrow-left", "Back to the scene", m.closeTable),
		fluidui.Text("").ID("table-name").BindText(m.table).Weight(600).NoShrink(),
		iconButton("table-add", "plus", "Add", m.addEntry).BindEnabled(canAdd),
		iconButton("table-duplicate", "copy", "Duplicate", m.duplicateEntry).BindEnabled(m.hasEntry),
		iconButton("table-delete", "trash", "Delete", m.removeEntry).BindEnabled(m.hasEntry),
		iconButton("table-up", "arrow-up", "Move up", func() { m.moveEntry(-1) }).BindEnabled(m.hasEntry),
		iconButton("table-down", "arrow-down", "Move down", func() { m.moveEntry(1) }).BindEnabled(m.hasEntry),
		fluidui.Text("").ID("table-read-only").BindText(readOnly).Muted().Truncate().Grow(1),
	).Gap(space).Padding(space).Align(fluidui.AlignCenter).NoShrink()
	pane := fluidui.FlexColumn(head, line()).ID("table-pane").Grow(1).Width(fluidui.Percent(100)).BindVisible(m.hasTable)
	pane = bind(pane, m.opened, fluidui.Target[session.Table]{
		Name: "table", OneWay: true,
		Apply: func(ui *fluidui.UI, pane *fluidui.Widget, t session.Table) error { return d.show(ui, pane.ID, t) },
	})
	return bind(pane, m.entry, fluidui.Target[string]{
		Name: "entry", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, string) error { d.selectEntry(); return nil },
	})
}

// show takes over a new version of the open table. A grid keeps its columns, so
// other fields need a new one.
func (d *dataTable) show(ui *fluidui.UI, pane string, t session.Table) error {
	const bodyID = "table-body"
	before := d.shown
	d.shown = t
	if d.grid != nil && t.Name == before.Name && t.ReadOnly == before.ReadOnly && reflect.DeepEqual(t.Fields, before.Fields) {
		d.fill()
		return nil
	}
	if d.grid != nil {
		d.grid = nil
		if err := ui.Remove(bodyID); err != nil {
			return err
		}
	}
	if t.Name == "" {
		return nil
	}
	if err := ui.AddChildTree(pane, d.newGrid(t).ID(bodyID)); err != nil {
		return err
	}
	d.paintOver(ui)
	d.fill()
	return nil
}

// fill shows the entries as they are now. The grid has changed a cell already when
// the user edits it, also if the edit is refused.
func (d *dataTable) fill() {
	d.grid.SetRows(d.rows())
	d.selectEntry()
}

func (d *dataTable) selectEntry() {
	if key := d.m.entry.Get(); d.grid != nil && d.grid.Selected() != key {
		d.grid.Select(key)
	}
}

func (d *dataTable) rows() []fluidui.DataGridRow {
	rows := make([]fluidui.DataGridRow, len(d.shown.Entries))
	for i, e := range d.shown.Entries {
		cells, sorted := []string{e.Key}, []string{e.Key}
		for _, f := range d.shown.Fields {
			value, start := valueIn(e.Fields, f.Name), valueIn(d.shown.Fresh, f.Name)
			cells = append(cells, cellText(f, value))
			sorted = append(sorted, cellText(f, orStart(value, start)))
		}
		rows[i] = fluidui.DataGridRow{ID: e.Key, Cells: cells, SortKeys: sorted}
	}
	return rows
}

// cellText is what a cell says, which is nothing if the value is missing.
func cellText(f api.FieldShape, v api.Value) string {
	kind := kindOfShape(f.Shape)
	switch {
	case v.Kind == 0:
		return ""
	case kind == boolRow && v.Bool:
		return "yes"
	case kind == boolRow:
		return "no"
	case kind == vectorRow && len(v.List) == 2:
		return format(v.List[0]) + ", " + format(v.List[1])
	}
	return textOf(f.Name, kind, v)
}

// newGrid makes a grid with a column for each field.
func (d *dataTable) newGrid(t session.Table) fluidui.Element {
	d.columns = []fluidui.DataGridColumn{{ID: keyColumn, Title: "Key", Width: 90, Muted: true}}
	if t.ReadOnly == "" {
		d.columns[0].Editor = fluidui.DataGridTextEditor
	}
	for _, f := range t.Fields {
		column := columnOf(f)
		if t.ReadOnly == "" {
			d.makeEditable(&column, f)
		}
		d.columns = append(d.columns, column)
	}
	const scrollbar = 10
	width := float64(scrollbar)
	for _, c := range d.columns {
		width += c.Width
	}
	layout := d.widths[t.Name]
	if layout == nil {
		// Without a layout, the grid has no widths until it is first laid out, and
		// a screen reader that asks for them before that crashes the editor.
		layout = []fluidui.DataGridColumnLayout{{ID: keyColumn, Width: d.columns[0].Width}}
	}
	grid := fluidui.NewDataGrid(fluidui.DataGridOptions{
		Columns: d.columns, ColumnLayout: layout,
		RowHeight: rowHeight, FixedRowHeight: true, PageSize: math.MaxInt32, Empty: "There are no entries yet",
		OnSelect:        d.m.entry.Set,
		OnCellCommit:    d.commit,
		OnColumnsChange: d.keepOrder,
	}).ID(gridID).Into(&d.grid).Grow(1).WithBeforeLayout(func(ui *fluidui.UI, _ *fluidui.Widget) {
		if footer, ok := ui.Lookup(gridID + "::footer"); ok {
			footer.Hidden = true // one page has all rows
		}
	})
	menu := fluidui.NewContextMenu(fluidui.ContextMenuProps{OnAction: d.m.act}, grid).ID("table-menu").Grow(1)
	menu.Widget.OptionsAt = func(x, y float64) []fluidui.SelectOption {
		if key := d.entryAt(d.m.ui.Load(), x, y); key != "" {
			d.m.entry.Set(key)
			d.selectEntry()
		}
		return d.m.entryMenu()
	}
	// The grid squeezes its columns when it is narrow, so it is as wide as they need
	// and scrolls in something else.
	return fluidui.ScrollArea(
		fluidui.FlexColumn(menu).Height(fluidui.Percent(100)).MinWidth(fluidui.Px(width)),
	).Grow(1).Width(fluidui.Percent(100))
}

func columnOf(f api.FieldShape) fluidui.DataGridColumn {
	column := fluidui.DataGridColumn{ID: f.Name, Title: f.Name}
	switch kindOfShape(f.Shape) {
	case boolRow:
		column.Width = 50
	case intRow, floatRow:
		column.Width, column.Right = 60, true
	case stringRow, wordsRow:
		column.Width = 130
	default:
		column.Width = 90
	}
	const letter, around = 7, 40 // the title has a grip and an arrow next to it
	column.Width = max(column.Width, float64(len(f.Name)*letter+around))
	return column
}

// makeEditable lets the user edit the cells of a column, if one line is enough for
// that. The form has the rest.
func (d *dataTable) makeEditable(column *fluidui.DataGridColumn, f api.FieldShape) {
	kind := kindOfShape(f.Shape)
	withHint := func(editor fluidui.DataGridCellEditor) fluidui.DataGridCellEditor {
		return func(id, text string) fluidui.Element {
			_, start := d.valueOf(d.grid.Selected(), f.Name)
			return editor(id, text).Placeholder(cellText(f, start))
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
			_, err := parse(f.Name, kind, text)
			d.m.report(err)
			return err
		}
	case boolRow:
		column.Editor = func(string, string) fluidui.Element {
			key := d.grid.Selected()
			on := orStart(d.valueOf(key, f.Name)).Bool
			// The grid is not done with this cell yet.
			d.m.ui.Load().Post(func() { d.set(key, f.Name, api.Value{Kind: api.KindBool, Bool: !on}) })
			return fluidui.Element{} // so no editor opens
		}
	case choiceRow:
		column.Editor = func(id, _ string) fluidui.Element { return d.menuEditor(id, f) }
	}
}

// menuEditor is the menu in a cell. It opens by itself, and choosing ends the edit.
func (d *dataTable) menuEditor(id string, f api.FieldShape) fluidui.Element {
	value, start := d.valueOf(d.grid.Selected(), f.Name)
	menu := fluidui.NewNativeSelect(fluidui.NativeSelectProps{Value: choiceOf(orStart(value, start).String), Options: d.m.optionsFor(f.Shape, value, start)}).ID(id)
	w := menu.Widget
	w.Text = w.Choice // the grid reads it from there
	w.OnEvent = func(event fluidui.Event) {
		if event.Type == fluidui.Change {
			w.Text, _ = event.Value.(string)
			w.OnEvent(fluidui.Event{Type: fluidui.Commit}) // the grid listens to that
		}
	}
	ui := d.m.ui.Load()
	ui.Post(func() {
		if ui.Focused() == id {
			ui.KeyDown(fluidui.KeySpace, false)
			ui.KeyUp(fluidui.KeySpace, false)
		}
	})
	return menu
}

// commit is called with the text of a cell when the user is done with it.
func (d *dataTable) commit(key, column, text string) {
	defer d.fill()
	if column == keyColumn {
		if text != key {
			_ = d.m.renameEntry(d.shown.Name, key, text) // it shows the error
		}
		return
	}
	at := slices.IndexFunc(d.shown.Fields, func(f api.FieldShape) bool { return f.Name == column })
	f := d.shown.Fields[at]
	value, start := d.valueOf(key, column)
	present := orStart(value, start)
	kind := kindOfShape(f.Shape)
	switch {
	case kind == choiceRow:
		if text != choiceOf(present.String) {
			d.set(key, column, chosenValue(text, start))
		}
	case text == cellText(f, value): // nobody has changed it, and it may be rounded
	case text == "":
		d.set(key, column, api.Value{})
	default:
		v, err := changed(column, kind, present, text)
		if err != nil {
			d.m.report(err)
			return
		}
		d.set(key, column, v)
	}
}

func (d *dataTable) set(key, field string, v api.Value) {
	_ = d.m.editData(data.SetField{Table: d.shown.Name, Key: key, Field: field, Value: v}) // it shows the error
}

// valueOf returns a value of an entry, and what counts if there is none.
func (d *dataTable) valueOf(key, field string) (value, start api.Value) {
	if at := entryIndex(d.shown, key); at >= 0 {
		value = valueIn(d.shown.Entries[at].Fields, field)
	}
	return value, valueIn(d.shown.Fresh, field)
}

// keepOrder lets the user change the widths of the columns, but not their order:
// after that, a double click edits another cell than the one below the pointer.
func (d *dataTable) keepOrder(layout []fluidui.DataGridColumnLayout) {
	place := func(l fluidui.DataGridColumnLayout) int {
		return slices.IndexFunc(d.columns, func(c fluidui.DataGridColumn) bool { return c.ID == l.ID })
	}
	slices.SortFunc(layout, func(a, b fluidui.DataGridColumnLayout) int { return place(a) - place(b) })
	d.widths[d.shown.Name] = layout
	d.grid.SetColumnLayout(layout)
}

// entryAt returns the key of the row at a point in the window, or nothing.
func (d *dataTable) entryAt(ui *fluidui.UI, x, y float64) string {
	bounds, _ := ui.Bounds(gridRowsID)
	rows, ok := ui.Lookup(gridRowsID)
	if !ok || !bounds.Contains(x, y) {
		return ""
	}
	visible := d.grid.Visible()
	at := int((y - bounds.Y + rows.ScrollY) / rowHeight)
	if at >= len(visible) {
		return ""
	}
	return visible[at].ID
}

// sorted returns the header that the rows are sorted by, or nothing.
func (d *dataTable) sorted() string {
	if d.grid == nil {
		return ""
	}
	by := d.grid.State().SortColumn
	if at := slices.IndexFunc(d.columns, func(c fluidui.DataGridColumn) bool { return c.ID == by }); at >= 0 {
		return d.columns[at].Title
	}
	return ""
}

// typing says if a cell is being edited.
func (d *dataTable) typing() bool {
	if d.grid == nil {
		return false
	}
	_, _, editing := d.grid.Editing()
	return editing
}

// paintOver draws what a grid has no way to show: greyed starting values where the
// file has none, and marks on what does not fit.
func (d *dataTable) paintOver(ui *fluidui.UI) {
	rows, ok := ui.Lookup(gridRowsID + "::rows")
	if !ok {
		return
	}
	paintRows := rows.Paint
	rows.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		paintRows(r, bounds)
		if d.grid == nil {
			return
		}
		area, ok := ui.Lookup(gridRowsID)
		if !ok {
			return
		}
		visible, layout := d.grid.Visible(), d.grid.ColumnLayout()
		first := max(0, int(area.ScrollY/rowHeight))
		last := min(len(visible), int((area.ScrollY+area.Bounds.H)/rowHeight)+1)
		for i := first; i < last; i++ {
			cell := fluidui.Rect{X: bounds.X, Y: bounds.Y + float64(i*rowHeight), H: rowHeight}
			for j, column := range layout {
				cell.W = column.Width
				d.paintCell(r, cell, visible[i].ID, d.columns[j])
				cell.X += cell.W
			}
		}
	}
}

func (d *dataTable) paintCell(r *fluidui.Renderer, cell fluidui.Rect, key string, column fluidui.DataGridColumn) {
	if d.hasProblem(key, column.ID) {
		r.WithOpacity(0.3, func() { r.Fill(cell, 0, r.Theme.Destructive) })
	}
	if column.ID == keyColumn {
		return
	}
	value, start := d.valueOf(key, column.ID)
	if value.Kind != 0 {
		return
	}
	at := slices.IndexFunc(d.shown.Fields, func(f api.FieldShape) bool { return f.Name == column.ID })
	d.paintHint(r, cell, cellText(d.shown.Fields[at], start), column.Right, r.Theme.MutedForeground)
}

// paintHint writes a text where the grid would have it.
func (d *dataTable) paintHint(r *fluidui.Renderer, cell fluidui.Rect, text string, right bool, ink color.Color) {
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
func (d *dataTable) hasProblem(key, column string) bool {
	return slices.ContainsFunc(d.shown.Problems, func(p data.Problem) bool {
		if p.Key != key {
			return false
		}
		known := len(p.Path) > 0 && slices.ContainsFunc(d.columns, func(c fluidui.DataGridColumn) bool { return c.ID == p.Path[0] })
		return known && p.Path[0] == column || !known && column == keyColumn
	})
}
