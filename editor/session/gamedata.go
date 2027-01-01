package session

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// Table is the data of one type, such as all enemies.
type Table struct {
	Name     api.TableName
	Entries  []api.DataEntry
	Fields   []api.FieldShape // of the type; if the game has none, what the entries have
	Fresh    []api.Field      // what an entry has where the file says nothing
	ReadOnly string           // why it cannot be edited now, or nothing
	Problems []data.Problem   // what in it does not fit
	Preview  bool             // the game can show an entry by itself, see Session.ShowPreview
	// Workbench is the window that the game has for an entry, or nil.
	Workbench *api.WorkbenchType
	Types     *api.Types // to look up what is inside a field; nil if the game has no such type
	// Locked has the entries that belong to another workbench, and where that is. They cannot be
	// edited here.
	Locked map[api.EntryKey]string
}

// gameData is the data of the game. The game has it from here, and does not read
// the files itself.
type gameData struct {
	tables   []*table       // sorted by name
	types    *api.Types     // from the newest game that has run; nil until there is one
	late     bool           // it has changed since the game that takes over got it
	shown    []Table        // the tables as the view has them
	problems []data.Problem // what in them does not fit
}

// table is a Table with its file. It never changes its entries in place, because
// views and messages share them.
type table struct {
	api.DataTable
	file
	broken bool // the file cannot be read, so this is what it was before
}

func newTable(dir paths.OnDisk, name api.TableName) *table {
	return &table{Name: name, game: dir, path: data.FileOf(name), saved: data.Encode(name, nil)}
}

func (t *table) Encode() ([]byte, error) { return data.Encode(t.Name, t.Entries), nil }

// tableEdit is an edit to a table.
type tableEdit struct {
	doc  *table
	edit data.Edit
}

func (e tableEdit) document() document { return e.doc }

func (e tableEdit) apply() (undo documentEdit, err error) {
	edited, back, err := data.Apply([]api.DataTable{e.doc.DataTable}, e.edit)
	if err != nil {
		return nil, err
	}
	e.doc.DataTable = edited[0]
	return tableEdit{e.doc, back}, nil
}

// EditData changes the data, in the editor and in the running game, as one step. It
// refuses values that do not fit when all edits are made. The places of new fields are
// worked out here. at is where the user does it, and undo goes there.
func (w *Workbench) EditData(at Place, edits ...data.Edit) error {
	return w.editData(at, func() ([]data.Edit, error) { return edits, nil })
}

// AddEntry makes an empty entry at the end of a table. It returns the key.
func (w *Workbench) AddEntry(table api.TableName) (key api.EntryKey, err error) {
	const first api.EntryKey = "new"
	err = w.editData(Place{}, func() ([]data.Edit, error) {
		t, err := w.s.editable(table)
		if err != nil {
			return nil, err
		}
		key = first
		if hasEntry(t.Entries, key) {
			key = numberedKey(t.Entries, key)
		}
		return []data.Edit{data.Add{Table: table, Entry: api.DataEntry{Key: key}, At: len(t.Entries)}}, nil
	})
	return key, err
}

// numberedKey returns the first free key that is another one with a number. One
// that has a number already gets another.
func numberedKey(entries []api.DataEntry, key api.EntryKey) api.EntryKey {
	return freeKey(entries, keyNumber.ReplaceAllString(string(key), ""), 2)
}

// freeKey returns the first free key that is a text with a number, from n up.
func freeKey(entries []api.DataEntry, text string, n int) api.EntryKey {
	for ; ; n++ {
		if key := api.NewEntryKey(fmt.Sprintf("%s-%d", text, n)); !hasEntry(entries, key) {
			return key
		}
	}
}

// keyNumber is the end of a key that numberedKey has made.
var keyNumber = regexp.MustCompile(`-[0-9]+$`)

func indexOf(entries []api.DataEntry, key api.EntryKey) int {
	return slices.IndexFunc(entries, func(e api.DataEntry) bool { return e.Key == key })
}

func hasEntry(entries []api.DataEntry, key api.EntryKey) bool { return indexOf(entries, key) >= 0 }

// editData makes a new step of what plan returns. If that gives something inside an entry
// another name, what refers to it follows.
func (w *Workbench) editData(at Place, plan func() ([]data.Edit, error)) (err error) {
	w.s.update(func() {
		var edits []data.Edit
		if edits, err = plan(); err != nil {
			return
		}
		edits, inScenes, follow := edits, []documentEdit(nil), false
		for _, edit := range slices.Clone(edits) {
			from, to, ok := w.s.renamedInside(edit)
			if !ok {
				continue
			}
			changes, more, failed := w.s.redirecting(from, to)
			if err = failed; err != nil {
				return
			}
			edits, inScenes = append(edits, changes...), append(inScenes, more...)
			follow = follow || len(changes)+len(more) > 0
		}
		var ready []documentEdit
		if ready, err = w.s.prepared(edits); err == nil {
			err = w.do(&step{do: append(ready, inScenes...), at: at, restarts: follow})
		}
	})
	return err
}

