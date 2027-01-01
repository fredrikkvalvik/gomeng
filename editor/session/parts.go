package session

import (
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// PartsOf returns the parts of an entry: those that belong to it, because it has them in a list
// and nothing else uses them. An example is a level of a weapon. Sheets are never parts, because
// their pictures are for everyone.
func (s *Session) PartsOf(id api.DataID) ([]api.DataID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.editable(id.Table)
	if err != nil {
		return nil, err
	}
	return s.partsOf(t, id.Key)
}

// partsOf is PartsOf for when mu is held.
func (s *Session) partsOf(t *table, key api.EntryKey) (parts []api.DataID, err error) {
	at := indexOf(t.Entries, key)
	if at < 0 {
		return nil, fmt.Errorf("there is no entry %q", key)
	}
	types, owner := *s.data.types, api.DataID{Table: t.Name, Key: key}
	for _, r := range data.References(types, types.Structs[s.typeOf(t).Struct].Fields, t.Entries[at].Fields) {
		part := r.To.Kind.Entry(r.To.Name)
		if r.Path.Last().Item > 0 && r.To.Kind.What == api.RefData && part.Table != api.SheetTable && part != owner && !slices.Contains(parts, part) {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return nil, nil
	}
	uses, err := s.uses()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(parts, func(p api.DataID) bool {
		return !s.has(p) || slices.ContainsFunc(uses, func(u Use) bool { return u.To == entryTarget(p) && u.At != Place{DataID: owner} })
	}), nil
}

func (s *Session) has(id api.DataID) bool {
	return slices.ContainsFunc(s.data.tables, func(t *table) bool { return t.Name == id.Table && hasEntry(t.Entries, id.Key) })
}

func fieldOf(e api.DataEntry, name api.FieldName) api.Value {
	if at := slices.IndexFunc(e.Fields, func(f api.Field) bool { return f.Name == name }); at >= 0 {
		return e.Fields[at].Value
	}
	return api.Value{}
}

// DuplicateEntry copies an entry and puts the copy right after it. The copy gets
// copies of the parts too, or it shares them. It returns its key.
func (w *Workbench) DuplicateEntry(original api.DataID, withParts bool) (key api.EntryKey, err error) {
	s := w.s
	err = w.editData(Place{DataID: original}, func() ([]data.Edit, error) {
		t, err := s.editable(original.Table)
		if err != nil {
			return nil, err
		}
		at := indexOf(t.Entries, original.Key)
		if at < 0 {
			return nil, fmt.Errorf("there is no entry %q", original.Key)
		}
		key = numberedKey(t.Entries, original.Key)
		var parts []api.DataID
		if withParts {
			if parts, err = s.partsOf(t, original.Key); err != nil {
				return nil, err
			}
		}
		copied := t.Entries[at]
		copied.Key = key
		var edits []data.Edit
		names := map[api.TableName]map[api.RefName]api.RefName{} // the new one for each old one
		after := map[api.TableName][]api.DataEntry{}             // the tables with the copies so far
		for _, p := range parts {
			in, err := s.editable(p.Table)
			if err != nil {
				return nil, err
			}
			if names[p.Table] == nil {
				names[p.Table], after[p.Table] = map[api.RefName]api.RefName{}, slices.Clone(in.Entries)
			}
			part := in.Entries[indexOf(in.Entries, p.Key)]
			part.Key = freeKey(after[p.Table], string(key), len(names[p.Table])+1)
			names[p.Table][p.Key.RefName()] = part.Key.RefName()
			// At the end, so that they stay together.
			edits = append(edits, data.Add{Table: p.Table, Entry: part, At: len(after[p.Table])})
			after[p.Table] = append(after[p.Table], part)
		}
		types := *s.data.types
		for in, changed := range names {
			for _, f := range data.Redirect(types, types.Structs[s.typeOf(t).Struct].Fields, copied.Fields, in.Kind(), changed) {
				copied.Fields = slices.Clone(copied.Fields)
				copied.Fields[slices.IndexFunc(copied.Fields, func(old api.Field) bool { return old.Name == f.Name })] = f
			}
		}
		return append(edits, data.Add{Table: t.Name, Entry: copied, At: at + 1}), nil
	})
	return key, err
}

// AddPart makes an entry and lets a field of another one refer to it. path leads to that.
// In a list, the entry is a copy of the last one there. It returns the key.
func (w *Workbench) AddPart(owner api.DataID, path api.FieldPath) (key api.EntryKey, err error) {
	s := w.s
	err = w.editData(Place{DataID: owner}, func() ([]data.Edit, error) {
		t, err := s.editable(owner.Table)
		if err != nil {
			return nil, err
		}
		entry := indexOf(t.Entries, owner.Key)
		if entry < 0 {
			return nil, fmt.Errorf("there is no entry %q", owner.Key)
		}
		types := *s.data.types
		all := data.SpotOf(types.Structs[s.typeOf(t).Struct].Fields, t.Entries[entry].Fields, s.typeOf(t).Fresh)
		known, ok := all.At(types, path)
		if !ok {
			return nil, fmt.Errorf("there is no %s in %s", path, owner.Title())
		}
		// refer makes the edits for a new entry and for what refers to it now.
		refer := func(to api.TableName, made api.DataEntry, place int, v api.Value) []data.Edit {
			whole, field := all.With(types, path, v), path.First()
			return []data.Edit{
				data.Add{Table: to, Entry: made, At: place},
				data.SetField{Table: owner.Table, Key: owner.Key, Field: field, Value: fieldOf(api.DataEntry{Fields: whole.Fields}, field)},
			}
		}
		shape := known.Shape
		if shape.Item != nil {
			shape = *shape.Item
		}
		to, err := s.editable(shape.Refers.Table)
		if err != nil {
			return nil, err
		}
		made, place := api.DataEntry{}, len(to.Entries)
		if known.Shape.Item == nil {
			if key = owner.Key; hasEntry(to.Entries, key) {
				key = numberedKey(to.Entries, key)
			}
			made.Key = key
			return refer(to.Name, made, place, to.Name.Kind().Value(key.RefName())), nil
		}
		items := slices.Clone(known.Now().List)
		if len(items) > 0 {
			if last := indexOf(to.Entries, api.NewEntryKey(items[len(items)-1].String)); last >= 0 {
				made, place = to.Entries[last], last+1
			}
		}
		key = freeKey(to.Entries, string(owner.Key), len(items)+1)
		made.Key = key
		items = append(items, to.Name.Kind().Value(key.RefName()))
		return refer(to.Name, made, place, api.Value{Kind: api.KindList, List: items}), nil
	})
	return key, err
}
