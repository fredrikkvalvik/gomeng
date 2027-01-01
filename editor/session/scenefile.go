package session

import (
	"fmt"
	"os"
	"reflect"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// sceneDocument is a scene with its file.
type sceneDocument struct {
	*scene.Scene
	file
	templates map[paths.InGame][]byte // see templateFiles
}

func (d *sceneDocument) isTemplate() bool { return filekind.Of(d.path) == api.RefTemplate }

// sceneEdit is an edit to a scene.
type sceneEdit struct {
	doc  *sceneDocument
	edit scene.Edit
}

func (e sceneEdit) document() document { return e.doc }

func (e sceneEdit) apply() (undo documentEdit, err error) {
	back, err := e.doc.Apply(e.edit)
	return sceneEdit{e.doc, back}, err
}

// openScene reads a scene or template, and the templates that are placed in it.
func (s *Session) openScene(path paths.InGame) (*sceneDocument, error) {
	doc := &sceneDocument{game: s.dir, path: path}
	data, err := os.ReadFile(string(doc.onDisk()))
	if err != nil {
		return nil, fmt.Errorf("open scene: %w", err)
	}
	doc.disk = data
	doc.Scene, _, err = s.components.Decode(s.filesOf(doc), path, data) // the game logs the warnings
	if err != nil {
		return nil, fmt.Errorf("open scene %s: %w", path, err)
	}
	if doc.saved, err = doc.Encode(); err != nil {
		return nil, fmt.Errorf("open scene %s: %w", path, err)
	}
	return doc, nil
}

// learnComponents takes over which components the packages of the game have. The ones in open
// scenes get the fields that they lack, as they would if the scene was opened now. That is no
// edit. Call it with mu held.
func (s *Session) learnComponents(types []api.ComponentType) {
	if s.data.types != nil && reflect.DeepEqual(types, s.data.types.Components) {
		return // a game tells everything again after each reload
	}
	s.components = scene.EngineTypes().Described(types)
	for _, doc := range s.open {
		doc.SetTypes(s.components)
		if stored, _, err := s.components.Decode(s.gameFiles(), doc.path, doc.disk); err == nil {
			if saved, err := stored.Encode(); err == nil {
				doc.saved = saved
			}
		}
		compareWithFile(doc)
	}
}

// sceneAt returns the document of a scene or template that is open, or nil. Call it with mu
// held.
func (s *Session) sceneAt(path paths.InGame) *sceneDocument {
	for _, doc := range s.open {
		if doc.path == path {
			return doc
		}
	}
	return nil
}

// opened returns the document of a scene or template, with its templates as they are now.
// It stays open as long as it is shown or has edits. Call it with mu held.
func (s *Session) opened(path paths.InGame) (*sceneDocument, error) {
	if doc := s.sceneAt(path); doc != nil {
		if templatesDiffer(s.gameFiles(), doc.templates) {
			s.refresh(doc)
		}
		return doc, nil
	}
	doc, err := s.openScene(path)
	if err == nil {
		s.open = append(s.open, doc)
	}
	return doc, err
}

// use makes a document the one that the user sees. The game has to load it then. Call it
// with mu held.
func (s *Session) use(doc *sceneDocument) {
	s.scene, s.live = doc, nil
	s.refused = ""
	s.closeUnused()
}

// enter is use, and the running game goes there, paused. Call it with mu held.
func (s *Session) enter(doc *sceneDocument) {
	s.use(doc)
	s.startOver()
}

// closeUnused forgets the scenes that are neither shown nor have edits, saved or not. Call
// it with mu held.
func (s *Session) closeUnused() {
	s.open = slices.DeleteFunc(s.open, func(doc *sceneDocument) bool {
		isAbout := func(st *step) bool { return st.isAbout(doc) }
		return doc != s.scene && !doc.unsaved && !slices.ContainsFunc(s.past, isAbout) && !slices.ContainsFunc(s.future, isAbout)
	})
}

// readAgain replaces a document by what is in its file now. Call it with mu held.
func (s *Session) readAgain(doc *sceneDocument) error {
	at := slices.Index(s.open, doc)
	if at < 0 {
		return nil // reading another one again has closed it
	}
	now, err := s.openScene(doc.path)
	if err != nil {
		return err
	}
	s.forgetEdits(doc)
	s.open[at] = now
	if doc == s.scene {
		s.use(now)
		s.loadScene()
	} else {
		s.closeUnused()
	}
	return nil
}

// followScene takes over the files of open scenes that have changed, and the templates in
// the one that is shown.
func (s *Session) followScene() {
	s.mu.Lock()
	changed := slices.ContainsFunc(s.open, func(doc *sceneDocument) bool { return doc.problem != "" || doc.hasChanged() })
	s.mu.Unlock()
	if changed {
		s.update(func() {
			for _, doc := range slices.Clone(s.open) {
				s.compareScene(doc)
			}
		})
	}
	s.mu.Lock()
	changed = s.scene != nil && templatesDiffer(s.gameFiles(), s.scene.templates)
	s.mu.Unlock()
	if changed {
		s.update(func() {
			s.refresh(s.scene)
			s.startOver()
		})
	}
}

// compareScene takes over a changed scene file, or says why not. Call it with mu
// held.
func (s *Session) compareScene(doc *sceneDocument) {
	switch {
	case !doc.hasChanged():
		doc.problem = ""
	case doc.unsaved:
		doc.problem = doc.conflict()
	default:
		doc.problem = textOf(s.readAgain(doc))
	}
}
