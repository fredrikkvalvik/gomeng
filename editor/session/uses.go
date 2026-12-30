package session

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/project"
)

// Use is a place that refers to something.
type Use struct {
	data.Reference        // without a Path for an entity that is a placed template
	At             Place  // the entry or the entity that has it
	In             string // what that is called
}

func (u Use) String() string { return strings.Join(append([]string{u.In}, u.Path...), ", ") }

func entryIn(table, key string) string {
	if table == api.SettingsTable {
		return "game settings"
	}
	return table + " " + key
}

// inWords is what messages call a target.
func inWords(t data.Target) string {
	if t.Kind.What == api.RefData {
		return entryIn(t.Kind.Table, t.Name)
	}
	return t.Name
}

func entryTarget(table, key string) data.Target {
	return data.Target{Kind: api.RefKind{What: api.RefData, Table: table}, Name: key}
}

// TargetAt returns what fields have for the entry, scene or template at a place.
func TargetAt(at Place) data.Target {
	if at.Table != "" {
		return entryTarget(at.Table, at.Key)
	}
	kind := api.RefScene
	if filepath.Dir(at.Scene) == scene.TemplateDir {
		kind = api.RefTemplate
	}
	return data.Target{Kind: api.RefKind{What: kind}, Name: SceneTitle(filepath.Base(at.Scene))}
}

// PlaceOf is the reverse of TargetAt. It returns false for a file that is not edited here.
func PlaceOf(t data.Target) (Place, bool) {
	switch t.Kind.What {
	case api.RefData:
		return Place{Table: t.Kind.Table, Key: t.Name}, true
	case api.RefScene:
		return Place{Scene: t.Name + sceneExt}, true
	case api.RefTemplate:
		return Place{Scene: filepath.Join(scene.TemplateDir, t.Name+sceneExt)}, true
	}
	return Place{}, false
}

// Uses returns every place that refers to something: in entries, and in scripts and
// components in scenes and templates. A placed template refers to its template. What is
// open counts as it is in the editor. What a placed template has from its template only
// counts there. It looks at all files, so it is not for something that happens all the time.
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
	for _, t := range s.data.tables {
		if typ := s.typeOf(t); typ != nil {
			for _, e := range t.Entries {
				for _, r := range data.References(types, types.Structs[typ.Struct].Fields, e.Fields) {
					uses = append(uses, Use{r, Place{Table: t.Name, Key: e.Key}, entryIn(t.Name, e.Key)})
				}
			}
		}
	}
	files := s.gameFiles()
	files.known = map[string][]byte{}
	for _, name := range slices.Concat(s.scenes, s.templates) {
		inScene, err := s.usesIn(name, files)
		if err != nil {
			return nil, err
		}
		uses = append(uses, inScene...)
	}
	return uses, nil
}

// fileUses is what a scene or template that is not open refers to, for as long as nothing
// it depends on has changed.
type fileUses struct {
	types     *api.Types
	disk      []byte
	templates map[string][]byte
	uses      []Use
}

// usesIn returns every place in a scene or template that refers to an entry. Call it with
// mu held.
func (s *Session) usesIn(name string, files gameFiles) ([]Use, error) {
	path := s.fileOf(name)
	if doc := s.sceneAt(path); doc != nil {
		return s.usesOf(name, doc)
	}
	if last, ok := s.lastUses[name]; ok && last.types == s.data.types {
		if disk, err := files.ReadFile(s.inGame(path)); err == nil && bytes.Equal(disk, last.disk) && !templatesDiffer(files, last.templates) {
			return last.uses, nil
		}
	}
	doc, err := s.openScene(path)
	if err != nil {
		return nil, err
	}
	uses, err := s.usesOf(name, doc)
	if err != nil {
		return nil, err
	}
	if s.lastUses == nil {
		s.lastUses = map[string]fileUses{}
	}
	s.lastUses[name] = fileUses{types: s.data.types, disk: doc.disk, templates: doc.templates, uses: uses}
	return uses, nil
}

