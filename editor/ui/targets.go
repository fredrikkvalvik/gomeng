package ui

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// target is what has the fields that a form shows, or that a tool is used on: an entry, or
// a script of an entity.
type target struct {
	at       session.ToolPlace
	in3D     bool      // it is in the 3D world; for an entry, its preview says so
	place    elementID // what the keys of its rows begin with
	all      data.Spot
	types    api.Types
	problems []data.Problem // of the table that it is in
	set      func(field api.FieldName, v api.Value) error
	now      func() (target, bool) // as it is later, or false if it is gone; called with the mu of the workbench held
}

// toolName returns what the tool is called while it is open for this target.
func (o target) toolName(tool api.ToolType) toolName { return toolName{tool.ID, o.at.Field} }

// value returns all that counts of a field.
func (o target) value(field api.FieldName) api.Value {
	inner, _ := o.all.At(o.types, api.PathTo(field))
	return filled(inner.Value, inner.Start)
}

// ofField returns the target for the tools of a field.
func (o target) ofField(name api.FieldName) target {
	o.at.Field = name
	return o
}

// entryTarget returns the target for an entry, or false if there is none. Call it with mu held.
func (m *workbench) entryTarget(of session.Place) (target, bool) {
	t := m.tableNamed(of.Table)
	at := data.EntryIndex(t.Entries, of.Key)
	if at < 0 {
		return target{}, false
	}
	o := target{
		at: session.ToolPlace{Place: of}, place: placeOfEntry(of), problems: t.Problems,
		all: data.SpotOf(t.Fields, t.Entries[at].Fields, t.Fresh),
		set: func(field api.FieldName, v api.Value) error { return m.setEntryField(of, field, v) },
		now: func() (target, bool) { return m.entryTarget(of) },
	}
	if t.Types != nil {
		o.types = *t.Types
	}
	return o, true
}

// changeAt changes what a path leads to, in one step. change gets the value as it is when
// the user makes the edit, because rows outlive the values they were made for.
func (m *workbench) changeAt(of target, path api.FieldPath, change func(now data.Spot) api.Value) error {
	m.mu.Lock()
	of, ok := of.now()
	m.mu.Unlock()
	if !ok {
		return nil
	}
	inner, ok := of.all.At(of.types, path)
	if !ok {
		return nil
	}
	whole, field := of.all.With(of.types, path, change(inner)), path.First()
	return of.set(field, data.ValueIn(whole.Fields, field))
}

// filled is orStart for the fields of a struct too, which can be missing one by one.
func filled(v, start api.Value) api.Value {
	if v.Kind != api.KindStruct || start.Kind != api.KindStruct {
		return orStart(v, start)
	}
	fields := slices.Clone(start.Fields)
	for _, f := range v.Fields {
		fields = data.WithField(fields, f.Name, filled(f.Value, data.ValueIn(start.Fields, f.Name)))
	}
	v.Fields = fields
	return v
}

// filledIn is filled for a value that stays missing if it is.
func filledIn(v, start api.Value) api.Value {
	if v.Kind == 0 {
		return v
	}
	return filled(v, start)
}
