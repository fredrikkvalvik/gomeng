package session

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Use is a place that refers to an entry of data.
type Use struct {
	data.Reference
	At Place  // the entry or the entity that has it
	In string // what that is called
}

func (u Use) String() string { return u.In + ", " + strings.Join(u.Path, ", ") }

func entryIn(table, key string) string { return table + " " + key }

// Uses returns every place that refers to an entry: in other entries, and in scripts
// and components in scenes and templates. What is open counts as it is in the editor.
// It reads all scenes, so it is not for something that happens all the time.
func (s *Session) Uses() ([]Use, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.types == nil {
		return nil, errNotStarted
	}
	return s.uses()
}

// uses is Uses for when mu is held and the types are known.
func (s *Session) uses() (uses []Use, err error) {
	types := *s.data.types
	look := func(at Place, in string, known []api.FieldShape, fields []api.Field) {
		for _, r := range data.References(types, known, fields) {
			uses = append(uses, Use{r, at, in})
		}
	}
	for _, t := range s.data.tables {
		if typ := s.typeOf(t); typ != nil {
			for _, e := range t.Entries {
				look(Place{Table: t.Name, Key: e.Key}, entryIn(t.Name, e.Key), types.Structs[typ.Struct].Fields, e.Fields)
			}
		}
	}
	for _, name := range slices.Concat(s.scenes, s.templates) {
		doc := s.scene
		if path := s.fileOf(name); doc == nil || path != doc.path {
			if doc, err = openScene(path); err != nil {
				return nil, err
			}
		}
		for _, e := range doc.Entities() {
			for _, c := range e.Components {
				label, known, fields, err := s.fieldsOf(c)
				if err != nil {
					return nil, err
				}
				look(Place{Scene: name, Entity: e.ID()}, fmt.Sprintf("%s, %s, %s", SceneTitle(name), e.Name, label), known, fields)
			}
		}
	}
	return uses, nil
}

// fieldsOf returns the fields of a component and what they are, and what the user
// calls it. A script that the game does not have has none. Call it with mu held.
func (s *Session) fieldsOf(c *scene.Component) (label string, known []api.FieldShape, fields []api.Field, err error) {
	script, ok := c.Data.(*scene.Script)
	if !ok {
		fields, err = c.Fields()
		return c.Type, scene.ComponentShapes(c.Type), fields, err
	}
	at := slices.IndexFunc(s.data.types.Scripts, func(t api.ScriptType) bool { return t.Name == script.Name })
	if at < 0 {
		return script.Name, nil, nil, nil
	}
	return script.Name, s.data.types.Scripts[at].Fields, script.Fields.Fields, nil
}

// unused returns an error that lists what refers to entries that are gone, if
// something does. Call it with mu held, and only when the types are known.
func (s *Session) unused(gone []Place) error {
	if len(gone) == 0 {
		return nil
	}
	uses, err := s.uses()
	if err != nil {
		return fmt.Errorf("cannot find out what uses %s: %w", entryIn(gone[0].Table, gone[0].Key), err)
	}
	for _, at := range gone {
		var lines []string
		for _, u := range uses {
			if u.Table == at.Table && u.Key == at.Key {
				lines = append(lines, u.String())
			}
		}
		if len(lines) > 0 {
			return errors.New(entryIn(at.Table, at.Key) + " cannot go, because it is used here:\n" + strings.Join(lines, "\n"))
		}
	}
	return nil
}

// RenameEntry gives an entry another key, and changes what refers to it in the data
// and in the open scene. It refuses to if another scene or a template does, because
// undo could not take that back. A game that has seen the old key starts over.
func (s *Session) RenameEntry(table, key, to string) (err error) {
	s.update(func() {
		var edits []documentEdit
		if edits, err = s.renaming(table, key, to); err == nil {
			err = s.do(&step{do: edits, restarts: len(edits) > 1})
		}
	})
	return err
}

// renaming returns the edits that rename an entry. Call it with mu held.
func (s *Session) renaming(table, key, to string) (edits []documentEdit, err error) {
	if _, err := s.editable(table); err != nil {
		return nil, err
	}
	uses, err := s.uses()
	if err != nil {
		return nil, fmt.Errorf("cannot find out what uses %s: %w", entryIn(table, key), err)
	}
	var closed []string
	uses = slices.DeleteFunc(uses, func(u Use) bool { return u.Table != table || u.Key != key })
	for _, u := range uses {
		if u.At.Scene != "" && (s.scene == nil || s.fileOf(u.At.Scene) != s.scene.path) {
			closed = append(closed, u.String())
		}
	}
	if len(closed) > 0 {
		return nil, errors.New(entryIn(table, key) + " cannot be renamed, because these use it and are not open. Choose something else there first:\n" + strings.Join(closed, "\n"))
	}

	keys := map[string]string{key: to}
	types := *s.data.types
	var changes []data.Edit
	for _, t := range s.data.tables {
		typ := s.typeOf(t)
		if typ == nil {
			continue
		}
		for _, e := range t.Entries {
			for _, f := range data.Redirect(types, types.Structs[typ.Struct].Fields, e.Fields, table, keys) {
				changes = append(changes, data.SetField{Table: t.Name, Key: e.Key, Field: f.Name, Value: f.Value})
			}
		}
	}
	// Last, because an entry can refer to itself.
	if edits, err = s.prepared(append(changes, data.Rename{Table: table, Key: key, To: to})); err != nil || s.scene == nil {
		return edits, err
	}
	for _, e := range s.scene.Entities() {
		for i, c := range e.Components {
			_, known, fields, err := s.fieldsOf(c)
			if err != nil {
				return nil, err
			}
			for _, f := range data.Redirect(types, known, fields, table, keys) {
				edits = append(edits, sceneEdit{s.scene, scene.SetField{Entity: e.ID(), Component: i, Field: f.Name, Value: f.Value}})
			}
		}
	}
	return edits, nil
}

// CodeUse is a line of Go code that has the key of an entry as a text.
type CodeUse struct {
	File string // relative to the game's directory
	Line int
}

func (c CodeUse) String() string { return fmt.Sprintf("%s:%d", c.File, c.Line) }

// UsesInCode finds a key in the Go code of the game. It cannot tell which table the
// code means, and does not find a key that is put together from parts.
func (s *Session) UsesInCode(key string) (uses []CodeUse, err error) {
	quoted := []byte(strconv.Quote(key))
	err = filepath.WalkDir(s.dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" {
			return err
		}
		code, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(s.dir, path)
		if err != nil {
			return err
		}
		for i, line := range bytes.Split(code, []byte("\n")) {
			if bytes.Contains(line, quoted) {
				uses = append(uses, CodeUse{name, i + 1})
			}
		}
		return nil
	})
	return uses, err
}