func (s *Session) usesOf(name string, doc *sceneDocument) (uses []Use, err error) {
	for _, e := range doc.Entities() {
		at, in := Place{Scene: name, Entity: e.ID()}, SceneTitle(name)+", "+e.Name
		if p := e.Placed(); p != nil && p.Top == e.ID() {
			uses = append(uses, Use{data.Reference{To: data.Target{Kind: api.TemplateRef{}.RefersTo(), Name: p.Template}}, at, in})
		}
		for i, c := range e.Components {
			label, known, fields, err := s.fieldsOf(c)
			if err != nil {
				return nil, err
			}
			for _, r := range data.References(*s.data.types, known, e.OwnFields(i, fields)) {
				uses = append(uses, Use{r, at, in + ", " + label})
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
		return c.Type, s.components.Fields(c.Type), fields, err
	}
	at := slices.IndexFunc(s.data.types.Scripts, func(t api.ScriptType) bool { return t.Name == script.Name })
	if at < 0 {
		return script.Name, nil, nil, nil
	}
	return script.Name, s.data.types.Scripts[at].Fields, script.Fields.Fields, nil
}

// unused returns an error that lists what refers to things that are gone, if
// something does. Call it with mu held, and only when the types are known.
func (s *Session) unused(gone []data.Target) error {
	if len(gone) == 0 {
		return nil
	}
	uses, err := s.uses()
	if err != nil {
		return fmt.Errorf("cannot find out what uses %s: %w", inWords(gone[0]), err)
	}
	for _, to := range gone {
		var lines []string
		for _, u := range uses {
			if u.To == to {
				lines = append(lines, u.String())
			}
		}
		if len(lines) > 0 {
			return errors.New(inWords(to) + " cannot go, because it is used here:\n" + strings.Join(lines, "\n"))
		}
	}
	return nil
}

// RenameEntry gives an entry another key, and changes what refers to it in the data and in
// all scenes and templates. Those stay open, unsaved. A game that has seen the old key
// starts over. Only the main workbench can do that.
func (w *Workbench) RenameEntry(table, key, to string) (err error) {
	w.s.update(func() {
		var edits []documentEdit
		if edits, err = w.s.renaming(table, key, to); err == nil {
			err = w.do(&step{do: edits, restarts: len(edits) > 1})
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
	var scenes []*sceneDocument
	renamed := entryTarget(table, key)
	for _, u := range uses {
		if u.To != renamed || u.At.Scene == "" {
			continue
		}
		doc, err := s.opened(s.fileOf(u.At.Scene))
		if err != nil {
			return nil, err
		}
		if !slices.Contains(scenes, doc) {
			scenes = append(scenes, doc)
		}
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
			for _, f := range data.Redirect(types, types.Structs[typ.Struct].Fields, e.Fields, renamed.Kind, keys) {
				changes = append(changes, data.SetField{Table: t.Name, Key: e.Key, Field: f.Name, Value: f.Value})
			}
		}
	}
	// Last, because an entry can refer to itself.
	if edits, err = s.prepared(append(changes, data.Rename{Table: table, Key: key, To: to})); err != nil {
		return nil, err
	}
	for _, doc := range scenes {
		for _, e := range doc.Entities() {
			for i, c := range e.Components {
				_, known, fields, err := s.fieldsOf(c)
				if err != nil {
					return nil, err
				}
				for _, f := range data.Redirect(types, known, e.OwnFields(i, fields), renamed.Kind, keys) {
					edits = append(edits, sceneEdit{doc, scene.SetField{Entity: e.ID(), Component: i, Field: f.Name, Value: f.Value}})
				}
			}
		}
	}
	return edits, nil
}

// UsesInCode finds a key in the Go code of the game. It cannot tell which table the
// code means, and does not find a key that is put together from parts.
func (s *Session) UsesInCode(key string) (uses []CodeLine, err error) {
	quoted := []byte(strconv.Quote(key))
	err = project.WalkCode(s.dir, func(path string, code []byte) error {
		for i, line := range bytes.Split(code, []byte("\n")) {
			if bytes.Contains(line, quoted) {
				uses = append(uses, CodeLine{path, i + 1})
			}
		}
		return nil
	})
	return uses, err
}
