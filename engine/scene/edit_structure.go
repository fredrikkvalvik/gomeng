package scene

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Rename changes the name of an entity.
type Rename struct {
	Entity api.EntityID
	Name   EntityName
	Follow bool // the name is that of its template, as in SetField
}

// AddEntities puts entities in the scene. Scene.NewEntity and Scene.Duplicate
// make one.
type AddEntities struct {
	Entities []EntityData
	At       []int // the index in the scene each one gets, from low to high
}

// RemoveEntity takes an entity and everything that moves with it out of the
// scene.
type RemoveEntity struct{ Entity api.EntityID }

// MoveEntity gives an entity another parent or place in the order. What moves
// with it comes along. Scene.Move makes one.
type MoveEntity struct {
	Entity api.EntityID
	Parent api.EntityID // or empty
	At     []int        // the index the entity and each that moves with it get, from low to high
	// Transform is the entity's new transform. If it is nil, an entity that gets
	// another parent stays where it is. What goes from the screen to something in the
	// 3D world, or back, begins at the origin there.
	Transform *Transform
	// Transform3D is the same for its component of that type, if it has one.
	Transform3D *Transform3D
	// Link is what the entity's Placed becomes, or nil for no change.
	Link *Placed
}

// AddComponent gives an entity a component.
type AddComponent struct {
	Entity    api.EntityID
	Index     int // in Entity.Components
	Component ComponentData
}

// RemoveComponent takes a component off an entity.
type RemoveComponent struct {
	Entity api.EntityID
	Index  int // in Entity.Components
}

func (r Rename) apply(s *Scene) (undo Edit, err error) {
	e, err := s.find(r.Entity)
	if err != nil {
		return nil, err
	}
	undo = Rename{Entity: r.Entity, Name: EntityName(e.Name), Follow: !e.IsOwn(TransformIndex, api.NameField)}
	e.Name = string(r.Name)
	e.setOwn(TransformIndex, api.NameField, !r.Follow)
	return undo, nil
}

func (a AddEntities) apply(s *Scene) (undo Edit, err error) {
	if len(a.Entities) == 0 {
		return nil, errors.New("there are no entities to add")
	}
	added := make([]*Entity, len(a.Entities))
	for i, data := range a.Entities {
		if added[i], _, err = s.types.entity(data); err != nil {
			return nil, err
		}
	}
	entities, err := insert(s.entities, added, a.At)
	if err != nil {
		return nil, err
	}
	next := &Scene{entities: entities}
	fresh := map[api.EntityID]*Entity{}
	for _, e := range added {
		if s.byID[e.id] != nil || fresh[e.id] != nil {
			return nil, fmt.Errorf("there already is an entity %s", e.id)
		}
		fresh[e.id] = e
	}
	find := func(id api.EntityID) *Entity { return cmp.Or(fresh[id], s.byID[id]) }
	for i, data := range a.Entities {
		if err := connect(added[i], data.Parent, find); err != nil {
			return nil, err
		}
	}
	for _, e := range added {
		if err := e.checkSpace(); err != nil {
			return nil, err
		}
	}
	if err := checkLinks(entities, added); err != nil {
		return nil, err
	}
	// One of them, not always the first, must be what the others move with, so
	// that removing it undoes this.
	for _, e := range added {
		if family, _ := next.family(e); len(family) == len(added) {
			s.put(entities, added...)
			return RemoveEntity{Entity: e.id}, nil
		}
	}
	return nil, errors.New("the entities to add do not move together")
}

func (r RemoveEntity) apply(s *Scene) (undo Edit, err error) {
	e, err := s.find(r.Entity)
	if err != nil {
		return nil, err
	}
	if err := s.inTemplate(e); err != nil {
		return nil, err
	}
	family, at := s.family(e)
	add := AddEntities{At: at}
	for _, member := range family {
		data, err := member.data()
		if err != nil {
			return nil, err
		}
		add.Entities = append(add.Entities, data)
	}
	s.take(family)
	return add, nil
}

