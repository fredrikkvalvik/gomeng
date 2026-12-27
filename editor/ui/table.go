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

// dataTable shows the table that is open, in place of the scene.
type dataTable struct{ *entryGrid }

func newDataTable(m *model) *dataTable {
	return &dataTable{&entryGrid{
		m: m, id: gridID, entry: m.entry, keyTitle: "Key", keyWidth: 90,
		change: func(key, field string, v api.Value) error {
			return m.editData(data.SetField{Table: m.table.Get(), Key: key, Field: field, Value: v})
		},
		rename: func(key, to string) error { return m.renameEntry(m.table.Get(), key, to) },
		menu:   m.entryMenu, act: m.act,
		widths: map[string][]fluidui.DataGridColumnLayout{},
	}}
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
		iconButton("table-back", "arrow-left", "Back", m.goBack),
		fluidui.Text("").ID("table-name").BindText(m.table).Weight(600).NoShrink(),
		gridButtons("table", canAdd, m.hasEntry, m.addEntry, m.duplicateEntry, m.removeEntry, m.moveEntry),
		fluidui.Text("").ID("table-read-only").BindText(readOnly).Muted().Truncate().Grow(1),
	).Gap(space).Padding(space).Align(fluidui.AlignCenter).NoShrink()
	pane := fluidui.FlexColumn(head, line()).ID("table-pane").Grow(1).Basis(fluidui.Px(0)).Width(fluidui.Percent(100)).BindVisible(m.hasTable)
	return d.in(pane, m.opened)
}
