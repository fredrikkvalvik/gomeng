package data

import (
	"errors"
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Edit is one change to a table, as plain data: one of the types below. The editor
// makes the same edit to its own data and to the running game's.
type Edit interface {
	// apply makes the edit to a table of its own and returns the one that undoes it.
	apply(t *api.DataTable) (undo Edit, err error)
	table() api.TableName
}

// Apply returns the tables with an edit made, and the edit that undoes it. It
// leaves the tables it is given alone, so others can keep them.
func Apply(tables []api.DataTable, edit Edit) (edited []api.DataTable, undo Edit, err error) {
	if edit == nil {
		return nil, nil, errors.New("there is no edit to make")
	}
	edited = slices.Clone(tables)
	at := slices.IndexFunc(edited, func(t api.DataTable) bool { return t.Name == edit.table() })
	if at < 0 {
		// A type of data may not have a file yet.
		at = len(edited)
		edited = append(edited, api.DataTable{Name: edit.table()})
	}
	t := &edited[at]
	t.Entries = slices.Clone(t.Entries)
	if undo, err = edit.apply(t); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", edit.table(), err)
	}
	return edited, undo, nil
}

// TableOf returns the name of the table that an edit changes.
func TableOf(edit Edit) api.TableName { return edit.table() }

// SetField changes one field of an entry.
type SetField struct {
	Table api.TableName
	Key   api.EntryKey
	Field api.FieldName
	// Value is the whole new value, also of a list. One without a kind takes the
	// field out of the file, so that the type's own default counts again.
	Value api.Value
	// At is the place that the field gets in the entry if it is not there yet, see
	// PlaceOf.
	At int
}

// Add adds an entry.
type Add struct {
	Table api.TableName
	Entry api.DataEntry
	At    int // its place in the table; one beyond the end is the end
}

// Remove removes an entry.
type Remove struct {
	Table api.TableName
	Key   api.EntryKey
}

// Move gives an entry another place.
type Move struct {
	Table api.TableName
	Key   api.EntryKey
	To    int // its place when it has moved; one beyond the end is the end
}

// Rename gives an entry another key. It does not change what refers to it.
type Rename struct {
	Table   api.TableName
	Key, To api.EntryKey
}

// Together makes several edits to one table, or none if one of them cannot be made.
type Together struct{ Edits []Edit }

func (edit SetField) table() api.TableName { return edit.Table }
func (edit Add) table() api.TableName      { return edit.Table }
func (edit Remove) table() api.TableName   { return edit.Table }
func (edit Move) table() api.TableName     { return edit.Table }
func (edit Rename) table() api.TableName   { return edit.Table }

func (edit Together) table() api.TableName {
	if len(edit.Edits) == 0 {
		return api.NoTable
	}
	return edit.Edits[0].table()
}

func (edit Together) apply(t *api.DataTable) (undo Edit, err error) {
	back := make([]Edit, len(edit.Edits))
	for i, one := range edit.Edits {
		if one.table() != t.Name {
			return nil, fmt.Errorf("an edit to %s cannot be made together with these", one.table())
		}
		if back[len(back)-1-i], err = one.apply(t); err != nil {
			return nil, err
		}
	}
	return Together{back}, nil
}

func (edit SetField) apply(t *api.DataTable) (undo Edit, err error) {
	place, err := find(t, edit.Key)
	if err != nil {
		return nil, err
	}
	e := &t.Entries[place]
	e.Fields = slices.Clone(e.Fields)
	at := slices.IndexFunc(e.Fields, func(f api.Field) bool { return f.Name == edit.Field })
	back := edit
	back.Value = api.Value{}
	switch there := at >= 0; {
	case there:
		back.Value, back.At = e.Fields[at].Value, at
		if edit.Value.Kind == 0 {
			e.Fields = slices.Delete(e.Fields, at, at+1)
		} else {
			e.Fields[at].Value = edit.Value
		}
	case edit.Value.Kind != 0:
		if edit.At < 0 || edit.At > len(e.Fields) {
			return nil, fmt.Errorf("%s has no place %d for a field", edit.Key, edit.At)
		}
		e.Fields = slices.Insert(e.Fields, edit.At, api.Field{Name: edit.Field, Value: edit.Value})
	}
	return back, nil
}

func (edit Add) apply(t *api.DataTable) (undo Edit, err error) {
	if err := free(t, edit.Entry.Key); err != nil {
		return nil, err
	}
	if edit.At < 0 {
		return nil, fmt.Errorf("there is no place %d", edit.At)
	}
	t.Entries = slices.Insert(t.Entries, min(edit.At, len(t.Entries)), edit.Entry)
	return Remove{Table: edit.Table, Key: edit.Entry.Key}, nil
}

func (edit Remove) apply(t *api.DataTable) (undo Edit, err error) {
	at, err := find(t, edit.Key)
	if err != nil {
		return nil, err
	}
	undo = Add{Table: edit.Table, Entry: t.Entries[at], At: at}
	t.Entries = slices.Delete(t.Entries, at, at+1)
	return undo, nil
}

func (edit Move) apply(t *api.DataTable) (undo Edit, err error) {
	at, err := find(t, edit.Key)
	if err != nil {
		return nil, err
	}
	if edit.To < 0 {
		return nil, fmt.Errorf("there is no place %d", edit.To)
	}
	e, to := t.Entries[at], min(edit.To, len(t.Entries)-1)
	t.Entries = slices.Insert(slices.Delete(t.Entries, at, at+1), to, e)
	return Move{Table: edit.Table, Key: edit.Key, To: at}, nil
}

func (edit Rename) apply(t *api.DataTable) (undo Edit, err error) {
	at, err := find(t, edit.Key)
	if err != nil {
		return nil, err
	}
	if edit.To != edit.Key {
		if err := free(t, edit.To); err != nil {
			return nil, err
		}
	}
	t.Entries[at].Key = edit.To
	return Rename{Table: edit.Table, Key: edit.To, To: edit.Key}, nil
}

// find returns the place of an entry.
func find(t *api.DataTable, key api.EntryKey) (int, error) {
	at := EntryIndex(t.Entries, key)
	if at < 0 {
		return at, fmt.Errorf("there is no entry %q", key)
	}
	return at, nil
}

// EntryIndex returns where an entry is, or -1.
func EntryIndex(entries []api.DataEntry, key api.EntryKey) int {
	return slices.IndexFunc(entries, func(e api.DataEntry) bool { return e.Key == key })
}

// free says why an entry cannot get a key, if it cannot.
func free(t *api.DataTable, key api.EntryKey) error {
	if err := key.Check(); err != nil {
		return err
	}
	if _, err := find(t, key); err == nil {
		return fmt.Errorf("there already is an entry %q", key)
	}
	return nil
}

// PlaceOf returns where a field belongs in an entry that does not have it: before
// the first one that comes later in the type.
func PlaceOf(shape api.StructShape, e api.DataEntry, field api.FieldName) int {
	order := func(name api.FieldName) int {
		return slices.IndexFunc(shape.Fields, func(f api.FieldShape) bool { return f.Name == name })
	}
	for i, f := range e.Fields {
		if order(f.Name) > order(field) {
			return i
		}
	}
	return len(e.Fields)
}
