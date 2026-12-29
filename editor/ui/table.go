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
		m: m.workbench, id: id, whole: true, entry: fluidui.NewProperty(""), keyTitle: "Key", keyWidth: 90,
		change: func(key, field string, v api.Value) error {
			return m.editData(data.SetField{Table: name.Get(), Key: key, Field: field, Value: v})
		},
		rename: func(key, to string) error { return m.renameEntry(name.Get(), key, to) },
		choose: func(key string) { m.lookAt(name.Get(), key) },
		menu:   m.entryOptions, act: m.act,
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
	return whyReadOnly(t, key) == "" && entryIndex(t, key) >= 0
}

// whyReadOnly says why an entry cannot be changed here, or nothing if it can: its table is
// read-only, or it is open in another window.
func whyReadOnly(t session.Table, key string) string { return cmp.Or(t.ReadOnly, t.Locked[key]) }

// grid returns the one that shows the table that the inspector is about, or nil.
func (m *model) grid() *dataTable {
	switch name := m.table.Get(); {
	case name == "":
		return nil
	case name == m.middle.Get():
		return m.data
	default:
		return m.panelTables[name]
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
