package session

import (
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/lacks"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// whatIsThere returns what says if something is there that a reference points to, but for
// entities. Call it with mu held, and use it only until then.
func (s *Session) whatIsThere() func(data.Target) bool {
	return data.Has(s.allData(), func(to data.Target) bool {
		switch {
		case to.Kind.What == api.RefScene:
			return slices.Contains(s.scenes, filekind.Path(to.Kind.What, to.Name))
		case to.Kind.What == api.RefTemplate:
			return slices.Contains(s.templates, filekind.Path(to.Kind.What, to.Name))
		case to.Kind.What == api.RefFont && to.Name == api.PixelFont.String():
			return true
		case to.Kind.What == api.RefModelAnimation:
			return s.models.Has(os.DirFS(string(s.dir)), api.RefTo[api.ModelAnimationRef](to.Name))
		}
		_, err := os.Stat(string(filekind.Path(to.Kind.What, to.Name).OnDisk(s.dir)))
		return !errors.Is(err, fs.ErrNotExist)
	})
}

// lackingIn says which entities of a scene lack something: a reference is empty or points to
// nothing.
type lackingIn struct {
	scene    *scene.Scene
	entities map[api.EntityID]bool
}

// lacks says if an entity of the scene that is shown lacks something. It only looks again when
// the scene is another one or after forgetLacks. Call it with mu held.
func (s *Session) lacks(id api.EntityID) bool {
	if s.data.types == nil {
		return false
	}
	if s.lacking.scene != s.scene.Scene {
		s.lacking = lackingIn{s.scene.Scene, map[api.EntityID]bool{}}
		for _, lack := range lacks.In(s.scene.Scene, *s.data.types, s.whatIsThere()) {
			s.lacking.entities[lack.Entity.ID()] = true
		}
	}
	return s.lacking.entities[id]
}

// forgetLacks is for when the scene, or something that it can refer to, has changed. Call it
// with mu held.
func (s *Session) forgetLacks() { s.lacking = lackingIn{} }

// leaving returns the name of an entity that some edits are about to take away, or nothing.
func leaving(edits []documentEdit) string {
	var in func(doc *sceneDocument, edit scene.Edit) string
	in = func(doc *sceneDocument, edit scene.Edit) string {
		switch edit := edit.(type) {
		case scene.RemoveEntity:
			if e := doc.Entity(edit.Entity); e != nil {
				return e.Name
			}
		case scene.Together:
			for _, e := range edit.Edits {
				if name := in(doc, e); name != "" {
					return name
				}
			}
		}
		return ""
	}
	for _, e := range edits {
		if e, ok := e.(sceneEdit); ok {
			if name := in(e.doc, e.edit); name != "" {
				return name
			}
		}
	}
	return ""
}

// lost returns what refers to entities that are not there, in all scenes and templates. Call
// it with mu held.
func (s *Session) lost() (all []string, err error) {
	if s.data.types == nil {
		return nil, nil
	}
	uses, err := s.uses()
	for _, u := range uses {
		if u.lost {
			all = append(all, u.String())
		}
	}
	return all, err
}

// needed returns an error if something refers to an entity that has just gone. before is what
// lost has returned while it was there. Call it with mu held.
func (s *Session) needed(name string, before []string) error {
	now, err := s.lost()
	if err != nil {
		return err
	}
	now = slices.DeleteFunc(now, func(use string) bool { return slices.Contains(before, use) })
	if len(now) == 0 {
		return nil
	}
	return inUse(name, now)
}

func inUse(name string, uses []string) error {
	return errors.New(name + " cannot go, because it is used here:\n" + strings.Join(uses, "\n"))
}
