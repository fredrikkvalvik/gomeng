package ui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// form collects the rows of the inspector. Use it with the model's mu held.
type form struct {
	m        *workbench
	readOnly bool
	linked   bool // it is about something from a template, which decides which parts there are
	rows     []row
	folded   bool // the part that is being added
}

// rowSpec is what a form needs to know for the row of a field.
type rowSpec struct {
	key      string // different for every field of everything there is
	name     string
	kind     rowKind
	options  []fluidui.SelectOption // for a choiceRow
	table    string                 // see row
	file     string                 // see row
	owner    session.Place          // see row
	inside   bool                   // see row
	link     fieldLink
	value    api.Value
	optional bool // the value can be missing, and then start counts
	low      float64
	high     float64 // for a sliderRow
	start    api.Value
	limits   scene.Limits
	gizmo    bool                  // it has one in the preview, with the key as its ID
	change   func(api.Value) error // see field
	// changeItem is the same for one number of a vector, from 1, or nil.
	changeItem func(v api.Value, item int) error
}

func (f *form) add(spec rowSpec) {
	r := row{kind: spec.kind, label: spec.name, options: spec.options, table: spec.table, file: spec.file, owner: spec.owner, inside: spec.inside, template: spec.link.template, low: spec.low, high: spec.high}
	switch {
	case !f.readOnly || r.kind == curveRow: // which can still be looked at
	case r.kind == spriteRow:
		r.readOnly = true
	default:
		r.kind, r.options, r.table, r.file, r.owner = readOnlyRow, nil, "", "", session.Place{}
	}
	// With the kind in the key, a field that changes type gets a new row.
	r.key = fmt.Sprintf("%s/%d", spec.key, r.kind)
	behind := f.m.fields[r.key]
	if behind == nil {
		behind = newField(f.m, r.key, spec.name, r.kind, spec.optional, spec.change)
		f.m.fields[r.key] = behind
	}
	behind.gizmo = "" // new scripts can change it
	if spec.gizmo {
		behind.gizmo = spec.key
	}
	behind.changeItem = spec.changeItem
	behind.follow = spec.link.follow
	behind.own.Set(spec.link.own)
	behind.show(spec.value, spec.start, spec.limits)
	if behind.curve != nil {
		behind.curve.readOnly, r.open = f.readOnly, behind.curve.open
	}
	if !f.folded {
		f.rows = append(f.rows, r)
	}
}

// header begins a new part, which the user can fold.
func (f *form) header(r row) {
	f.folded = f.m.folded[r.label]
	r.kind, r.folded, r.readOnly = headerRow, f.folded, f.readOnly || f.linked
	f.rows = append(f.rows, r)
}

// showEntry updates the fields of the selected entry and returns its rows. Call it
// with mu held.
func (m *workbench) showEntry(t session.Table) []row {
	key := m.entry.Get()
	at := entryIndex(t, key)
	if at < 0 {
		return nil
	}
	readOnly := whyReadOnly(t, key)
	f := &form{m: m, readOnly: readOnly != ""}
	owner := session.Place{Table: t.Name, Key: key}
	place := placeOfEntry(owner)
	kindOfKey := stringRow
	if m.rename == nil {
		kindOfKey = readOnlyRow
	}
	f.add(rowSpec{key: place, name: "Key", kind: kindOfKey, value: api.Value{Kind: api.KindString, String: key}, change: func(v api.Value) error {
		return m.rename(t.Name, key, v.String)
	}})
	head := row{label: t.Name, key: place + "/header", component: scene.TransformIndex}
	if t.ReadOnly == "" {
		head.to, head.locked = owner, t.Locked[key]
	}
	f.header(head)
	on := m.toolsOn(t, at)
	f.addTools(m.toolsOfData(t.Name), on) // first, as there can be many fields
	for _, known := range t.Fields {
		value, start := valueIn(t.Entries[at].Fields, known.Name), valueIn(t.Fresh, known.Name)
		if known.Shape.Item != nil && known.Shape.Item.RefersTo != "" {
			f.addRefs(place+"/"+known.Name, known, orStart(value, start).List, owner, readOnly)
			continue
		}
		if _, ok := blockShape(known.Shape); ok {
			f.addBlocks(place, t, known, value, start)
			continue
		}
		if f.addTools(known.Shape.Tools, on.ofField(known.Name)); len(known.Shape.Tools) > 0 && !f.readOnly {
			continue // they show the value, which has no row that can change it
		}
		f.add(rowSpec{
			table: known.Shape.RefersTo, file: known.Shape.File, owner: owner,
			key: place + "/" + known.Name, name: known.Name, kind: kindOfShape(known.Shape),
			options: m.optionsFor(known.Shape, value, start),
			value:   filledIn(value, start), start: start, optional: true, gizmo: known.Gizmo != "", limits: limitsOf("", known),
			change: func(v api.Value) error { return m.setEntryField(owner, known.Name, v) },
		})
	}
	m.showUses(f, place)
	return f.rows
}

