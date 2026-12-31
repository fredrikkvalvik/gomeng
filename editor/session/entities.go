package session

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"os"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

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

// New is an entity to add.
type New struct {
	Name scene.EntityName // empty for one that says nothing
	// Parent is what it moves with. Without one in a template, that is the one that all others
	// move with.
	Parent     scene.EntityID
	Components []scene.ComponentData // but no Transform3D, which it gets by itself
	// Template is placed instead, if it is set. Then Name and Components do not count.
	Template api.TemplateRef
	Place    Spot // nil for that of its parent
}

// Spot is a place for a new entity: OnScreen, InWorld or Under.
type Spot interface{ isSpot() }

// OnScreen is a place on the game's screen, for something in 2D.
type OnScreen struct {
	At   api.Vec2
	View scene.Matrix // from the scene to the screen, for what is not fixed
	Step float64      // where its position stops; 0 for as close as anybody can see
	Unit float64      // of the scene, in pixels: what is fixed counts in those
}

// InWorld is a place in the 3D world.
type InWorld struct{ At api.Vec3 }

// Under is a place relative to the parent, in 2D or 3D like the template that is placed.
type Under struct{ At api.Vec3 }

func (OnScreen) isSpot() {}
func (InWorld) isSpot()  {}
func (Under) isSpot()    {}

// Add makes an entity and returns its ID.
func (s *Session) Add(what New) (id scene.EntityID, err error) {
	err = s.edit(func(current *scene.Scene) (edit scene.Edit, err error) {
		if all := current.Entities(); !what.Parent.IsSet() && len(all) > 0 && s.isTemplate(s.scene.path) {
			what.Parent = scene.MustEntityID(rootOf(all[0]).ID())
		}
		if what.Template.IsSet() {
			edit, id, err = s.place(what)
			return edit, err
		}
		add, made := current.NewEntity(cmp.Or(what.Name, "Entity"), what.Parent)
		made3D, err := put(&add.Entities[0], current.Entity(string(what.Parent)), what.Place)
		if err != nil {
			return nil, err
		}
		add.Entities[0].Components = append(made3D, what.Components...)
		id = made
		return add, nil
	})
	return id, err
}

// place returns the edit that places a template, and the ID of its top entity. Call it with
// mu held.
func (s *Session) place(what New) (scene.Edit, scene.EntityID, error) {
	var none scene.EntityID
	name, parent := what.Template.String(), s.scene.Entity(string(what.Parent))
	t, err := s.components.LoadToPlace(s.filesOf(s.scene), name, s.inGame(s.scene.path))
	if err != nil {
		return nil, none, err
	}
	add, id := s.scene.Place(t, what.Template, what.Parent)
	for i := range add.Entities {
		top := &add.Entities[i]
		if top.ID != id {
			continue
		}
		switch at := what.Place.(type) {
		case InWorld:
			if !t.Is3D() {
				return nil, none, fmt.Errorf("%s is 2D, and this view is of the 3D world. Look through the camera of the game to place it, or give the template a Transform3D", name)
			}
			top.SetPosition3D(inWorld(at, parent))
		case Under:
			if parent != nil && t.Is3D() != parent.Is3D() {
				return nil, none, fmt.Errorf("%s and %s are not both in 3D", name, parent.Name)
			}
			top.Transform.Position = rounded(api.Vec2{X: at.At.X, Y: at.At.Y})
			if t.Is3D() {
				top.Transform.Position = api.Vec2{}
				top.SetPosition3D(rounded3D(at.At))
			}
		case OnScreen:
			if t.Is3D() {
				return nil, none, fmt.Errorf("%s is 3D, and this view is 2D. A new scene can be in 3D", name)
			}
			onScreen(top, at, parent)
		}
	}
	return add, id, nil
}

// put gives a new entity its place, relative to its parent if it has one. It returns the
// components that it needs for that.
func put(e *scene.EntityData, parent *scene.Entity, at Spot) ([]scene.ComponentData, error) {
	in3D := scene.ComponentData{Type: scene.Transform3DComponent}
	switch at := at.(type) {
	case OnScreen:
		onScreen(e, at, parent)
	case InWorld:
		v, err := value.Of(inWorld(at, parent))
		if err != nil {
			return nil, fmt.Errorf("store the place of a new entity: %w", err)
		}
		in3D.Fields = []api.Field{{Name: string(scene.PositionField), Value: v}}
		return []scene.ComponentData{in3D}, nil
	}
	if parent != nil && parent.Is3D() {
		// Or else it would be flat, and nothing 3D could move with it.
		return []scene.ComponentData{in3D}, nil
	}
	return nil, nil
}

