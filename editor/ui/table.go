package ui

import (
	"cmp"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

const (
	gridID         elementID = "grid"
	tableButtonsID elementID = "table"
)

// dataTable shows a table of data, in the middle or in a panel. It has a selected entry of
// its own. What the user clicks is what the inspector shows and commands are about: see
// model.lookAt.
type dataTable struct {
	*entryGrid
	m      *model
	name   *fluidui.Property[api.TableName]
	opened fluidui.Ref[session.Table] // without a name if there is none
}

func newDataTable(m *model, id elementID, name *fluidui.Property[api.TableName]) *dataTable {
	in := func(key api.EntryKey) api.DataID { return api.DataID{Table: name.Get(), Key: key} }
	d := &dataTable{m: m, name: name, opened: fluidui.Computed2(m.tables, name, tableIn), entryGrid: &entryGrid{
		m: m.workbench, id: id, entry: fluidui.NewProperty(api.NoKey), keyTitle: "Key", keyWidth: 90,
		change: func(key api.EntryKey, field api.FieldName, v api.Value) error {
			return m.editData(data.SetField{Table: name.Get(), Key: key, Field: field, Value: v})
		},
		rename: func(key, to api.EntryKey) error { return m.renameEntry(in(key), to) },
		choose: func(key api.EntryKey) { m.lookAt(in(key)) },
		about:  func(key api.EntryKey) thing { return m.entryOf(in(key)) },
		place: func(key api.EntryKey, field api.FieldName) (session.Place, api.FieldPath) {
			return session.Place{DataID: in(key)}, api.PathTo(field)
		},
		widths: map[api.TableName][]fluidui.DataGridColumnLayout{},
	}}
	if name.Get().IsSet() && name.Get() == m.table.Get() {
		d.entry.Set(m.entry.Get())
	}
	return d
}

// controls are the buttons above the table. They are about this one, also if the user has
// clicked something else since.
func (d *dataTable) controls(id elementID) []fluidui.Element {
	readOnly := fluidui.Computed(d.opened, func(t session.Table) string {
		if t.ReadOnly == "" {
			return ""
		}
		return "Read-only: " + t.ReadOnly
	})
	return []fluidui.Element{
		fluidui.Text("").ID(string(id + "-read-only")).BindText(readOnly).Muted().Truncate(),
		gridButtons(d.entryGrid, id, d.opened),
	}
}

func (d *dataTable) element() fluidui.Element { return d.in(fluidui.FlexColumn(), d.opened) }

// whyReadOnly says why an entry cannot be changed here, or nothing if it can: its table is
// read-only, or it is open in another window.
func whyReadOnly(t session.Table, key api.EntryKey) string { return cmp.Or(t.ReadOnly, t.Locked[key]) }

// showing returns what shows a table, or nil.
func (m *model) showing(table api.TableName) *dataTable {
	if table.IsSet() && table == m.middle.Get() {
		return m.data
	}
	return m.panelTables[table]
}

// followEntry selects the entry that the inspector is about.
func (m *model) followEntry() {
	if d := m.showing(m.table.Get()); d != nil {
		d.entry.Set(m.entry.Get())
	}
}

// tableInMiddle shows the open table in place of the scene.
func tableInMiddle(m *model) fluidui.Element {
	pane := fluidui.FlexColumn(m.data.element().Grow(1).Basis(fluidui.Px(0)).Width(fluidui.Percent(100))).
		ID("table-pane").Grow(1).Basis(fluidui.Px(0)).Width(fluidui.Percent(100)).BindVisible(m.tableInMiddle)
	return bind(pane, m.middle, fluidui.Target[api.TableName]{
		Name: "name", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, table api.TableName) error {
			w.Accessibility = &fluidui.AccessibilityOptions{Label: new(string(table))}
			return nil
		},
	})
}
