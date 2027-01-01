package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const sceneExt = ".toml"

// sceneOpenLast has a scene without its folder, and a template with it.
var sceneOpenLast = settings.New("open", "", "The scene that was open last", settings.LocalOnly)

// OpenScene edits another scene or template of the game. The running game loads it, paused.
// The last one stays open if it has edits. Before the first game runs, this only says which one
// that begins with.
func (s *Session) OpenScene(file paths.InGame) (err error) {
	s.update(func() {
		if s.scene == nil {
			if _, err = os.Stat(string(file.OnDisk(s.dir))); err == nil {
				s.wanted = file
			}
			return
		}
		if file == s.scene.path {
			return
		}
		var doc *sceneDocument
		if doc, err = s.opened(file); err != nil {
			return
		}
		s.enter(doc)
		s.listScenes()
	})
	return err
}

// NewScene makes an empty scene and opens it, as OpenScene does. One in 3D begins with a
// camera, a sun and a ground.
func (s *Session) NewScene(as api.SceneRef, in3D bool) error {
	contents := scene.New()
	if in3D {
		contents = scene.New3D()
	}
	return s.newFile(as, contents)
}

// CopyScene makes a scene that begins as another one is now, also with its unsaved edits,
// and opens it.
func (s *Session) CopyScene(of paths.InGame, as api.SceneRef) error {
	s.mu.Lock()
	var file paths.InGame
	var err error
	if s.scene == nil {
		err = errNotStarted
	} else {
		var doc *sceneDocument
		if doc, err = s.opened(of); err == nil {
			file, err = s.create(as, doc.Scene)
		}
	}
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.OpenScene(file)
}

// NewTemplate makes a template of one empty entity and opens it, as OpenScene
// does.
func (s *Session) NewTemplate(as api.TemplateRef) error {
	template := scene.New()
	template.Add(as.String())
	return s.newFile(as, template)
}

