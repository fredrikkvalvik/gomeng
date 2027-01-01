package ui

import (
	"fmt"
	"slices"
	"strconv"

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
	key      elementID // different for every field of everything there is
	name     string
	comment  string // see row
	kind     rowKind
	options  []fluidui.SelectOption // for a choiceRow
	refers   api.RefKind            // see row
	required bool                   // see row
	owner    session.Place          // see row
	path     api.FieldPath          // see row
	inside   bool                   // see row
	lines    int                    // see row
	link     fieldLink
	value    api.Value
	optional bool    // the value can be missing, and then start counts
	low      float64 // see row
	high     float64
	start    api.Value
	limits   api.Limits
	strict   bool                  // the field refuses what is outside of the limits, because a script does not
	gizmo    bool                  // it has one in the preview, with the key as its ID
	change   func(api.Value) error // see field
	// changeItem is the same for one number of a vector, from 1, or nil.
	changeItem func(v api.Value, item int) error
}

func (f *form) add(spec rowSpec) {
	r := row{kind: spec.kind, label: spec.name, comment: spec.comment, options: spec.options, refers: spec.refers, required: spec.required, owner: spec.owner, path: spec.path, inside: spec.inside, lines: spec.lines, template: spec.link.template, low: spec.low, high: spec.high}
	switch {
	case !f.readOnly || r.kind == curveRow || r.kind == itemsRow || r.kind == groupRow: // which can still be looked at
	case r.kind == spriteRow || r.kind == referenceRow || r.kind == colorRow:
		r.readOnly = true
	default:
		r.kind, r.options, r.refers, r.owner = readOnlyRow, nil, api.RefKind{}, session.Place{}
	}
	r.clears = !f.readOnly && spec.optional && spec.change != nil
	r.key = keyOfRow(spec.key, r.kind)
	behind := f.m.fields[r.key]
	if behind == nil {
		behind = newField(f.m, r.key, spec.name, r.kind, spec.optional, spec.change)
		f.m.fields[r.key] = behind
	}
	behind.gizmo = noElement // new scripts can change it
	if spec.gizmo {
		behind.gizmo = spec.key
	}
	behind.changeItem, behind.strict = spec.changeItem, spec.strict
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

// keyOfRow has the kind in it, so a field that changes type gets a new row.
func keyOfRow(field elementID, kind rowKind) elementID {
	return field + "/" + elementID(strconv.Itoa(int(kind)))
}

// header begins a new part, which the user can fold.
func (f *form) header(r row) {
	f.folded = f.m.folded[r.foldName()]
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
	head := row{label: string(t.Name), key: place + "/header", component: scene.TransformIndex}
	if owner == gameSettings { // which have no key, and no window of their own
		head.label = settingsTitle
	} else {
		f.add(rowSpec{key: place, name: "Key", kind: kindOfKey, value: api.Value{Kind: api.KindString, String: string(key)}, change: func(v api.Value) error {
			return m.rename(owner.DataID, api.NewEntryKey(v.String))
		}})
		if t.ReadOnly == "" {
			head.to, head.locked = owner, t.Locked[key]
		}
	}
	f.header(head)
	on, _ := m.entryTarget(owner)
	f.addTools(m.toolsOfData(t.Name), on) // first, as there can be many fields
	for _, known := range t.Fields {
		if f.addTools(known.Shape.Tools, on.ofField(known.Name)); len(known.Shape.Tools) > 0 && !f.readOnly {
			continue // they show the value
		}
		rowKey := place + "/" + elementID(known.Name)
		if m.elsewhere != nil && m.elsewhere(t.Name, known.Name) {
			f.add(rowSpec{key: rowKey, name: inWords(known.Name), comment: m.comments.Get().Of(known), kind: readOnlyRow, value: valueIn(t.Entries[at].Fields, known.Name)})
			continue
		}
		f.addField(on, api.PathTo(known.Name), rowSpec{key: rowKey, owner: owner, optional: true})
	}
	if owner != gameSettings {
		m.showUses(f, place)
	}
	return f.rows
}

// addField adds the rows for what a path leads to, at any depth: one for what fits in a
// line, a table for a list, and otherwise those of all that is in it. as has what only the
// caller knows: the key, and how the rows are to look.
func (f *form) addField(of target, path api.FieldPath, as rowSpec) {
	known, ok := of.all.At(of.types, path)
	if !ok || known.Hidden {
		return // it is from before the scripts changed, or only for the file
	}
	as.name, as.comment, as.path = inWords(known.Name), f.m.comments.Get().Of(known.FieldShape), path
	switch _, blocks := blockShape(known.Shape); {
	case isItems(known.Shape):
		f.addItems(of, path, known, as)
		return
	case blocks:
		f.addBlocks(of, path, known, as)
		return
	case isGroup(known.Shape):
		as.kind = groupRow
		f.add(as)
		for _, inner := range known.Fields(of.types) {
			f.addField(of, path.Into(inner.Name), rowSpec{key: as.key + "/" + elementID(inner.Name), owner: as.owner, inside: true, optional: as.optional})
		}
		return
	}
	as.kind, as.refers, as.gizmo, as.limits = kindOfShape(known.Shape), known.Shape.Refers, known.Gizmo != api.NoGizmo, limitsOf(known.FieldShape)
	as.low, as.high = sliderOf(known.FieldShape)
	as.strict = !of.at.Table.IsSet()
	as.options, as.required = optionsFor(known.Shape, known.Value, known.Start), !known.Optional
	if as.value = filled(known.Value, known.Start); as.optional {
		as.value, as.start = filledIn(known.Value, known.Start), known.Start
	}
	as.change = func(v api.Value) error {
		return f.m.changeAt(of, path, func(data.Spot) api.Value { return v })
	}
	f.add(as)
}

// isGroup says if a shape is a struct that is shown field by field.
func isGroup(shape api.Shape) bool {
	return shape.Kind == api.KindStruct && shape.Block == 0 && !shape.Sprite
}

// placeOfEntry is what the keys of an entry's rows begin with.
func placeOfEntry(at session.Place) elementID {
	return "data/" + elementID(at.Table) + "/" + elementID(at.Key)
}

func (m *workbench) setEntryField(at session.Place, field api.FieldName, v api.Value) error {
	return m.editData(data.SetField{Table: at.Table, Key: at.Key, Field: field, Value: v})
}

func entryIndex(t session.Table, key api.EntryKey) int {
	return slices.IndexFunc(t.Entries, func(e api.DataEntry) bool { return e.Key == key })
}

// valueIn returns the value of a field, without a kind if it is not there.
func valueIn(fields []api.Field, name api.FieldName) api.Value {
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

// textOfChoice is the reverse of choiceOf.
func textOfChoice(choice string) string {
	if choice == noChoice {
		return ""
	}
	return choice
}

// chosenValue returns what to store for a text or a reference that the user has chosen.
// Choosing nothing where that is what it starts with takes the value away.
func chosenValue(chosen, start api.Value) api.Value {
	if chosen.String == "" && start.Kind != 0 && start.String == "" {
		return api.Value{}
	}
	return chosen
}

// optionsFor returns the menu for a text of a shape that is a choice. It has the texts that
// are there already too, also if they do not fit.
func optionsFor(shape api.Shape, present ...api.Value) (options []fluidui.SelectOption) {
	if kindOfShape(shape) != choiceRow {
		return nil
	}
	texts := slices.Clone(shape.Choices)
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

func (m *workbench) tableNamed(name api.TableName) session.Table {
	return tableIn(m.tables.Get(), name)
}

// tableIn returns the table with a name, without a name if there is none.
func tableIn(tables []session.Table, name api.TableName) session.Table {
	if at := slices.IndexFunc(tables, func(t session.Table) bool { return t.Name == name }); at >= 0 {
		return tables[at]
	}
	return session.Table{}
}

// editData makes an edit to the data, or says why it could not be made.
func (m *workbench) editData(edit data.Edit) error { return m.editDataAt(session.Place{}, edit) }

// editDataAt is editData for an edit that the user makes somewhere else than where it
// counts. Undo goes there.
func (m *workbench) editDataAt(at session.Place, edits ...data.Edit) error {
	if m.trying {
		for _, edit := range edits {
			m.shownEntry.tryToo(edit)
		}
		return nil
	}
	err := m.session().EditData(at, edits...)
	m.report(err)
	return err
}

// renameEntry gives an entry another key. If something uses it, it first shows what
// will change.
func (m *model) renameEntry(id api.DataID, to api.EntryKey) error {
	m.mu.Lock()
	found := m.found
	m.mu.Unlock()
	if at := (session.Place{DataID: id}); found.at != at {
		found = m.usesOf(at) // it is not the selected one
	}
	var uses []string
	closed := false // then the session refuses, and says why
	for _, u := range found.ofEntry() {
		uses = append(uses, u.String())
		closed = closed || u.At.Scene.IsSet() && u.At.Scene != m.sceneFile.Get()
	}
	if len(uses) == 0 || closed || to.Check() != nil || entryIndex(m.tableNamed(id.Table), to) >= 0 {
		return m.renameNow(id, to)
	}
	m.question.Set(fmt.Sprintf("This changes %s to %s in %s. If the game is playing, it starts over.", id.Key, to, enumerate(uses)))
	m.ask(m.renaming, func() { _ = m.renameNow(id, to) }) // it shows the error
	return nil
}

// renameNow does what renameEntry is about, and keeps the entry selected.
func (m *model) renameNow(id api.DataID, to api.EntryKey) error {
	err := m.session().RenameEntry(id, to)
	m.report(err)
	if err == nil && m.table.Get() == id.Table && m.entry.Get() == id.Key {
		m.entry.Set(to)
	}
	return err
}
