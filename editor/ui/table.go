package ui

import (
	"cmp"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

const (
	gridID = "grid"
)

// dataTable shows a table of data, in the middle or in a panel. It has a selected entry of
// its own. What the user clicks is what the inspector shows and commands are about: see
// model.lookAt.
type dataTable struct {
	*entryGrid
	m      *model
	name   *fluidui.Property[string]
	opened fluidui.Ref[session.Table] // without a name if there is none
}

func newDataTable(m *model, id string, name *fluidui.Property[string]) *dataTable {
	d := &dataTable{m: m, name: name, opened: fluidui.Computed2(m.tables, name, tableIn), entryGrid: &entryGrid{
		m: m.workbench, id: id, entry: fluidui.NewProperty(""), keyTitle: "Key", keyWidth: 90,
		change: func(key string, field api.FieldName, v api.Value) error {
			return m.editData(data.SetField{Table: name.Get(), Key: key, Field: field, Value: v})
		},
		rename: func(key, to string) error { return m.renameEntry(name.Get(), key, to) },
		choose: func(key string) { m.lookAt(name.Get(), key) },
		about:  func(key string) thing { return m.entryOf(name.Get(), key) },
		place: func(key string, field api.FieldName) (session.Place, []string) {
			return session.Place{Table: name.Get(), Key: key}, []string{string(field)}
		},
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
	readOnly := fluidui.Computed(d.opened, func(t session.Table) string {
		if t.ReadOnly == "" {
			return ""
		}
		return "Read-only: " + t.ReadOnly
	})
	return []fluidui.Element{
		fluidui.Text("").ID(id + "-read-only").BindText(readOnly).Muted().Truncate(),
		gridButtons(d.entryGrid, id, d.opened),
	}
}

func (d *dataTable) element() fluidui.Element { return d.in(fluidui.FlexColumn(), d.opened) }

// whyReadOnly says why an entry cannot be changed here, or nothing if it can: its table is
// read-only, or it is open in another window.
func whyReadOnly(t session.Table, key string) string { return cmp.Or(t.ReadOnly, t.Locked[key]) }

// showing returns what shows a table, or nil.
func (m *model) showing(table string) *dataTable {
	if table != "" && table == m.middle.Get() {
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
	return bind(pane, m.middle, fluidui.Target[string]{
		Name: "name", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, table string) error {
			w.Accessibility = &fluidui.AccessibilityOptions{Label: &table}
			return nil
		},
	})
}