// editable returns a table, or says why it cannot be edited. Call it with mu held.
func (s *Session) editable(name api.TableName) (*table, error) {
	at := slices.IndexFunc(s.data.tables, func(t *table) bool { return t.Name == name })
	if at < 0 {
		return nil, fmt.Errorf("there is no data named %s", name)
	}
	if reason := s.whyReadOnly(s.data.tables[at]); reason != "" {
		return nil, errors.New(reason)
	}
	return s.data.tables[at], nil
}

// prepared completes edits that are made one after the other, or says why a value in
// them does not fit. Call it with mu held.
func (s *Session) prepared(edits []data.Edit) (ready []documentEdit, err error) {
	after := s.allData()
	var set []data.SetField
	for _, edit := range edits {
		t, err := s.editable(data.TableOf(edit))
		if err != nil {
			return nil, err
		}
		if _, ok := edit.(data.SetField); !ok && t.Name == api.SettingsTable {
			return nil, errors.New("a game has its settings only once")
		}
		if field, ok := edit.(data.SetField); ok {
			field.Value = data.Short(field.Value, valueIn(s.typeOf(t).Fresh, field.Field))
			edit = field
		}
		if field, ok := edit.(data.SetField); ok && field.Value.Kind != 0 {
			at := slices.IndexFunc(after, func(other api.DataTable) bool { return other.Name == t.Name })
			if entry := indexOf(after[at].Entries, field.Key); entry >= 0 {
				field.At = data.PlaceOf(s.data.types.Structs[s.typeOf(t).Struct], after[at].Entries[entry], field.Field)
			}
			edit, set = field, append(set, field)
		}
		if after, _, err = data.Apply(after, edit); err != nil {
			return nil, err
		}
		ready = append(ready, tableEdit{t, edit})
	}
	problems := data.Check(*s.data.types, after)
	for _, field := range set {
		// What was wrong already may stay, also at another place in a list.
		before := problemsIn(s.data.problems, field)
		for _, p := range problemsIn(problems, field) {
			at := slices.IndexFunc(before, func(old data.Problem) bool { return old.Text == p.Text })
			if at < 0 {
				return nil, errors.New(p.String())
			}
			before = slices.Delete(before, at, at+1)
		}
	}
	return ready, nil
}

func valueIn(fields []api.Field, name api.FieldName) api.Value {
	if at := slices.IndexFunc(fields, func(f api.Field) bool { return f.Name == name }); at >= 0 {
		return fields[at].Value
	}
	return api.Value{}
}

// problemsIn returns the problems that are about one field of an entry.
func problemsIn(problems []data.Problem, field data.SetField) (in []data.Problem) {
	for _, p := range problems {
		about := len(p.Path) == 0 || p.Path.First() == field.Field
		if p.Table == field.Table && p.Key == field.Key && about {
			in = append(in, p)
		}
	}
	return in
}

// typeOf returns the type of a table, or nil if the game has none. Call it with mu
// held.
func (s *Session) typeOf(t *table) *api.DataType {
	if s.data.types == nil {
		return nil
	}
	at := slices.IndexFunc(s.data.types.Data, func(typ api.DataType) bool { return typ.Name == t.Name })
	if at < 0 {
		return nil
	}
	return &s.data.types.Data[at]
}

// whyReadOnly says why a table cannot be edited now, or nothing if it can. Call it
// with mu held.
func (s *Session) whyReadOnly(t *table) string {
	switch {
	case t.broken:
		return string(t.path.Base()) + " cannot be read"
	case s.data.types == nil:
		return "the game has not told its types of data yet"
	case s.typeOf(t) == nil:
		return "the game has no type of data named " + string(t.Name)
	}
	return ""
}

// allData returns the data as the game gets it. Call it with mu held.
func (s *Session) allData() (tables []api.DataTable) {
	for _, t := range s.data.tables {
		tables = append(tables, t.DataTable)
	}
	return tables
}

// changeData tells the game about an edit to the data. The game cannot refuse it.
// Call it with mu held.
func (s *Session) changeData(edit data.Edit) {
	s.data.late = true
	s.send(protocol.ChangeData{Edit: edit})
	s.checkData()
}

// followData takes over data files that have changed.
func (s *Session) followData() {
	s.mu.Lock()
	changed := s.compareData(false)
	s.mu.Unlock()
	if changed {
		s.update(func() {})
	}
}

