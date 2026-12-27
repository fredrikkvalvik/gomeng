package session

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// Table is the data of one type, such as all enemies.
type Table struct {
	Name     string
	Entries  []api.DataEntry
	Fields   []api.FieldShape // of the type; if the game has none, what the entries have
	Fresh    []api.Field      // what an entry has where the file says nothing
	ReadOnly string           // why it cannot be edited now, or nothing
	Problems []data.Problem   // what in it does not fit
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

func newTable(dir, name string) *table {
	return &table{DataTable: api.DataTable{Name: name}, file: file{path: data.FileOf(dir, name), saved: data.Encode(nil)}}
}

func (t *table) Encode() ([]byte, error) { return data.Encode(t.Entries), nil }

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

// EditData changes the data, in the editor and in the running game. It refuses a
// value that does not fit. The place of a new field is worked out here.
func (s *Session) EditData(edit data.Edit) error {
	return s.editData(data.TableOf(edit), func(t *table) (data.Edit, error) {
		if set, ok := edit.(data.SetField); ok {
			return s.fitted(t, set)
		}
		return edit, nil
	})
}

// AddEntry makes an empty entry at the end of a table. It returns the key.
func (s *Session) AddEntry(table string) (key string, err error) {
	err = s.addEntry(table, func(t []api.DataEntry) (e api.DataEntry, at int, err error) {
		e.Key = "new"
		if hasEntry(t, e.Key) {
			e.Key = numberedKey(t, e.Key)
		}
		key = e.Key
		return e, len(t), nil
	})
	return key, err
}

// DuplicateEntry copies an entry and puts the copy right after it. It returns the
// key of the copy.
func (s *Session) DuplicateEntry(table, original string) (key string, err error) {
	err = s.addEntry(table, func(t []api.DataEntry) (e api.DataEntry, at int, err error) {
		at = indexOf(t, original)
		if at < 0 {
			return e, 0, fmt.Errorf("there is no entry %q", original)
		}
		e = t[at]
		e.Key = numberedKey(t, original)
		key = e.Key
		return e, at + 1, nil
	})
	return key, err
}

func (s *Session) addEntry(name string, plan func([]api.DataEntry) (e api.DataEntry, at int, err error)) error {
	return s.editData(name, func(t *table) (data.Edit, error) {
		e, at, err := plan(t.Entries)
		return data.Add{Table: name, Entry: e, At: at}, err
	})
}

// numberedKey returns the first free key that is another one with a number. One
// that has a number already gets another.
func numberedKey(entries []api.DataEntry, key string) string {
	key = keyNumber.ReplaceAllString(key, "")
	for n := 2; ; n++ {
		if numbered := fmt.Sprintf("%s-%d", key, n); !hasEntry(entries, numbered) {
			return numbered
		}
	}
}

// keyNumber is the end of a key that numberedKey has made.
var keyNumber = regexp.MustCompile(`-[0-9]+$`)

func indexOf(entries []api.DataEntry, key string) int {
	return slices.IndexFunc(entries, func(e api.DataEntry) bool { return e.Key == key })
}

func hasEntry(entries []api.DataEntry, key string) bool { return indexOf(entries, key) >= 0 }

// editData makes a new step of what plan returns.
func (s *Session) editData(name string, plan func(*table) (data.Edit, error)) (err error) {
	s.update(func() {
		at := slices.IndexFunc(s.data.tables, func(t *table) bool { return t.Name == name })
		if at < 0 {
			err = fmt.Errorf("there is no data named %s", name)
			return
		}
		t := s.data.tables[at]
		if reason := s.whyReadOnly(t); reason != "" {
			err = errors.New(reason)
			return
		}
		var edit data.Edit
		if edit, err = plan(t); err == nil {
			err = s.do(tableEdit{t, edit})
		}
	})
	return err
}

// fitted completes an edit to a field, or says why the value does not fit. Call it
// with mu held.
func (s *Session) fitted(t *table, set data.SetField) (data.Edit, error) {
	if set.Value.Kind == 0 {
		return set, nil
	}
	if at := indexOf(t.Entries, set.Key); at >= 0 {
		set.At = data.PlaceOf(s.data.types.Structs[s.typeOf(t).Struct], t.Entries[at], set.Field)
	}
	edited, _, err := data.Apply(s.allData(), set)
	if err != nil {
		return nil, err
	}
	for _, p := range data.Check(*s.data.types, edited) {
		isIt := func(old data.Problem) bool { return old.String() == p.String() }
		if !slices.ContainsFunc(s.data.problems, isIt) {
			return nil, errors.New(p.String())
		}
	}
	return set, nil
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
		return filepath.Base(t.path) + " cannot be read"
	case s.data.types == nil:
		return "the game has not told its types of data yet"
	case s.typeOf(t) == nil:
		return "the game has no type of data named " + t.Name
	}
	return ""
}

