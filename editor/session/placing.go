package session

import (
	"bytes"
	"io/fs"
	"os"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/lacks"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Link is what ties the selected entity to a template.
type Link struct {
	Template string           // its name
	Top      api.EntityID     // of the entity at the top of the placed template
	Own      []scene.OwnField // the fields of the selected entity that do not follow the template
	Problem  string           // why the template is not shown, if it is not
	Kept     int              // how many values were set for what the template no longer has
}

// gameFiles are the files of the game, but templates with unsaved edits are as they are in
// the editor.
type gameFiles struct {
	fs.FS
	unsaved map[paths.InGame]*sceneDocument
	known   map[paths.InGame][]byte // what was read, if that is not nil, to read each once
}

func (f gameFiles) ReadFile(name string) (data []byte, err error) {
	path := paths.NewInGame(name)
	if data, ok := f.known[path]; ok {
		return data, nil
	}
	if doc := f.unsaved[path]; doc != nil {
		data, err = doc.Encode()
	} else {
		data, err = fs.ReadFile(f.FS, name)
	}
	if err == nil && f.known != nil {
		f.known[path] = data
	}
	return data, err
}

// gameFiles returns the files of the game. Call it with mu held, and use it only until then.
func (s *Session) gameFiles() gameFiles {
	f := gameFiles{FS: os.DirFS(string(s.dir)), unsaved: map[paths.InGame]*sceneDocument{}}
	for _, doc := range s.open {
		if doc.unsaved && doc.isTemplate() {
			f.unsaved[doc.path] = doc
		}
	}
	return f
}

// templateFiles remember what was read, to see later if that has changed.
type templateFiles struct {
	gameFiles
	read map[paths.InGame][]byte // nil for a file that is not there
}

func (f templateFiles) ReadFile(name string) ([]byte, error) {
	data, err := f.gameFiles.ReadFile(name)
	if err != nil {
		data = nil
	}
	f.read[paths.NewInGame(name)] = data
	return data, err
}

// filesOf returns the files of the game for a document, which gets to know the templates
// that are read. Call it with mu held.
func (s *Session) filesOf(doc *sceneDocument) templateFiles {
	if doc.templates == nil {
		doc.templates = map[paths.InGame][]byte{}
	}
	return templateFiles{s.gameFiles(), doc.templates}
}

// templatesDiffer says if templates are not what they were when they were read. As for
// other files, a missing one does not count.
func templatesDiffer(files gameFiles, read map[paths.InGame][]byte) bool {
	for path, before := range read {
		now, err := files.ReadFile(string(path))
		if err == nil && (before == nil || !bytes.Equal(now, before)) {
			return true
		}
	}
	return false
}

// refresh makes a scene follow templates that have changed, with the unsaved edits. The
// steps about it can still be undone, unless they could mean other components now.
// Call it with mu held.
func (s *Session) refresh(doc *sceneDocument) {
	s.changes = slices.DeleteFunc(s.changes, func(c change) bool { return c.step.isAbout(doc) })
	before := doc.templates
	doc.templates = nil // those it no longer has do not matter
	text, err := doc.Encode()
	var loaded *scene.Scene
	if err == nil {
		loaded, _, err = s.components.Decode(s.filesOf(doc), doc.path, text)
	}
	if err != nil {
		doc.templates = before
		s.refused = err.Error()
		return
	}
	if sameComponents(doc.Scene, loaded) {
		for _, st := range slices.Concat(s.past, s.future) {
			st.outdated = st.outdated || st.isAbout(doc)
		}
	} else {
		s.forgetEdits(doc)
	}
	doc.Scene = loaded
	compareWithFile(doc)
}

// sameComponents says if the entities that two versions of a scene share have the same
// components in the same order, so that an edit means the same in both.
func sameComponents(a, b *scene.Scene) bool {
	same := func(x, y *scene.Component) bool { return x.Type == y.Type && lacks.NameOf(x) == lacks.NameOf(y) }
	for _, e := range a.Entities() {
		other := b.Entity(e.ID())
		if other != nil && !slices.EqualFunc(e.Components, other.Components, same) {
			return false
		}
	}
	return true
}

// TemplateIs3D says if a template has a place in the 3D world.
func (s *Session) TemplateIs3D(template api.TemplateRef) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, _, err := s.components.LoadTemplate(s.gameFiles(), filekind.FileOf(template))
	if err != nil {
		return false, err
	}
	return t.Is3D(), nil
}

// linkOf returns what ties an entity to a template, or nil.
func linkOf(current *scene.Scene, e *scene.Entity) *Link {
	placed := e.Placed()
	if placed == nil {
		return nil
	}
	top := current.Entity(placed.Top).Placed()
	return &Link{Template: top.Template, Top: placed.Top, Own: placed.Own, Problem: top.Problem, Kept: len(top.Kept)}
}

// IsOwn says if a field of the selected entity does not follow the template.
func (l *Link) IsOwn(component int, field api.FieldName) bool {
	return slices.Contains(l.Own, scene.OwnField{Component: component, Field: field})
}
