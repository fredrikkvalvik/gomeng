package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const sceneExt = ".toml"

// OpenScene edits another scene or template of the game, by the name of its file
// as the view has it. The running game loads it, paused. The last one stays open if it
// has edits.
func (s *Session) OpenScene(name string) (err error) {
	s.update(func() {
		if s.scene == nil {
			err = errNotStarted
			return
		}
		path := s.fileOf(name)
		if path == s.scene.path {
			return
		}
		var doc *sceneDocument
		if doc, err = s.opened(path); err != nil {
			return
		}
		s.enter(doc)
		s.listScenes()
	})
	return err
}

// NewScene makes an empty scene and opens it, as OpenScene does. One in 3D begins with a
// camera, a sun and a ground.
func (s *Session) NewScene(name string, in3D bool) error {
	start := scene.New
	if in3D {
		start = scene.New3D
	}
	return s.newFile("scene", name, func(string) (*scene.Scene, string) { return start(), "" })
}

// CopyScene makes a scene that begins as another one is now, also with its unsaved edits,
// and opens it. of is the name of its file.
func (s *Session) CopyScene(of, name string) error {
	name, err := newName("scene", name)
	if err != nil {
		return err
	}
	s.mu.Lock()
	choice := ""
	if s.scene == nil {
		err = errNotStarted
	} else {
		var doc *sceneDocument
		if doc, err = s.opened(s.fileOf(of)); err == nil {
			choice, err = s.create("scene", name, "", doc.Scene)
		}
	}
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.OpenScene(choice)
}

// NewTemplate makes a template of one empty entity and opens it, as OpenScene
// does.
func (s *Session) NewTemplate(name string) error {
	return s.newFile("template", name, func(name string) (*scene.Scene, string) {
		template := scene.New()
		template.Add(name)
		return template, scene.TemplateDir
	})
}

// DeleteScene deletes the file of a scene or template, as a step that can be undone. It
// refuses if something refers to it, such as the settings of the game. If it is the open one,
// the first scene of the game is opened.
func (s *Session) DeleteScene(name string) (err error) {
	s.update(func() {
		if s.scene == nil || s.data.types == nil {
			err = errNotStarted
			return
		}
		var doc *sceneDocument
		if doc, err = s.opened(s.fileOf(name)); err == nil {
			err = s.do(&step{do: []documentEdit{fileEdit{s, doc, true}}})
			s.closeUnused()
		}
	})
	return err
}

// fileEdit deletes the file of a scene or template, or brings it back. The document stays
// as it was, so that the steps before it fit when it is back. There is nothing to save after it.
type fileEdit struct {
	s      *Session
	doc    *sceneDocument
	delete bool
}

func (e fileEdit) document() document { return e.doc }

// apply only takes the file out of what the session has, or puts it back. finish does the
// same on disk, when nothing speaks against the step.
func (e fileEdit) apply() (undo documentEdit, err error) {
	s, name := e.s, e.s.nameOf(e.doc.path)
	list := &s.scenes
	if s.isTemplate(e.doc.path) {
		list = &s.templates
	}
	if e.delete {
		if len(s.scenes) == 1 && s.scenes[0] == name {
			return nil, fmt.Errorf("%s cannot go, because it is the only scene", SceneTitle(name))
		}
		*list = slices.DeleteFunc(slices.Clone(*list), func(other string) bool { return other == name })
		s.open = slices.DeleteFunc(s.open, func(other *sceneDocument) bool { return other == e.doc })
	} else {
		*list = append(slices.Clone(*list), name)
		slices.Sort(*list)
		s.open = append(s.open, e.doc)
	}
	return fileEdit{s, e.doc, !e.delete}, nil
}

// finish deletes the file or writes it again. The user goes to what is back, and away from
// what is gone.
func (e fileEdit) finish() (err error) {
	s, title := e.s, SceneTitle(e.s.nameOf(e.doc.path))
	next := s.scene
	if e.delete {
		if s.scene == e.doc {
			if next, err = s.opened(s.fileOf(s.firstScene())); err != nil {
				return err
			}
		}
		if err := os.Remove(e.doc.path); err != nil {
			return fmt.Errorf("delete %s: %w", title, err)
		}
	} else {
		next = e.doc
		if err := writeNew(e.doc.path, e.doc.disk); err != nil {
			return fmt.Errorf("bring back %s: %w", title, err)
		}
	}
	if next != s.scene {
		s.enter(next)
	}
	return nil
}