// allowed says why an edit, new or from the history, cannot be made to the data now.
// Call it with mu held.
func (s *Session) allowed(e tableEdit) error {
	if reason := s.whyReadOnly(e.doc); reason != "" {
		return errors.New(reason)
	}
	switch edit := e.edit.(type) {
	case data.Remove:
		return s.unused(edit.Table, edit.Key, true)
	case data.Rename:
		return s.unused(edit.Table, edit.Key, false)
	}
	return nil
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
	files, _ := data.Files(s.dir) // it fails only for a bad pattern
	names := make([]string, 0, len(files))
	for _, path := range files {
		names = append(names, data.NameOf(path))
	}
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
	slices.SortFunc(s.data.tables, func(a, b *table) int { return strings.Compare(a.Name, b.Name) })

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
	disk, err := os.ReadFile(t.path)
	if errors.Is(err, fs.ErrNotExist) {
		disk, err = nil, nil // the same as a table without entries
	}
	if err == nil && bytes.Equal(disk, t.disk) && (disk == nil) == (t.disk == nil) {
		return false
	}
	var entries []api.DataEntry
	if err == nil && disk != nil {
		entries, err = data.Decode(disk)
	}
	switch {
	case err != nil:
		t.problem, t.broken = fmt.Sprintf("%s cannot be read: %v", filepath.Base(t.path), err), true
		return false
	case t.unsaved && !replace:
		t.problem = t.conflict()
		return false
	}
	t.Entries, t.disk, t.saved, t.unsaved = entries, disk, data.Encode(entries), false
	return true
}

// checkData finds out what is wrong with the data, and what there is to show of it.
// Call it with mu held when the data or its types have changed.
func (s *Session) checkData() {
	s.data.problems = nil
	if s.data.types != nil {
		s.data.problems = data.Check(*s.data.types, s.allData())
	}
	s.data.shown = nil
	for _, t := range s.data.tables {
		shown := Table{Name: t.Name, Entries: t.Entries, ReadOnly: s.whyReadOnly(t)}
		if typ := s.typeOf(t); typ != nil {
			shown.Fields, shown.Fresh = s.data.types.Structs[typ.Struct].Fields, typ.Fresh
		} else {
			shown.Fields = fieldsIn(t.Entries)
		}
		for _, p := range s.data.problems {
			if p.Table == t.Name {
				shown.Problems = append(shown.Problems, p)
			}
		}
		s.data.shown = append(s.data.shown, shown)
	}
}

// fieldsIn describes the fields that entries have, as far as that can be told
// without their type.
func fieldsIn(entries []api.DataEntry) (fields []api.FieldShape) {
	for _, e := range entries {
		for _, f := range e.Fields {
			if !slices.ContainsFunc(fields, func(known api.FieldShape) bool { return known.Name == f.Name }) {
				fields = append(fields, api.FieldShape{Name: f.Name, Shape: api.Shape{Kind: f.Value.Kind}})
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