// onScreen gives a new entity a place on the screen, relative to its parent if it has one.
func onScreen(e *scene.EntityData, at OnScreen, parent *scene.Entity) {
	view, step := at.View, at.Step
	if parent != nil {
		if parent.IsFixed() {
			view, step = scene.NewTransform().Matrix(), step*at.Unit
		}
		view = view.Mul(parent.Inside())
	}
	if back, ok := view.Inverse(); ok { // or else its parent has no size, and no place is better
		on := back.Apply(at.At)
		if step > 0 {
			on = api.Vec2{X: math.Round(on.X/step) * step, Y: math.Round(on.Y/step) * step}
		}
		e.Transform.Position = rounded(on)
	}
}

// inWorld returns a place in the 3D world, relative to a parent if there is one.
func inWorld(at InWorld, parent *scene.Entity) api.Vec3 {
	place := at.At
	if parent != nil {
		if back, ok := parent.World3D().Inverse(); ok {
			place = back.Apply(place)
		}
	}
	return rounded3D(place)
}

// round leaves out what nobody can see, so that scene files have short numbers.
func round(f float64) float64 { return math.Round(f*100)/100 + 0 } // plus 0 turns -0 into 0

func rounded(v api.Vec2) api.Vec2 { return api.Vec2{X: round(v.X), Y: round(v.Y)} }

func rounded3D(v api.Vec3) api.Vec3 { return api.Vec3{X: round(v.X), Y: round(v.Y), Z: round(v.Z)} }

func rootOf(e *scene.Entity) *scene.Entity {
	for e.Parent() != nil {
		e = e.Parent()
	}
	return e
}

// Duplicate copies an entity and everything that moves with it. It returns the
// ID of the copy.
func (s *Session) Duplicate(entity scene.EntityID) (id scene.EntityID, err error) {
	err = s.edit(func(current *scene.Scene) (edit scene.Edit, err error) {
		edit, id, err = current.Duplicate(entity)
		return edit, err
	})
	return id, err
}

// Move puts an entity, with everything that moves with it, somewhere else in the tree.
func (s *Session) Move(entity scene.EntityID, to scene.Destination) error {
	return s.edit(func(current *scene.Scene) (scene.Edit, error) { return current.Move(entity, to) })
}

// templateOf returns the template that an entity of the open scene comes from.
func (s *Session) templateOf(current *scene.Scene, entity scene.EntityID) (*scene.Template, error) {
	e := current.Entity(string(entity))
	if e == nil || e.Placed() == nil {
		return nil, errors.New("this does not come from a template")
	}
	top := current.Entity(string(e.Placed().Top))
	return s.components.LoadToPlace(s.gameFiles(), top.Placed().Template, "")
}

// Follow makes a field of an entity follow its template again. The component is an index,
// or scene.TransformIndex, also for scene.NameField.
func (s *Session) Follow(entity scene.EntityID, component int, field scene.FieldName) error {
	return s.edit(func(current *scene.Scene) (scene.Edit, error) {
		t, err := s.templateOf(current, entity)
		if err != nil {
			return nil, err
		}
		return current.Follow(t, entity, component, field)
	})
}

// FollowAll makes everything about a placed template follow it again, but not its place.
func (s *Session) FollowAll(entity scene.EntityID) error {
	return s.editAll(func(current *scene.Scene) ([]scene.Edit, error) {
		t, err := s.templateOf(current, entity)
		if err != nil {
			return nil, err
		}
		return current.FollowAll(t, entity)
	})
}

// Unlink makes ordinary entities of a placed template.
func (s *Session) Unlink(entity scene.EntityID) error {
	return s.edit(func(current *scene.Scene) (scene.Edit, error) { return current.Unlink(entity) })
}

// NewTemplateRef returns a reference to a template that can be made, from what the user has
// typed as its name.
func NewTemplateRef(text string) (api.TemplateRef, error) {
	name, err := newName("template", text)
	return api.RefTo[api.TemplateRef](name), err
}

// MakeTemplate makes a template of an entity and everything that moves with it, and puts
// that in its place, linked. Undo brings the entity back, but leaves the file.
func (s *Session) MakeTemplate(entity scene.EntityID, as api.TemplateRef) error {
	made := ""
	err := s.editAll(func(current *scene.Scene) ([]scene.Edit, error) {
		if e := current.Entity(string(entity)); e != nil && e.Parent() == nil && s.isTemplate(s.scene.path) {
			return nil, fmt.Errorf("%q is at the top of a template already", e.Name)
		}
		contents, err := current.MakeTemplate(entity)
		if err != nil {
			return nil, err
		}
		choice, err := s.create("template", as.String(), scene.TemplateDir, contents)
		if err != nil {
			return nil, err
		}
		made = s.fileOf(choice)
		t, err := s.components.LoadToPlace(s.filesOf(s.scene), as.String(), s.inGame(s.scene.path))
		if err != nil {
			return nil, err
		}
		return current.Swap(entity, t, as)
	})
	if err != nil && made != "" {
		return errors.Join(err, os.Remove(made)) // it was not there before
	}
	s.update(func() { s.listScenes() })
	return err
}
