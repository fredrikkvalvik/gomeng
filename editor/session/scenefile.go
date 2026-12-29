package session

import (
	"fmt"
	"os"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// sceneDocument is a scene with its file.
type sceneDocument struct {
	*scene.Scene
	file
	templates map[string][]byte // see templateFiles
}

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
func (s *Session) openScene(path string) (*sceneDocument, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("open scene: %w", err)
	}
	doc := &sceneDocument{file: file{path: path, disk: data}}
	doc.Scene, _, err = scene.Decode(s.filesOf(doc), s.inGame(path), data) // the game logs the warnings
	if err != nil {
		return nil, fmt.Errorf("open scene %s: %w", path, err)
	}
	if doc.saved, err = doc.Encode(); err != nil {
		return nil, fmt.Errorf("open scene %s: %w", path, err)
	}
	return doc, nil
}

// use replaces the editor's scene. Call it with mu held.
func (s *Session) use(opened *sceneDocument) {
	s.forgetEdits(s.scene)
	s.scene, s.changes, s.live = opened, nil, nil
	s.problems.edit = ""
}

// followScene takes over the scene file if it has changed, or a template that is in it.
func (s *Session) followScene() {
	s.mu.Lock()
	changed := s.scene != nil && (s.scene.problem != "" || s.scene.hasChanged())
	s.mu.Unlock()
	if changed {
		s.update(s.compareScene)
	}
	s.mu.Lock()
	changed = s.scene != nil && s.scene.templatesChanged(s.dir)
	s.mu.Unlock()
	if changed {
		s.update(s.refill)
	}
}

// compareScene takes over a changed scene file, or says why not. Call it with mu
// held.
func (s *Session) compareScene() {
	if !s.scene.hasChanged() {
		s.scene.problem = ""
		return
	}
	if s.scene.unsaved {
		s.scene.problem = s.scene.conflict()
		return
	}
	opened, err := s.openScene(s.scene.path)
	if err != nil {
		s.scene.problem = err.Error()
		return
	}
	s.use(opened)
	s.loadScene()
}