// compareData takes over data files that have changed. Those with unsaved edits
// stay as they are, unless replace is set. It reports if there is something new to
// show. Call it with mu held.
func (s *Session) compareData(replace bool) (changed bool) {
	names, _ := data.Tables(os.DirFS(string(s.dir))) // it fails only for a bad pattern
	if s.data.types != nil {
		for _, typ := range s.data.types.Data {
			names = append(names, typ.Name)
		}
	}
	for _, name := range names {
		if !slices.ContainsFunc(s.data.tables, func(t *table) bool { return t.Name == name }) {
			s.data.tables, changed = append(s.data.tables, newTable(s.dir, name)), true
		}
	}
	slices.SortFunc(s.data.tables, func(a, b *table) int { return cmp.Compare(a.Name, b.Name) })

	loaded := false
	for _, t := range s.data.tables {
		before := t.problem
		if t.compareWithDisk(replace) {
			s.forgetEdits(t)
			loaded = true
		}
		changed = changed || t.problem != before
	}
	s.data.tables = slices.DeleteFunc(s.data.tables, func(t *table) bool { return !slices.Contains(names, t.Name) && !t.unsaved })
	if loaded {
		s.data.late = true
		s.send(protocol.LoadData{Tables: s.allData()})
	}
	if changed || loaded {
		s.checkData()
	}
	return changed || loaded
}

// compareWithDisk takes over the file if it has changed, or notes why not. It
// reports if it did.
func (t *table) compareWithDisk(replace bool) (loaded bool) {
	t.problem, t.broken = "", false
	disk, err := os.ReadFile(string(t.onDisk()))
	if errors.Is(err, fs.ErrNotExist) {
		if t.Name == api.SettingsTable {
			t.problem, t.broken = "the game has no "+string(t.Name)+", which has its settings", true
			return false
		}
		disk, err = nil, nil // the same as a table without entries
	}
	if err == nil && bytes.Equal(disk, t.disk) && (disk == nil) == (t.disk == nil) {
		return false
	}
	var entries []api.DataEntry
	if err == nil && disk != nil {
		entries, err = data.Decode(t.Name, disk)
	}
	switch {
	case err != nil:
		t.problem, t.broken = fmt.Sprintf("%s cannot be read: %v", t.path.Base(), err), true
		return false
	case t.unsaved && !replace:
		t.problem = t.conflict()
		return false
	}
	t.Entries, t.disk, t.saved, t.unsaved = entries, disk, data.Encode(t.Name, entries), false
	return true
}

// checkData finds out what is wrong with the data, and what there is to show of it.
// Call it with mu held when the data, its types or what it can refer to have changed.
func (s *Session) checkData() {
	s.forgetLacks()
	s.data.problems = nil
	var lacking []data.Problem // only the fields show these, because an entry is not filled in at once
	if s.data.types != nil {
		all := s.allData()
		s.data.problems, lacking = data.Check(*s.data.types, all), data.LacksIn(*s.data.types, all, s.whatIsThere())
	}
	s.data.shown = nil
	for _, t := range s.data.tables {
		shown := Table{Name: t.Name, Entries: t.Entries, ReadOnly: s.whyReadOnly(t)}
		if typ := s.typeOf(t); typ != nil {
			shown.Fields, shown.Fresh, shown.Types = s.data.types.Structs[typ.Struct].Fields, typ.Fresh, s.data.types
			shown.Preview, shown.Workbench = typ.Preview, typ.Workbench
		} else {
			shown.Fields = fieldsIn(t.Entries)
		}
		for _, p := range slices.Concat(s.data.problems, lacking) {
			if p.Table == t.Name {
				shown.Problems = append(shown.Problems, p)
			}
		}
		s.data.shown = append(s.data.shown, shown)
	}
	s.showTables()
}

// fieldsIn describes the fields that entries have, as far as that can be told
// without their type.
func fieldsIn(entries []api.DataEntry) (fields []api.FieldShape) {
	for _, e := range entries {
		for _, f := range e.Fields {
			if !slices.ContainsFunc(fields, func(known api.FieldShape) bool { return known.Name == f.Name }) {
				shape := api.Shape{Kind: f.Value.Kind}
				if shape.Kind == api.KindList {
					shape.Item = &api.Shape{} // nothing is known about it
				}
				fields = append(fields, api.FieldShape{Name: f.Name, Shape: shape})
			}
		}
	}
	return fields
}

// dataProblem returns everything that is wrong with the data. Call it with mu held.
func (s *Session) dataProblem() string {
	var all []string
	for _, t := range s.data.tables {
		if t.problem != "" {
			all = append(all, t.problem)
		}
	}
	for _, p := range s.data.problems {
		all = append(all, p.String())
	}
	return strings.Join(all, "\n")
}
