package session

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/lacks"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Use is a place that refers to something.
type Use struct {
	data.Reference        // without a Path for an entity that is a placed template
	At             Place  // the entry or the entity that has it
	In             string // what that is called
	lost           bool   // it refers to an entity that is not there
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

// TargetAt returns what fields have for the entry, scene, template or entity at a place.
func TargetAt(at Place) data.Target {
	switch {
	case at.Table != "":
		return entryTarget(at.Table, at.Key)
	case at.Entity.IsSet():
		return data.Target{Kind: api.EntityRef{}.RefersTo(), Name: at.Entity.Ref().String(), In: at.Scene}
	}
	kind := api.RefScene
	if filepath.Dir(at.Scene) == scene.TemplateDir {
		kind = api.RefTemplate
	}
	return data.Target{Kind: api.RefKind{What: kind}, Name: SceneTitle(filepath.Base(at.Scene))}
}

// PlaceOf is the reverse of TargetAt. What is inside something else is where that is. It
// returns false for a file that is not edited here.
func PlaceOf(t data.Target) (Place, bool) {
	switch t.Kind.What {
	case api.RefData:
		return Place{Table: t.Kind.Table, Key: t.Name}, true
	case api.RefScene:
		return Place{Scene: t.Name + sceneExt}, true
	case api.RefTemplate:
		return Place{Scene: filepath.Join(scene.TemplateDir, t.Name+sceneExt)}, true
	case api.RefEntity:
		return Place{Scene: t.In, Entity: api.RefTo[api.EntityRef](t.Name).ID()}, true
	}
	if kind, owner, ok := t.Kind.Owner(t.Name); ok {
		return PlaceOf(data.Target{Kind: kind, Name: owner})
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
					uses = append(uses, Use{Reference: r, At: Place{Table: t.Name, Key: e.Key}, In: entryIn(t.Name, e.Key)})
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
	if doc := s.sceneAt(path); doc != nil && !templatesDiffer(files, doc.templates) {
		return s.usesOf(name, doc.Scene)
	} else if doc != nil { // it follows its templates only when it is shown
		text, err := doc.Encode()
		if err != nil {
			return nil, err
		}
		now, _, err := s.components.Decode(files, s.inGame(path), text)
		if err != nil {
			return nil, err
		}
		return s.usesOf(name, now)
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
	uses, err := s.usesOf(name, doc.Scene)
	if err != nil {
		return nil, err
	}
	if s.lastUses == nil {
		s.lastUses = map[string]fileUses{}
	}
	s.lastUses[name] = fileUses{types: s.data.types, disk: doc.disk, templates: doc.templates, uses: uses}
	return uses, nil
}

func (s *Session) usesOf(name string, of *scene.Scene) (uses []Use, err error) {
	for _, e := range of.Entities() {
		at, in := Place{Scene: name, Entity: e.ID()}, SceneTitle(name)+", "+e.Name
		if p := e.Placed(); p != nil && p.Top == e.ID() {
			uses = append(uses, Use{To: data.Target{Kind: api.TemplateRef{}.RefersTo(), Name: p.Template}, At: at, In: in})
		}
		for i, c := range e.Components {
			known, fields, err := lacks.FieldsOf(s.components, *s.data.types, c)
			if err != nil {
				return nil, err
			}
			for _, r := range data.References(*s.data.types, known, e.OwnFields(i, fields)) {
				lost := false
				if r.To.Kind.What == api.RefEntity {
					r.To.In, lost = name, of.Entity(api.RefTo[api.EntityRef](r.To.Name).ID()) == nil
				}
				uses = append(uses, Use{r, at, in + ", " + lacks.NameOf(c), lost})
			}
		}
	}
	return uses, nil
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
			if u.To.IsIn(to) {
				lines = append(lines, u.String())
			}
		}
		if len(lines) > 0 {
			return inUse(inWords(to), lines)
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
	changes, inScenes, err := s.redirecting(entryTarget(table, key), to)
	if err != nil {
		return nil, err
	}
	// Last, because an entry can refer to itself.
	if edits, err = s.prepared(append(changes, data.Rename{Table: table, Key: key, To: to})); err != nil {
		return nil, err
	}
	return append(edits, inScenes...), nil
}

// renamedInside returns what an edit gives another name inside an entry, such as an animation of
// a sheet, and the new name. It is false for all other edits. Call it with mu held.
func (s *Session) renamedInside(edit data.Edit) (from data.Target, to string, ok bool) {
	set, ok := edit.(data.SetField)
	if !ok || s.data.types == nil {
		return from, "", false
	}
	tables := s.allData()
	after, _, err := data.Apply(tables, edit)
	if err != nil {
		return from, "", false // whoever makes the edit says so
	}
	old, now := insideOf(tables, set.Table, set.Key), insideOf(after, set.Table, set.Key)
	gone, made := notIn(now, old), notIn(old, now)
	if len(old) != len(now) || len(gone) != 1 || len(made) != 1 {
		return from, "", false
	}
	return gone[0], made[0].Name, true
}

// insideOf returns what fields can refer to inside an entry.
func insideOf(tables []api.DataTable, table, key string) []data.Target {
	for _, t := range tables {
		if at := indexOf(t.Entries, key); t.Name == table && at >= 0 {
			return data.Inside(table, t.Entries[at])
		}
	}
	return nil
}

// notIn returns those of all that are not in others.
func notIn(others, all []data.Target) []data.Target {
	return slices.DeleteFunc(slices.Clone(all), func(t data.Target) bool { return slices.Contains(others, t) })
}

// redirecting returns the edits that make everything that refers to something, or to what is
// inside it, use its new name: those of the data, which prepared has to complete, and those of
// scenes and templates. Call it with mu held.
func (s *Session) redirecting(from data.Target, to string) (changes []data.Edit, edits []documentEdit, err error) {
	uses, err := s.uses()
	if err != nil {
		return nil, nil, fmt.Errorf("cannot find out what uses %s: %w", inWords(from), err)
	}
	var scenes []*sceneDocument
	for _, u := range uses {
		if !u.To.IsIn(from) || u.At.Scene == "" {
			continue
		}
		doc, err := s.opened(s.fileOf(u.At.Scene))
		if err != nil {
			return nil, nil, err
		}
		if !slices.Contains(scenes, doc) {
			scenes = append(scenes, doc)
		}
	}

	names := map[string]string{from.Name: to}
	types := *s.data.types
	for _, t := range s.data.tables {
		typ := s.typeOf(t)
		if typ == nil {
			continue
		}
		for _, e := range t.Entries {
			for _, f := range data.Redirect(types, types.Structs[typ.Struct].Fields, e.Fields, from.Kind, names) {
				changes = append(changes, data.SetField{Table: t.Name, Key: e.Key, Field: f.Name, Value: f.Value})
			}
		}
	}
	for _, doc := range scenes {
		for _, e := range doc.Entities() {
			for i, c := range e.Components {
				known, fields, err := lacks.FieldsOf(s.components, types, c)
				if err != nil {
					return nil, nil, err
				}
				for _, f := range data.Redirect(types, known, e.OwnFields(i, fields), from.Kind, names) {
					edits = append(edits, sceneEdit{doc, scene.SetField{Entity: e.ID(), Component: i, Field: scene.FieldName(f.Name), Value: f.Value}})
				}
			}
		}
	}
	return changes, edits, nil
}
