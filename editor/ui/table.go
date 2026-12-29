package ui

import (
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

const (
	tableListID = "tables"
	gridID      = "grid"
	// mostTables is how many types show at once in the list.
	mostTables = 8
)

// tableList is where the user chooses which table to see.
func tableList(m *model) fluidui.Element {
	var view *fluidui.TreeView
	element := fluidui.NewTreeView(fluidui.TreeViewOptions{RowHeight: rowHeight, TextSize: 12, OnSelect: func(name string) {
		m.visited = nil
		m.openTable(name)
	}}).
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

// dataTable shows a table of data, in the middle or in a panel. It has a selected entry of
// its own. What the user clicks is what the inspector shows and actions are about: see
// model.lookAt.
type dataTable struct {
	*entryGrid
	name   *fluidui.Property[string]
	opened fluidui.Ref[session.Table] // without a name if there is none
}

func newDataTable(m *model, id string, name *fluidui.Property[string]) *dataTable {
	d := &dataTable{name: name, opened: fluidui.Computed2(m.tables, name, tableIn), entryGrid: &entryGrid{
		m: m, id: id, entry: fluidui.NewProperty(""), keyTitle: "Key", keyWidth: 90,
		change: func(key, field string, v api.Value) error {
			return m.editData(data.SetField{Table: name.Get(), Key: key, Field: field, Value: v})
		},
		rename: func(key, to string) error { return m.renameEntry(name.Get(), key, to) },
		choose: func(key string) { m.lookAt(name.Get(), key) },
		menu:   m.entryMenu, act: m.act,
		widths: map[string][]fluidui.DataGridColumnLayout{},
	}}
	if name.Get() != "" && name.Get() == m.table.Get() {
		d.entry.Set(m.entry.Get())
	}
	return d
}

// controls are the buttons above the table. They are about this one, also if the user has
// clicked something else since.
func (d *dataTable) controls(id string) []fluidui.Element {
	m := d.m
	readOnly := fluidui.Computed(d.opened, func(t session.Table) string {
		if t.ReadOnly == "" {
			return ""
		}
		return "Read-only: " + t.ReadOnly
	})
	canAdd := fluidui.Computed(d.opened, func(t session.Table) bool { return t.ReadOnly == "" })
	hasOne := fluidui.Computed2(d.opened, d.entry, canEditEntry)
	here := func(do func()) func() {
		return func() {
			m.lookAt(d.name.Get(), d.entry.Get())
			do()
		}
	}
	return []fluidui.Element{
		fluidui.Text("").ID(id + "-read-only").BindText(readOnly).Muted().Truncate(),
		gridButtons(id, canAdd, hasOne, here(m.addEntry), here(m.duplicateEntry), here(m.removeEntry), func(by int) { here(func() { m.moveEntry(by) })() }),
	}
}

func (d *dataTable) element() fluidui.Element { return d.in(fluidui.FlexColumn(), d.opened) }

func canEditEntry(t session.Table, key string) bool {
	return t.ReadOnly == "" && entryIndex(t, key) >= 0
}

// lookAt makes an entry what the inspector shows, or the scene if there is no table.
func (m *model) lookAt(table, key string) {
	m.table.Set(table)
	m.entry.Set(key)
}

// grid returns the one that shows the table that the inspector is about, or nil.
func (m *model) grid() *dataTable {
	switch name := m.table.Get(); {
	case name == "":
		return nil
	case name == m.middle.Get():
		return m.data
	default:
		return m.panels.tables[name]
	}
}

// followEntry selects the entry that the inspector is about.
func (m *model) followEntry() {
	if d := m.grid(); d != nil {
		d.entry.Set(m.entry.Get())
	}
}

// tableInMiddle shows the open table in place of the scene.
func tableInMiddle(m *model) fluidui.Element {
	head := fluidui.FlexRow(append([]fluidui.Element{
		iconButton("table-back", "arrow-left", "Back", m.goBack),
		fluidui.Text("").ID("table-name").BindText(m.middle).Weight(600).NoShrink(),
		fluidui.FlexRow().Grow(1),
	}, m.data.controls("table")...)...).Gap(space).Padding(space).Align(fluidui.AlignCenter).NoShrink()
	return fluidui.FlexColumn(head, line(), m.data.element().Grow(1).Basis(fluidui.Px(0)).Width(fluidui.Percent(100))).
		ID("table-pane").Grow(1).Basis(fluidui.Px(0)).Width(fluidui.Percent(100)).BindVisible(m.tableInMiddle)
}