// writeNew writes a file that is not there yet.
func writeNew(path string, contents []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(contents)
	return errors.Join(err, file.Close())
}

// newFile makes a file and opens it. start returns what is in it, and the
// directory if it is not that of the scenes.
func (s *Session) newFile(kind, name string, start func(name string) (*scene.Scene, string)) error {
	name, err := newName(kind, name)
	if err != nil {
		return err
	}
	contents, dir := start(name)
	s.mu.Lock()
	choice, err := s.create(kind, name, dir, contents)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.OpenScene(choice)
}

// newName returns the name for a new scene or template from what the user has typed.
func newName(kind, name string) (string, error) {
	name = strings.TrimSuffix(strings.TrimSpace(name), sceneExt)
	if name == "" || strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\:`) {
		return "", fmt.Errorf("%q cannot be the name of a %s", name, kind)
	}
	return name, nil
}

// create writes a file that is not there yet, and returns what the view calls it. Call it
// with mu held.
func (s *Session) create(kind, name, dir string, contents *scene.Scene) (choice string, err error) {
	if s.scene == nil {
		return "", errNotStarted
	}
	data, err := contents.Encode()
	if err != nil {
		return "", err
	}
	choice = filepath.Join(dir, name+sceneExt)
	path := s.fileOf(choice)
	if err := writeNew(path, data); errors.Is(err, os.ErrExist) {
		return "", fmt.Errorf("there is a %s %s already", kind, name)
	} else if err != nil {
		return "", fmt.Errorf("make a %s: %w", kind, err)
	}
	// One with this name that was deleted cannot come back any more.
	for _, st := range slices.Concat(s.past, s.future) {
		if e, ok := st.do[0].(fileEdit); ok && e.doc.path == path {
			s.forgetEdits(e.doc)
		}
	}
	return choice, nil
}

// scenesDir is where the game's scenes are.
func (s *Session) scenesDir() string { return filepath.Join(s.dir, "scenes") }

// fileOf returns the path of a scene or template, by its name. That of a
// template begins with its directory.
func (s *Session) fileOf(name string) string {
	if filepath.Dir(name) == scene.TemplateDir {
		return filepath.Join(s.dir, name)
	}
	return filepath.Join(s.scenesDir(), name)
}

// nameOf is the reverse of fileOf.
func (s *Session) nameOf(path string) string {
	if s.isTemplate(path) {
		return filepath.Join(scene.TemplateDir, filepath.Base(path))
	}
	return filepath.Base(path)
}

// SceneTitle is what the user calls a scene or template: its name without the
// extension that all of them have.
func SceneTitle(name string) string { return strings.TrimSuffix(name, sceneExt) }

func (s *Session) isTemplate(path string) bool {
	return filepath.Dir(path) == filepath.Join(s.dir, scene.TemplateDir)
}

// listScenes finds out which scenes and templates there are, and what they are under. It reports if that
// has changed. Call it with mu held.
func (s *Session) listScenes() (changed bool) {
	scenes, templates := s.filesIn(s.scenesDir(), s.scenes), s.filesIn(filepath.Join(s.dir, scene.TemplateDir), s.templates)
	changed = !slices.Equal(scenes, s.scenes) || !slices.Equal(templates, s.templates)
	s.scenes, s.templates = scenes, templates
	if changed {
		s.checkData()
	}
	return s.readNames() || changed
}

// filesIn returns the names of the scene files in a directory. before is what
// there was, for when it cannot be read.
func (s *Session) filesIn(dir string, before []string) (names []string) {
	files, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) && dir != s.scenesDir() {
		return nil // not every game has templates
	} else if err != nil {
		return before // a moment without the directory is no news
	}
	for _, f := range files {
		if !f.IsDir() && filepath.Ext(f.Name()) == sceneExt {
			names = append(names, s.nameOf(filepath.Join(dir, f.Name())))
		}
	}
	return names
}

// keepOpen remembers which scene is shown, for the next time.
func (s *Session) keepOpen() {
	s.mu.Lock()
	name := ""
	if s.scene != nil {
		name = s.nameOf(s.scene.path)
	}
	s.mu.Unlock()
	if name != "" && name != s.kept {
		s.kept = name
		s.settings.keepScene(name)
	}
}

// followScenes updates the lists when files come and go.
func (s *Session) followScenes() {
	s.mu.Lock()
	changed := s.scene != nil && s.listScenes()
	s.mu.Unlock()
	if changed {
		s.update(func() {})
	}
}
