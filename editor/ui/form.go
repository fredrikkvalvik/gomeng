package ui

import (
	"fmt"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// form collects the rows of the inspector. Use it with the model's mu held.
type form struct {
	m        *model
	readOnly bool
	rows     []row
	folded   bool // the part that is being added
}

// rowSpec is what a form needs to know for the row of a field.
type rowSpec struct {
	key      string // different for every field of everything there is
	name     string
	kind     rowKind
	options  []fluidui.SelectOption // for a choiceRow
	value    api.Value
	optional bool // the value can be missing, and then start counts
	start    api.Value
	change   func(api.Value) error // see field
}

func (f *form) add(spec rowSpec) {
	r := row{kind: spec.kind, label: spec.name, options: spec.options}
	if f.readOnly {
		r.kind, r.options = readOnlyRow, nil
	}
	// With the kind in the key, a field that changes type gets a new row.
	r.key = fmt.Sprintf("%s/%d", spec.key, r.kind)
	behind := f.m.fields[r.key]
	if behind == nil {
		behind = newField(f.m, spec.name, r.kind, spec.optional, spec.change)
		f.m.fields[r.key] = behind
	}
	behind.show(spec.value, spec.start)
	if !f.folded {
		f.rows = append(f.rows, r)
	}
}

// header begins a new part, which the user can fold.
func (f *form) header(r row) {
	f.folded = f.m.folded[r.label]
	r.kind, r.folded, r.readOnly = headerRow, f.folded, f.readOnly
	f.rows = append(f.rows, r)
}

// showEntry updates the fields of the selected entry and returns its rows. Call it
// with mu held.
func (m *model) showEntry(t session.Table) []row {
	key := m.entry.Get()
	at := entryIndex(t, key)
	if at < 0 {
		return nil
	}
	f := &form{m: m, readOnly: t.ReadOnly != ""}
	place := "data/" + t.Name + "/" + key
	f.add(rowSpec{key: place, name: "Key", kind: stringRow, value: api.Value{Kind: api.KindString, String: key}, change: func(v api.Value) error {
		return m.renameEntry(t.Name, key, v.String)
	}})
	f.header(row{label: t.Name, key: place + "/header", component: scene.TransformIndex})
	for _, known := range t.Fields {
		value, start := valueIn(t.Entries[at].Fields, known.Name), valueIn(t.Fresh, known.Name)
		f.add(rowSpec{
			key: place + "/" + known.Name, name: known.Name, kind: kindOfShape(known.Shape),
			options: m.optionsFor(known.Shape, value, start),
			value:   value, start: start, optional: true,
			change: func(v api.Value) error {
				return m.editData(data.SetField{Table: t.Name, Key: key, Field: known.Name, Value: v})
			},
		})
	}
	return f.rows
}

func entryIndex(t session.Table, key string) int {
	return slices.IndexFunc(t.Entries, func(e api.DataEntry) bool { return e.Key == key })
}

// valueIn returns the value of a field, without a kind if it is not there.
func valueIn(fields []api.Field, name string) api.Value {
	if at := slices.IndexFunc(fields, func(f api.Field) bool { return f.Name == name }); at >= 0 {
		return fields[at].Value
	}
	return api.Value{}
}

// orStart returns what counts: a value, or what it starts with if it is missing.
func orStart(value, start api.Value) api.Value {
	if value.Kind == 0 {
		return start
	}
	return value
}

// noChoice stands for an empty text in a menu, which cannot have an empty option. It
// cannot be a key.
const noChoice = "(none)"

func choiceOf(text string) string {
	if text == "" {
		return noChoice
	}
	return text
}

// chosenValue returns the value for a choice. Choosing nothing where that is what
// it starts with takes the value away.
func chosenValue(choice string, start api.Value) api.Value {
	if choice != noChoice {
		return api.Value{Kind: api.KindString, String: choice}
	}
	if start.Kind != 0 && start.String == "" {
		return api.Value{}
	}
	return api.Value{Kind: api.KindString}
}

// optionsFor returns the menu for a text of a shape that is a choice or a key. It
// has the texts that are there already too, also if they do not fit.
func (m *model) optionsFor(shape api.Shape, present ...api.Value) (options []fluidui.SelectOption) {
	if kindOfShape(shape) != choiceRow {
		return nil
	}
	texts := slices.Clone(shape.Choices)
	if shape.RefersTo != "" {
		texts = append(texts, "")
		for _, e := range m.tableNamed(shape.RefersTo).Entries {
			texts = append(texts, e.Key)
		}
	}
	for _, v := range present {
		if v.Kind == api.KindString && !slices.Contains(texts, v.String) {
			texts = slices.Insert(texts, 0, v.String)
		}
	}
	for _, text := range texts {
		options = append(options, fluidui.SelectOption{Value: choiceOf(text), Label: choiceOf(text)})
	}
	return options
}

func (m *model) tableNamed(name string) session.Table { return tableIn(m.tables.Get(), name) }

// tableIn returns the table with a name, without a name if there is none.
func tableIn(tables []session.Table, name string) session.Table {
	if at := slices.IndexFunc(tables, func(t session.Table) bool { return t.Name == name }); at >= 0 {
		return tables[at]
	}
	return session.Table{}
}

// editData makes an edit to the data, or says why it could not be made.
func (m *model) editData(edit data.Edit) error {
	err := m.session().EditData(session.Place{}, edit)
	m.report(err)
	return err
}

// renameEntry gives an entry another key, and keeps it selected.
func (m *model) renameEntry(table, key, to string) error {
	err := m.session().RenameEntry(table, key, to)
	m.report(err)
	if err == nil && m.table.Get() == table && m.entry.Get() == key {
		m.entry.Set(to)
	}
	return err
}