// DeleteScene deletes the file of a scene or template, as a step that can be undone. It
// refuses if something refers to it, such as the settings of the game. If it is the open one,
// the first scene of the game is opened.
func (s *Session) DeleteScene(file paths.InGame) (err error) {
	s.update(func() {
		if s.scene == nil || s.data.types == nil {
			err = errNotStarted
			return
		}
		var doc *sceneDocument
		if doc, err = s.opened(file); err == nil {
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
	s, file := e.s, e.doc.path
	list := &s.scenes
	if e.doc.isTemplate() {
		list = &s.templates
	}
	if e.delete {
		if len(s.scenes) == 1 && s.scenes[0] == file {
			return nil, fmt.Errorf("%s cannot go, because it is the only scene", SceneTitle(file))
		}
		*list = slices.DeleteFunc(slices.Clone(*list), func(other paths.InGame) bool { return other == file })
		s.open = slices.DeleteFunc(s.open, func(other *sceneDocument) bool { return other == e.doc })
	} else {
		*list = append(slices.Clone(*list), file)
		slices.Sort(*list)
		s.open = append(s.open, e.doc)
	}
	return fileEdit{s, e.doc, !e.delete}, nil
}

// finish deletes the file or writes it again. The user goes to what is back, and away from
// what is gone.
func (e fileEdit) finish() (err error) {
	s, title := e.s, SceneTitle(e.doc.path)
	next := s.scene
	if e.delete {
		if s.scene == e.doc {
			if next, err = s.opened(s.firstScene()); err != nil {
				return err
			}
		}
		if err := os.Remove(string(e.doc.onDisk())); err != nil {
			return fmt.Errorf("delete %s: %w", title, err)
		}
	} else {
		next = e.doc
		if err := writeNew(e.doc.onDisk(), e.doc.disk); err != nil {
			return fmt.Errorf("bring back %s: %w", title, err)
		}
	}
	if next != s.scene {
		s.enter(next)
	}
	return nil
}

// writeNew writes a file that is not there yet.
func writeNew(path paths.OnDisk, contents []byte) error {
	if err := os.MkdirAll(string(path.Folder()), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(string(path), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(contents)
	return errors.Join(err, file.Close())
}

// newFile makes the file of a scene or template and opens it.
func (s *Session) newFile(as api.Reference, contents *scene.Scene) error {
	s.mu.Lock()
	file, err := s.create(as, contents)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return s.OpenScene(file)
}

// NewSceneRef returns a reference to a scene that can be made, from what the user has typed as
// its name.
func NewSceneRef(text string) (api.SceneRef, error) {
	return newRef[api.SceneRef](text)
}

// newRef returns a reference to a new scene or template.
func newRef[T api.Reference](text string) (as T, err error) {
	name := strings.TrimSuffix(strings.TrimSpace(text), sceneExt)
	if name == "" || strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\:`) {
		return as, fmt.Errorf("%q cannot be the name of a %s", name, as.RefersTo().Title())
	}
	return api.RefTo[T](name), nil
}

// create writes the file of a scene or template that is not there yet, and returns its path.
// Call it with mu held.
func (s *Session) create(as api.Reference, contents *scene.Scene) (file paths.InGame, err error) {
	if s.scene == nil {
		return paths.NoFile, errNotStarted
	}
	data, err := contents.Encode()
	if err != nil {
		return paths.NoFile, err
	}
	file = filekind.FileOf(as)
	if err := writeNew(file.OnDisk(s.dir), data); errors.Is(err, os.ErrExist) {
		return paths.NoFile, fmt.Errorf("there is a %s %s already", as.RefersTo().Title(), as)
	} else if err != nil {
		return paths.NoFile, fmt.Errorf("make a %s: %w", as.RefersTo().Title(), err)
	}
	// One with this name that was deleted cannot come back any more.
	for _, st := range slices.Concat(s.past, s.future) {
		if e, ok := st.do[0].(fileEdit); ok && e.doc.path == file {
			s.forgetEdits(e.doc)
		}
	}
	return file, nil
}

// SceneTitle is what the user calls a scene or template where nothing else says which of them
// it is: a template has its folder before its name.
func SceneTitle(file paths.InGame) string {
	return strings.TrimSuffix(string(file.From(filekind.SceneDir)), sceneExt)
}

// listScenes finds out which scenes and templates there are, and what they are under. It reports if that
// has changed. Call it with mu held.
func (s *Session) listScenes() (changed bool) {
	scenes, templates := s.filesIn(filekind.SceneDir, s.scenes), s.filesIn(filekind.TemplateDir, s.templates)
	changed = !slices.Equal(scenes, s.scenes) || !slices.Equal(templates, s.templates)
	s.scenes, s.templates = scenes, templates
	if changed {
		s.checkData()
	}
	return s.readNames() || changed
}

// filesIn returns the scenes or templates in a folder. before is what there was, for when it
// cannot be read.
func (s *Session) filesIn(folder paths.InGame, before []paths.InGame) (files []paths.InGame) {
	entries, err := os.ReadDir(string(folder.OnDisk(s.dir)))
	if errors.Is(err, os.ErrNotExist) && folder != filekind.SceneDir {
		return nil // not every game has templates
	} else if err != nil {
		return before // a moment without the folder is no news
	}
	for _, f := range entries {
		if !f.IsDir() && filepath.Ext(f.Name()) == sceneExt {
			files = append(files, paths.NewInGame(f.Name()).In(folder))
		}
	}
	return files
}

// keepOpen remembers which scene is shown, for the next time.
func (s *Session) keepOpen() {
	s.mu.Lock()
	var file paths.InGame
	if s.scene != nil {
		file = s.scene.path
	}
	s.mu.Unlock()
	if file.IsSet() && file != s.kept {
		s.kept = file
		s.settings.Keep(sceneOpenLast.To(string(file.From(filekind.SceneDir))))
	}
}

// lastOpen returns the scene or template that keepOpen has remembered, or nothing.
func (s *Session) lastOpen() paths.InGame {
	last := paths.NewInGame(filepath.ToSlash(sceneOpenLast.Get(s.settings)))
	if !last.IsSet() || last.IsIn(filekind.TemplateDir) {
		return last
	}
	return last.In(filekind.SceneDir)
}

// followScenes updates the lists when files come and go, also while there is no game.
func (s *Session) followScenes() {
	s.mu.Lock()
	changed := s.listScenes()
	s.mu.Unlock()
	if changed {
		s.update(func() {})
	}
}