// toolsOn returns the target for the tools of an entry, by its index in the table.
func (m *workbench) toolsOn(t session.Table, at int) toolTarget {
	of := session.Place{Table: t.Name, Key: t.Entries[at].Key}
	return toolTarget{at: session.ToolPlace{Place: of}, place: placeOfEntry(of), known: t.Fields, fields: t.Entries[at].Fields, fresh: t.Fresh, set: func(field string, v api.Value) error {
		return m.setEntryField(of, field, v)
	}, now: func() []api.Field {
		if at := entryIndex(m.tableNamed(of.Table), of.Key); at >= 0 {
			return m.tableNamed(of.Table).Entries[at].Fields
		}
		return nil
	}}
}

// placeOfEntry is what the keys of an entry's rows begin with.
func placeOfEntry(at session.Place) string { return "data/" + at.Table + "/" + at.Key }

func (m *workbench) setEntryField(at session.Place, field string, v api.Value) error {
	return m.editData(data.SetField{Table: at.Table, Key: at.Key, Field: field, Value: v})
}

// addRefs adds a list of references to entries.
func (f *form) addRefs(key string, known api.FieldShape, items []api.Value, owner session.Place, readOnly string) {
	l := f.m.refs[key]
	if l == nil {
		l = newRefList(f.m, key, owner, known.Name)
		f.m.refs[key] = l
	}
	l.table.Set(refTable(f.m.tableNamed(known.Shape.Item.RefersTo), items, owner, f.m.found.uses, readOnly))
	if !f.folded {
		f.rows = append(f.rows, row{kind: refsRow, key: key, label: known.Name, lines: len(items)})
	}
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

// optionsFor returns the menu for a text of a shape that is a choice, a key or a scene. It
// has the texts that are there already too, also if they do not fit.
func (m *workbench) optionsFor(shape api.Shape, present ...api.Value) (options []fluidui.SelectOption) {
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
	if shape.File == api.FileScene {
		texts = append(texts, "")
		for _, name := range m.scenes.Get() {
			texts = append(texts, session.SceneTitle(name))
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

func (m *workbench) tableNamed(name string) session.Table { return tableIn(m.tables.Get(), name) }

// tableIn returns the table with a name, without a name if there is none.
func tableIn(tables []session.Table, name string) session.Table {
	if at := slices.IndexFunc(tables, func(t session.Table) bool { return t.Name == name }); at >= 0 {
		return tables[at]
	}
	return session.Table{}
}

// editData makes an edit to the data, or says why it could not be made.
func (m *workbench) editData(edit data.Edit) error { return m.editDataAt(session.Place{}, edit) }

// editDataAt is editData for an edit that the user makes somewhere else than where it
// counts. Undo goes there.
func (m *workbench) editDataAt(at session.Place, edit data.Edit) error {
	if m.trying {
		m.shownEntry.try, m.shownEntry.stale = edit, true
		return nil
	}
	err := m.session().EditData(at, edit)
	m.report(err)
	return err
}

// renameEntry gives an entry another key. If something uses it, it first shows what
// will change.
func (m *model) renameEntry(table, key, to string) error {
	m.mu.Lock()
	found := m.found
	m.mu.Unlock()
	var uses, inCode []string
	closed := false // then the session refuses, and says why
	if found.at == (session.Place{Table: table, Key: key}) {
		for _, u := range found.ofEntry() {
			uses = append(uses, u.String())
			closed = closed || u.At.Scene != "" && u.At.Scene != m.sceneFile.Get()
		}
		for _, u := range found.inCode {
			inCode = append(inCode, u.String())
		}
	}
	if len(uses)+len(inCode) == 0 || closed || data.CheckKey(to) != nil || entryIndex(m.tableNamed(table), to) >= 0 {
		return m.renameNow(table, key, to)
	}
	var question []string
	if len(uses) > 0 {
		question = append(question, "This changes "+key+" to "+to+" in "+enumerate(uses)+". If the game is playing, it starts over.")
	}
	if len(inCode) > 0 {
		question = append(question, "The code also has \""+key+"\", in "+enumerate(inCode)+". Change that yourself if it means this entry.")
	}
	m.question.Set(strings.Join(question, " "))
	m.ask(m.renaming, func() { _ = m.renameNow(table, key, to) }) // it shows the error
	return nil
}

// renameNow does what renameEntry is about, and keeps the entry selected.
func (m *model) renameNow(table, key, to string) error {
	err := m.session().RenameEntry(table, key, to)
	m.report(err)
	if err == nil && m.table.Get() == table && m.entry.Get() == key {
		m.entry.Set(to)
	}
	return err
}