func (m MoveEntity) apply(s *Scene) (undo Edit, err error) {
	e, err := s.find(m.Entity)
	if err != nil {
		return nil, err
	}
	if err := s.inTemplate(e); err != nil {
		return nil, err
	}
	var parent *Entity
	if m.Parent.IsSet() {
		if parent, err = s.find(m.Parent); err != nil {
			return nil, err
		}
	}
	family, at := s.family(e)
	entities, err := insert(without(s.entities, family), family, m.At)
	if err != nil {
		return nil, err
	}
	before := MoveEntity{Entity: m.Entity, At: at, Transform: new(Transform), Link: e.placed.clone()}
	*before.Transform = e.Transform
	if e.parent != nil {
		before.Parent = e.parent.id
	}
	var in3D *Transform3D
	if places := ComponentsOf[Transform3D](e); len(places) > 0 {
		in3D = places[0]
		before.Transform3D = new(Transform3D)
		*before.Transform3D = *in3D
	}
	world, world3D, space, old := e.World(), e.World3D(), e.Space(), e.parent
	if err := e.SetParent(parent); err != nil {
		return nil, err
	}
	err = s.checkSpaces(e)
	if err == nil {
		err = checkLinks(entities, []*Entity{e})
	}
	if err != nil {
		e.parent = old
		return nil, err
	}
	another := m.Parent != before.Parent
	switch {
	case m.Transform != nil:
		e.Transform = *m.Transform
	case another && e.Space() != space:
		e.Transform.Position = api.Vec2{}
	case another:
		e.Transform = e.Transform.placed(world, parent)
	}
	switch {
	case in3D == nil:
	case m.Transform3D != nil:
		*in3D = *m.Transform3D
	case another:
		*in3D = placed3D(*in3D, world3D, parent)
	}
	switch {
	case m.Link != nil:
		e.placed = m.Link.clone()
	case e.placed != nil: // it looks as before, so its size can have become its own
		if e.Transform.Scale != before.Transform.Scale {
			e.setOwn(TransformIndex, api.ScaleField, true)
		}
		if in3D != nil && in3D.Scale != before.Transform3D.Scale {
			e.setOwn(slices.IndexFunc(e.Components, func(c *Component) bool { return c.Data == in3D }), api.ScaleField, true)
		}
	}
	s.entities = entities
	return before, nil
}

func (a AddComponent) apply(s *Scene) (undo Edit, err error) {
	e, err := s.find(a.Entity)
	if err != nil {
		return nil, err
	}
	if err := s.withoutLink(e); err != nil {
		return nil, err
	}
	if a.Index < 0 || a.Index > len(e.Components) {
		return nil, fmt.Errorf("entity %s: there is no place %d for a component", e, a.Index)
	}
	c, _ := s.types.component(a.Component)
	before := e.Components
	e.Components = slices.Insert(slices.Clone(e.Components), a.Index, c)
	if err := s.checkSpaces(e); err != nil {
		e.Components = before
		return nil, err
	}
	return RemoveComponent{Entity: a.Entity, Index: a.Index}, nil
}

func (r RemoveComponent) apply(s *Scene) (undo Edit, err error) {
	e, err := s.find(r.Entity)
	if err != nil {
		return nil, err
	}
	if err := s.withoutLink(e); err != nil {
		return nil, err
	}
	if r.Index < 0 || r.Index >= len(e.Components) {
		return nil, fmt.Errorf("entity %s: there is no component %d", e, r.Index)
	}
	data, err := e.Components[r.Index].data()
	if err != nil {
		return nil, fmt.Errorf("entity %s: %w", e, err)
	}
	before := e.Components
	e.Components = slices.Delete(slices.Clone(e.Components), r.Index, r.Index+1)
	if err := s.checkSpaces(e); err != nil {
		e.Components = before
		return nil, err
	}
	return AddComponent{Entity: r.Entity, Index: r.Index, Component: data}, nil
}

