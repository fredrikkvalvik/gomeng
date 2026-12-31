// Package scene holds the entities of a game and stores them in files. It does
// not draw anything, so it works without a window.
package scene

import (
	"crypto/rand"
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Scene is a set of entities, in a fixed order.
type Scene struct {
	entities []*Entity
	byID     map[EntityID]*Entity // the same ones; put and take keep it so
	types    *Catalogue
	unknown  []api.Field // from the file; kept when saving
}

// Entity is a thing in the game. What it looks like and does comes from its
// components.
type Entity struct {
	Name       string
	Transform  Transform
	Components []*Component

	id      EntityID
	parent  *Entity
	unknown []api.Field // from the file; kept when saving
	placed  *Placed
}

// New returns an empty scene with the types of the engine.
func New() *Scene { return &Scene{types: EngineTypes(), byID: map[EntityID]*Entity{}} }

// Add creates an entity with a new ID.
func (s *Scene) Add(name string) *Entity {
	e := &Entity{id: s.unusedID(), Name: name, Transform: NewTransform()}
	s.put(append(s.entities, e), e)
	return e
}

// put makes entities those of the scene, of which some are new.
func (s *Scene) put(entities []*Entity, added ...*Entity) {
	s.entities = entities
	for _, e := range added {
		s.byID[e.id] = e
	}
}

// take removes entities from the scene.
func (s *Scene) take(gone []*Entity) {
	s.entities = without(s.entities, gone)
	for _, e := range gone {
		delete(s.byID, e.id)
	}
}

func (s *Scene) unusedID() EntityID {
	id := EntityID(NewID())
	for s.byID[id] != nil {
		id = EntityID(NewID())
	}
	return id
}

// Entities returns all entities, in order.
func (s *Scene) Entities() []*Entity { return slices.Clone(s.entities) }

// Entity returns the entity with the given ID, or nil. Its ID is a plain string, like that of
// ID, until the rest of the engine has an EntityID too.
func (s *Scene) Entity(id string) *Entity { return s.byID[EntityID(id)] }

// ID returns the entity's ID, which never changes.
func (e *Entity) ID() string { return string(e.id) }

// Parent returns the entity this one moves with, or nil.
func (e *Entity) Parent() *Entity { return e.parent }

// SetParent makes e move with parent, or on its own if parent is nil. It fails
// if parent is e itself or moves with e.
func (e *Entity) SetParent(parent *Entity) error {
	for p := parent; p != nil; p = p.parent {
		if p == e {
			return fmt.Errorf("entity %s cannot have %s as its parent: that makes a loop", e, parent)
		}
	}
	e.parent = parent
	return nil
}

// World returns the matrix from the entity's own space to the scene's.
//
// What is flat in the 3D world has no place in the scene, and then it is the matrix to the
// plane of its Space.
func (e *Entity) World() Matrix {
	m := e.inParent()
	for !e.Is3D() && e.parent != nil {
		e = e.parent
		m = e.inParent().Mul(m)
	}
	return m
}

// inParent returns the matrix from the entity's own space to its parent's. A grid in the
// parent only counts for the position, so nothing gets skewed by it.
func (e *Entity) inParent() Matrix {
	if e.Is3D() {
		return NewTransform().Matrix()
	}
	m := e.Transform.Matrix()
	if e.parent != nil {
		at := e.parent.Grid().Apply(e.Transform.Position)
		m.X, m.Y = at.X, at.Y
	}
	return m
}

// Grid returns the matrix from the grid in an entity to the entity's own space. The
// positions of its children are on it, and the cells of its map. It is that of a
// Projection, or changes nothing. A map passes on the grid that it lies on.
func (e *Entity) Grid() Matrix {
	for ; e != nil; e = e.parent {
		if p := ComponentsOf[Projection](e); len(p) > 0 {
			return Matrix{A: p[0].Right.X, B: p[0].Right.Y, C: p[0].Down.X, D: p[0].Down.Y}
		}
		if !Has[Tilemap](e) || e.Is3D() {
			break
		}
	}
	return NewTransform().Matrix()
}

// Inside returns the matrix from the positions of the entity's children to the scene.
func (e *Entity) Inside() Matrix { return e.World().Mul(e.Grid()) }

// Layer returns the layer the entity is drawn in: its own and those of its
// parents, added up. Higher ones are on top.
func (e *Entity) Layer() int {
	layer := 0
	for ; e != nil; e = e.parent {
		layer += e.Transform.Layer
	}
	return layer
}

// IsFixed says if the entity, or one it moves with, is Fixed or anchored to the
// screen.
func (e *Entity) IsFixed() bool {
	for ; e != nil; e = e.parent {
		if Has[Fixed](e) || e.parent == nil && Has[Anchor](e) {
			return true
		}
	}
	return false
}

// IsRealtime says if the entity, or one it moves with, is Realtime.
func (e *Entity) IsRealtime() bool {
	for ; e != nil; e = e.parent {
		if Has[Realtime](e) {
			return true
		}
	}
	return false
}

// IsHidden says if the entity, or one it moves with, is hidden.
func (e *Entity) IsHidden() bool {
	for ; e != nil; e = e.parent {
		if e.Transform.Hidden {
			return true
		}
	}
	return false
}

// PlacedBy says what decides the entity's position, or nothing if that is the
// position itself.
func (e *Entity) PlacedBy() string {
	switch {
	case e.Is3D():
		return "its Transform3D"
	case Has[Anchor](e):
		return "its Anchor"
	case e.parent != nil && Has[Stack](e.parent):
		return "the Stack of " + e.parent.String()
	}
	return ""
}

// MovesWith says if other is the entity itself or one of its parents.
func (e *Entity) MovesWith(other *Entity) bool {
	for ; e != nil; e = e.parent {
		if e == other {
			return true
		}
	}
	return false
}

// String describes the entity in messages.
func (e *Entity) String() string { return fmt.Sprintf("%q (%s)", e.Name, e.id) }

// NewID returns a short random ID. It is random rather than counted so that
// entities added on two git branches do not clash.
func NewID() string {
	const letters = "abcdefghjkmnpqrstuvwxyz23456789"
	random := make([]byte, 6)
	rand.Read(random)
	for i, b := range random {
		random[i] = letters[int(b)%len(letters)]
	}
	return string(random)
}
