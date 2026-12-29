package session

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Link is what ties the selected entity to a template.
type Link struct {
	Template string           // its name
	Top      string           // the ID of the entity at the top of the placed template
	Own      []scene.OwnField // the fields of the selected entity that do not follow the template
	Problem  string           // why the template is not shown, if it is not
	Kept     int              // how many values were set for what the template no longer has
}

// templateFiles are the files of the game. They remember what was read, to see later if
// that has changed.
type templateFiles struct {
	fs.FS
	read map[string][]byte // by path; nil for a file that is not there
}

func (f templateFiles) ReadFile(name string) ([]byte, error) {
	data, err := fs.ReadFile(f.FS, name)
	if err != nil {
		data = nil
	}
	f.read[name] = data
	return data, err
}

// filesOf returns the files of the game for a document, which gets to know the templates
// that are read. Call it with mu held.
func (s *Session) filesOf(doc *sceneDocument) templateFiles {
	if doc.templates == nil {
		doc.templates = map[string][]byte{}
	}
	return templateFiles{os.DirFS(s.dir), doc.templates}
}

// templatesChanged says if a template that is placed in the scene differs from what was
// read. As for other files, a missing one does not count.
func (doc *sceneDocument) templatesChanged(dir string) bool {
	for name, before := range doc.templates {
		now, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		if err == nil && (before == nil || !bytes.Equal(now, before)) {
			return true
		}
	}
	return false
}

// refill makes the scene follow templates that have changed, with the unsaved edits. Undo
// cannot go back to before that, because it would bring back what was in the old ones. The
// game starts over, paused. Call it with mu held.
func (s *Session) refill() {
	doc := s.scene
	doc.templates = nil // those it no longer has do not matter
	text, err := doc.Encode()
	if err == nil {
		var loaded *scene.Scene
		if loaded, _, err = scene.Decode(s.filesOf(doc), s.inGame(doc.path), text); err == nil {
			doc.Scene = loaded
		}
	}
	if err != nil {
		s.problems.edit = err.Error()
		return
	}
	s.forgetEdits(doc)
	s.changes, s.live = nil, nil
	compareWithFile(doc)
	s.startOver()
}

// inGame returns the path of a file as the game writes it, relative to its folder.
func (s *Session) inGame(path string) string {
	if relative, err := filepath.Rel(s.dir, path); err == nil {
		path = relative
	}
	return filepath.ToSlash(path)
}

// TemplateIs3D says if a template has a place in the 3D world. The name is that of its
// file, as the view has it.
func (s *Session) TemplateIs3D(name string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, _, err := scene.LoadTemplate(os.DirFS(s.dir), s.inGame(s.fileOf(name)))
	if err != nil {
		return false, err
	}
	return t.Is3D(), nil
}

// place returns the edit that places a template, and the ID of its top entity. Call it with
// mu held.
func (s *Session) place(what New, parent *scene.Entity) (scene.Edit, string, error) {
	name := SceneTitle(filepath.Base(what.Template))
	t, err := scene.LoadToPlace(s.filesOf(s.scene), name, s.inGame(s.scene.path))
	if err != nil {
		return nil, "", err
	}
	under := ""
	if parent != nil {
		under = parent.ID()
	}
	add, id := s.scene.Place(t, name, under)
	for i := range add.Entities {
		top := &add.Entities[i]
		if top.ID != id {
			continue
		}
		switch at := what.Place.(type) {
		case InWorld:
			if !t.Is3D() {
				return nil, "", fmt.Errorf("%s is 2D, and this view is of the 3D world. Look through the camera of the game to place it, or give the template a Transform3D", name)
			}
			top.SetPosition3D(inWorld(at, parent))
		case OnScreen:
			if t.Is3D() {
				return nil, "", fmt.Errorf("%s is 3D, and this view is 2D. A new scene can be in 3D", name)
			}
			onScreen(top, at, parent)
		}
	}
	return add, id, nil
}

// templateOf returns the template that an entity of the open scene comes from.
func (s *Session) templateOf(current *scene.Scene, entity string) (*scene.Template, error) {
	e := current.Entity(entity)
	if e == nil || e.Placed() == nil {
		return nil, errors.New("this does not come from a template")
	}
	top := current.Entity(e.Placed().Top)
	return scene.LoadToPlace(os.DirFS(s.dir), top.Placed().Template, "")
}

// Follow makes a field of an entity follow its template again. The component is an index,
// or scene.TransformIndex, also for scene.NameField.
func (s *Session) Follow(entity string, component int, field string) error {
	return s.edit(func(current *scene.Scene) (scene.Edit, error) {
		t, err := s.templateOf(current, entity)
		if err != nil {
			return nil, err
		}
		return current.Follow(t, entity, component, field)
	})
}

// FollowAll makes everything about a placed template follow it again, but not its place.
func (s *Session) FollowAll(entity string) error {
	return s.editAll(func(current *scene.Scene) ([]scene.Edit, error) {
		t, err := s.templateOf(current, entity)
		if err != nil {
			return nil, err
		}
		return current.FollowAll(t, entity)
	})
}

// Unlink makes ordinary entities of a placed template.
func (s *Session) Unlink(entity string) error {
	return s.edit(func(current *scene.Scene) (scene.Edit, error) { return current.Unlink(entity) })
}

// MakeTemplate makes a template of an entity and everything that moves with it, and puts
// that in its place, linked. Undo brings the entity back, but leaves the file.
func (s *Session) MakeTemplate(entity, name string) error {
	name, err := newName("template", name)
	if err != nil {
		return err
	}
	made := ""
	err = s.editAll(func(current *scene.Scene) ([]scene.Edit, error) {
		if e := current.Entity(entity); e != nil && e.Parent() == nil && s.isTemplate(s.scene.path) {
			return nil, fmt.Errorf("%q is at the top of a template already", e.Name)
		}
		contents, err := current.MakeTemplate(entity)
		if err != nil {
			return nil, err
		}
		choice, err := s.create("template", name, scene.TemplateDir, contents)
		if err != nil {
			return nil, err
		}
		made = s.fileOf(choice)
		t, err := scene.LoadToPlace(s.filesOf(s.scene), name, s.inGame(s.scene.path))
		if err != nil {
			return nil, err
		}
		return current.Swap(entity, t, name)
	})
	if err != nil && made != "" {
		return errors.Join(err, os.Remove(made)) // it was not there before
	}
	s.update(func() { s.listScenes() })
	return err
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
func (l *Link) IsOwn(component int, field string) bool {
	return slices.Contains(l.Own, scene.OwnField{Component: component, Field: field})
}

// inWorld returns a place in the 3D world, relative to a parent if there is one.
func inWorld(at InWorld, parent *scene.Entity) api.Vec3 {
	place := at.At
	if parent != nil {
		if back, ok := parent.World3D().Inverse(); ok {
			place = back.Apply(place)
		}
	}
	return api.Vec3{X: round(place.X), Y: round(place.Y), Z: round(place.Z)}
}
