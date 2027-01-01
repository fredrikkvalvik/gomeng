package session

import (
	"fmt"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// Part is an entry that belongs to another one: that has it in a list, and nothing
// else uses it. An example is a level of a weapon.
type Part struct{ Table, Key string }

// PartsOf returns the parts of an entry. Sheets are never parts, because their
// pictures are for everyone.
func (s *Session) PartsOf(table, key string) ([]Part, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, err := s.editable(table)
	if err != nil {
		return nil, err
	}
	return s.partsOf(t, key)
}

// partsOf is PartsOf for when mu is held.
func (s *Session) partsOf(t *table, key string) (parts []Part, err error) {
	at := indexOf(t.Entries, key)
	if at < 0 {
		return nil, fmt.Errorf("there is no entry %q", key)
	}
	types := *s.data.types
	for _, r := range data.References(types, types.Structs[s.typeOf(t).Struct].Fields, t.Entries[at].Fields) {
		part := Part{r.To.Kind.Table, r.To.Name}
		if data.IsItem(r.Path) && r.To.Kind.What == api.RefData && part.Table != api.SheetTable && part != (Part{t.Name, key}) && !slices.Contains(parts, part) {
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
	owner := Place{Table: t.Name, Key: key}
	return slices.DeleteFunc(parts, func(p Part) bool {
		return !s.has(p) || slices.ContainsFunc(uses, func(u Use) bool { return u.To == entryTarget(p.Table, p.Key) && u.At != owner })
	}), nil
}

func (s *Session) has(p Part) bool {
	return slices.ContainsFunc(s.data.tables, func(t *table) bool { return t.Name == p.Table && hasEntry(t.Entries, p.Key) })
}

func fieldOf(e api.DataEntry, name api.FieldName) api.Value {
	if at := slices.IndexFunc(e.Fields, func(f api.Field) bool { return f.Name == name }); at >= 0 {
		return e.Fields[at].Value
	}
	return api.Value{}
}

// DuplicateEntry copies an entry and puts the copy right after it. The copy gets
// copies of the parts too, or it shares them. It returns its key.
func (w *Workbench) DuplicateEntry(table, original string, withParts bool) (key string, err error) {
	s := w.s
	err = w.editData(Place{Table: table, Key: original}, func() ([]data.Edit, error) {
		t, err := s.editable(table)
		if err != nil {
			return nil, err
		}
		at := indexOf(t.Entries, original)
		if at < 0 {
			return nil, fmt.Errorf("there is no entry %q", original)
		}
		key = numberedKey(t.Entries, original)
		var parts []Part
		if withParts {
			if parts, err = s.partsOf(t, original); err != nil {
				return nil, err
			}
		}
		copied := t.Entries[at]
		copied.Key = key
		var edits []data.Edit
		keys := map[string]map[string]string{} // by table, the new one for each old one
		after := map[string][]api.DataEntry{}  // the tables with the copies so far
		for _, p := range parts {
			in, err := s.editable(p.Table)
			if err != nil {
				return nil, err
			}
			if keys[p.Table] == nil {
				keys[p.Table], after[p.Table] = map[string]string{}, slices.Clone(in.Entries)
			}
			part := in.Entries[indexOf(in.Entries, p.Key)]
			part.Key = partKey(after[p.Table], key, len(keys[p.Table])+1)
			keys[p.Table][p.Key] = part.Key
			// At the end, so that they stay together.
			edits = append(edits, data.Add{Table: p.Table, Entry: part, At: len(after[p.Table])})
			after[p.Table] = append(after[p.Table], part)
		}
		types := *s.data.types
		for in, changed := range keys {
			for _, f := range data.Redirect(types, types.Structs[s.typeOf(t).Struct].Fields, copied.Fields, entryTarget(in, "").Kind, changed) {
				copied.Fields = slices.Clone(copied.Fields)
				copied.Fields[slices.IndexFunc(copied.Fields, func(old api.Field) bool { return old.Name == f.Name })] = f
			}
		}
		return append(edits, data.Add{Table: table, Entry: copied, At: at + 1}), nil
	})
	return key, err
}

// partKey returns a free key for the n-th part of an entry.
func partKey(entries []api.DataEntry, owner string, n int) string {
	for ; ; n++ {
		if key := fmt.Sprintf("%s-%d", owner, n); !hasEntry(entries, key) {
			return key
		}
	}
}

// AddPart makes an entry and lets a field of another one refer to it. path leads to that, see
// data.Spot. In a list, the entry is a copy of the last one there. It returns the key.
func (w *Workbench) AddPart(table, owner string, path ...string) (key string, err error) {
	s, at := w.s, Place{Table: table, Key: owner}
	err = w.editData(at, func() ([]data.Edit, error) {
		t, err := s.editable(table)
		if err != nil {
			return nil, err
		}
		entry := indexOf(t.Entries, owner)
		if entry < 0 {
			return nil, fmt.Errorf("there is no entry %q", owner)
		}
		types := *s.data.types
		all := data.SpotOf(types.Structs[s.typeOf(t).Struct].Fields, t.Entries[entry].Fields, s.typeOf(t).Fresh)
		known, ok := all.At(types, path...)
		if !ok {
			return nil, fmt.Errorf("there is no %s in %s", strings.Join(path, ", "), entryIn(table, owner))
		}
		// refer makes the edits for a new entry and for what refers to it now.
		refer := func(to string, made api.DataEntry, place int, v api.Value) []data.Edit {
			whole, field := all.With(types, path, v), api.NewFieldName(path[0])
			return []data.Edit{
				data.Add{Table: to, Entry: made, At: place},
				data.SetField{Table: table, Key: owner, Field: field, Value: fieldOf(api.DataEntry{Fields: whole.Fields}, field)},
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
			if key = owner; hasEntry(to.Entries, key) {
				key = numberedKey(to.Entries, owner)
			}
			made.Key = key
			return refer(to.Name, made, place, api.Value{Kind: api.KindString, String: key}), nil
		}
		items := slices.Clone(known.Now().List)
		if len(items) > 0 {
			if last := indexOf(to.Entries, items[len(items)-1].String); last >= 0 {
				made, place = to.Entries[last], last+1
			}
		}
		key = partKey(to.Entries, owner, len(items)+1)
		made.Key = key
		items = append(items, api.Value{Kind: api.KindString, String: key})
		return refer(to.Name, made, place, api.Value{Kind: api.KindList, List: items}), nil
	})
	return key, err
}