// NewEntity returns the edit that adds an empty entity at the end, and the ID
// it will have. The parent can be empty.
func (s *Scene) NewEntity(name EntityName, parent api.EntityID) (add AddEntities, id api.EntityID) {
	id = s.unusedID()
	data := EntityData{ID: id, Name: string(name), Parent: parent, Transform: NewTransform()}
	return AddEntities{Entities: []EntityData{data}, At: []int{len(s.entities)}}, id
}

// Duplicate returns the edit that adds a copy of an entity and everything that
// moves with it, right after them, and the ID the copy will have.
func (s *Scene) Duplicate(entity api.EntityID) (add AddEntities, id api.EntityID, err error) {
	e, err := s.find(entity)
	if err != nil {
		return add, id, err
	}
	if err := s.inTemplate(e); err != nil {
		return add, id, err
	}
	family, at := s.family(e)
	for i, member := range family {
		data, err := member.data()
		if err != nil {
			return add, id, err
		}
		if member == e && e.IsOwn(TransformIndex, api.NameField) { // or else it has the name of its template
			data.Name += " copy"
		}
		add.Entities = append(add.Entities, data)
		add.At = append(add.At, slices.Max(at)+1+i)
	}
	copies, ids := copyWithIDs(add.Entities, s.unusedID)
	redirect(copies, ids)
	add.Entities = copies
	return add, add.Entities[slices.Index(family, e)].ID, nil
}

// Destination is where an entity goes in the tree. Without anything, that is the end of the
// scene.
type Destination struct {
	Parent api.EntityID // what it moves with, or empty
	Before api.EntityID // the one that comes right after it and has the same parent, or empty
}

// Move returns the edit that puts an entity somewhere else in the tree.
func (s *Scene) Move(entity api.EntityID, to Destination) (MoveEntity, error) {
	move := MoveEntity{Entity: entity, Parent: to.Parent}
	e, err := s.find(entity)
	if err != nil {
		return move, err
	}
	family, _ := s.family(e)
	rest := &Scene{entities: without(s.entities, family)}
	find := func(id api.EntityID) (*Entity, error) {
		found, err := s.find(id)
		if err == nil && slices.Contains(family, found) {
			err = fmt.Errorf("entity %s moves with %s", found, e)
		}
		return found, err
	}
	at := len(rest.entities)
	switch {
	case to.Before.IsSet():
		next, err := find(to.Before)
		if err != nil {
			return move, err
		}
		at = slices.Index(rest.entities, next)
	case to.Parent.IsSet():
		p, err := find(to.Parent)
		if err != nil {
			return move, err
		}
		_, places := rest.family(p)
		at = slices.Max(places) + 1
	}
	for i := range family {
		move.At = append(move.At, at+i)
	}
	return move, nil
}

// family returns an entity and everything that moves with it, in the order of
// the scene, and the index of each.
func (s *Scene) family(e *Entity) (family []*Entity, at []int) {
	for i, member := range s.entities {
		for p := member; p != nil; p = p.parent {
			if p == e {
				family, at = append(family, member), append(at, i)
				break
			}
		}
	}
	return family, at
}

func without(entities, remove []*Entity) []*Entity {
	return slices.DeleteFunc(slices.Clone(entities), func(e *Entity) bool { return slices.Contains(remove, e) })
}

// insert returns entities with more of them added, each at its own index, or at the end if
// that is beyond it: others can have gone since the index was right.
func insert(entities, add []*Entity, at []int) ([]*Entity, error) {
	if len(at) != len(add) {
		return nil, fmt.Errorf("there are %d places for %d entities", len(at), len(add))
	}
	entities = slices.Clone(entities)
	for i, e := range add {
		if at[i] < 0 || i > 0 && at[i] <= at[i-1] {
			return nil, fmt.Errorf("there is no place %d for entity %s", at[i], e)
		}
		entities = slices.Insert(entities, min(at[i], len(entities)), e)
	}
	return entities, nil
}
