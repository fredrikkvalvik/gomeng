package session

import (
	"errors"
	"log/slog"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

var errNotStarted = errors.New("the game has not started yet")

// change is a step in the scene that the running game was told to do or undo. It
// may still refuse.
type change struct {
	id      int // of the message
	step    *step
	undoing bool
	edit    scene.Edit
	late    bool // the game that takes over has not seen it
}

// Edit changes the editor's scene, and the running game if there is one. The
// game can still refuse it: then it is undone, and the view says why.
func (s *Session) Edit(edit scene.Edit) error {
	return s.edit(func(*scene.Scene) (scene.Edit, error) { return edit, nil })
}

// Preview makes an edit in the running game only, to show what it would look
// like. Follow it with Edit, or with a Preview of how it was.
func (s *Session) Preview(edit scene.Edit) {
	s.update(func() {
		if s.game == nil || s.moving || s.behind {
			return
		}
		s.live = withEdit(s.live, edit)
		s.send(protocol.Change{Edit: edit}) // without an ID, because there is nothing to take back
	})
}

// Add makes an empty entity that moves with parent, which may be empty. In a
// template, it then moves with the one that all others move with. It returns the
// ID.
func (s *Session) Add(parent string) (id string, err error) {
	err = s.edit(func(current *scene.Scene) (edit scene.Edit, err error) {
		if all := current.Entities(); parent == "" && len(all) > 0 && s.isTemplate(s.scene.path) {
			parent = rootOf(all[0]).ID()
		}
		edit, id = current.NewEntity("Entity", parent)
		return edit, nil
	})
	return id, err
}

func rootOf(e *scene.Entity) *scene.Entity {
	for e.Parent() != nil {
		e = e.Parent()
	}
	return e
}

// Duplicate copies an entity and everything that moves with it. It returns the
// ID of the copy.
func (s *Session) Duplicate(entity string) (id string, err error) {
	err = s.edit(func(current *scene.Scene) (edit scene.Edit, err error) {
		edit, id, err = current.Duplicate(entity)
		return edit, err
	})
	return id, err
}

// Move puts an entity under a parent, right before one that has the same
// parent. Both can be empty, for no parent and for the last place.
func (s *Session) Move(entity, parent, before string) error {
	return s.edit(func(current *scene.Scene) (scene.Edit, error) { return current.Move(entity, parent, before) })
}

// edit makes a new step of what plan returns.
func (s *Session) edit(plan func(*scene.Scene) (scene.Edit, error)) (err error) {
	s.update(func() {
		if s.scene == nil {
			err = errNotStarted
			return
		}
		var edit scene.Edit
		if edit, err = plan(s.scene.Scene); err == nil {
			err = s.do(sceneEdit{s.scene, edit})
		}
	})
	return err
}

// do makes edits as a new step. Call it with mu held.
func (s *Session) do(edits ...documentEdit) error {
	st := &step{do: edits}
	if err := s.take(st, false); err != nil {
		return err
	}
	s.past, s.future = append(s.past, st), nil
	return nil
}

// Undo takes back the last edit, if there is one.
func (s *Session) Undo() {
	s.update(func() { s.travel(&s.past, &s.future, true) })
}

// Redo makes the last undone edit again, if there is one.
func (s *Session) Redo() {
	s.update(func() { s.travel(&s.future, &s.past, false) })
}

// travel takes the last step of from, and moves it to to. Call it with mu held.
func (s *Session) travel(from, to *[]*step, undoing bool) {
	last := len(*from) - 1
	if last < 0 {
		return
	}
	st := (*from)[last]
	if err := s.take(st, undoing); err != nil {
		s.problems.edit = err.Error() // the step stays, for when it is possible
		return
	}
	*from, *to = (*from)[:last], append(*to, st)
}

// take does or undoes a step and tells the game. Call it with mu held.
func (s *Session) take(st *step, undoing bool) error {
	if err := st.apply(undoing); err != nil {
		return err
	}
	s.problems.edit = ""
	for _, e := range st.edits(undoing) {
		compareWithFile(e.document())
		switch e := e.(type) {
		case sceneEdit:
			s.changeScene(change{step: st, undoing: undoing, edit: e.edit})
		}
	}
	return nil
}

// changeScene tells the game about an edit to the scene. Call it with mu held.
func (s *Session) changeScene(c change) {
	s.live = withEdit(s.live, c.edit)
	if s.behind {
		s.loadScene() // this may be the edit that lets the game load it
		return
	}
	if s.game != nil || s.moving {
		s.lastID++
		c.id, c.late = s.lastID, s.moving
		s.changes = append(s.changes, c)
		s.send(protocol.Change{ID: c.id, Edit: c.edit})
	}
}

// takeBack makes the scene what it would be without a change that the game
// refused. Call it with mu held.
func (s *Session) takeBack(refused protocol.Refused) {
	at := slices.IndexFunc(s.changes, func(c change) bool { return c.id == refused.ID })
	if at < 0 {
		return // it depended on one that was refused before, so it is gone already
	}
	s.problems.edit = refused.Reason
	bad := s.changes[at].step
	// Later changes may build on this one, so they are taken back first and
	// then made again where that is possible.
	later := slices.Clone(s.changes[at:])
	s.changes = s.changes[:at]
	for _, c := range slices.Backward(later) {
		if err := c.step.apply(!c.undoing); err != nil {
			slog.Error("refused edit not taken back", "error", err)
			return
		}
	}
	for _, c := range later[1:] {
		if c.step == bad {
			continue
		}
		if err := c.step.apply(c.undoing); err != nil {
			s.forget(c.step)
			continue
		}
		s.changes = append(s.changes, c)
	}
	s.forget(bad)
	s.live = nil
	compareWithFile(s.scene)
}

// forget removes a step from the history. Call it with mu held.
func (s *Session) forget(st *step) { s.forgetAll(func(other *step) bool { return other == st }) }

// forgetEdits removes the steps about a document, because it has been replaced.
// Call it with mu held.
func (s *Session) forgetEdits(doc document) {
	s.forgetAll(func(st *step) bool { return st.isAbout(doc) })
}

func (s *Session) forgetAll(old func(*step) bool) {
	s.past = slices.DeleteFunc(s.past, old)
	s.future = slices.DeleteFunc(s.future, old)
}

// withEdit returns the state as it will be when the game has made the edit, so
// the old value does not come back until then. It returns nil if only the scene
// can tell. Views share states, so it makes a new one.
func withEdit(state *protocol.EntityState, edit scene.Edit) *protocol.EntityState {
	switch edit := edit.(type) {
	case scene.SetField:
		return withField(state, edit)
	case scene.Rename:
		return state // it has no name in it
	}
	return nil
}

func withField(state *protocol.EntityState, edit scene.SetField) *protocol.EntityState {
	if state == nil || state.ID != edit.Entity {
		return state
	}
	if edit.Value.Kind == 0 {
		return nil // only the game knows the default that comes back
	}
	edited := *state
	if edit.Component == scene.TransformIndex {
		if err := value.SetField(&edited.Transform, edit.Field, edit.Value); err != nil {
			return state
		}
		return &edited
	}
	if edit.Component >= len(state.Components) {
		return state
	}
	edited.Components = slices.Clone(state.Components)
	c := &edited.Components[edit.Component]
	c.Fields = slices.Clone(c.Fields)
	for i := range c.Fields {
		if c.Fields[i].Name == edit.Field {
			c.Fields[i].Value = edit.Value
		}
	}
	return &edited
}
