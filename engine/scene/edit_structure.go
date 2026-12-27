package scene

import (
	"errors"
	"fmt"
	"slices"
)

// Rename changes the name of an entity.
type Rename struct{ Entity, Name string }

// AddEntities puts entities in the scene. Scene.NewEntity and Scene.Duplicate
// make one.
type AddEntities struct {
	Entities []EntityData
	At       []int // the index in the scene each one gets, from low to high
}

// RemoveEntity takes an entity and everything that moves with it out of the
// scene.
type RemoveEntity struct{ Entity string }

// MoveEntity gives an entity another parent or place in the order. What moves
// with it comes along. Scene.Move makes one.
type MoveEntity struct {
	Entity string
	Parent string // an ID, or empty
	At     []int  // the index the entity and each that moves with it get, from low to high
	// Transform is the entity's new transform. If it is nil, an entity that gets
	// another parent stays where it is on the screen.
	Transform *Transform
}

// AddComponent gives an entity a component.
type AddComponent struct {
	Entity    string
	Index     int // in Entity.Components
	Component ComponentData
}

// RemoveComponent takes a component off an entity.
type RemoveComponent struct {
	Entity string
	Index  int // in Entity.Components
}

func (r Rename) apply(s *Scene) (undo Edit, err error) {
	e, err := s.find(r.Entity)
	if err != nil {
		return nil, err
	}
	undo = Rename{Entity: r.Entity, Name: e.Name}
	e.Name = r.Name
	return undo, nil
}

func (a AddEntities) apply(s *Scene) (undo Edit, err error) {
	if len(a.Entities) == 0 {
		return nil, errors.New("there are no entities to add")
	}
	added := make([]*Entity, len(a.Entities))
	for i, data := range a.Entities {
		if added[i], _, err = entityFrom(data); err != nil {
			return nil, err
		}
	}
	entities, err := insert(s.entities, added, a.At)
	if err != nil {
		return nil, err
	}
	next := &Scene{entities: entities}
	for i, e := range entities {
		if slices.ContainsFunc(entities[:i], func(other *Entity) bool { return other.id == e.id }) {
			return nil, fmt.Errorf("there already is an entity %s", e.id)
		}
	}
	for i, data := range a.Entities {
		if err := next.connect(added[i], data.Parent); err != nil {
			return nil, err
		}
	}
	// One of them, not always the first, must be what the others move with, so
	// that removing it undoes this.
	for _, e := range added {
		if family, _ := next.family(e); len(family) == len(added) {
			s.entities = entities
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
	family, at := s.family(e)
	add := AddEntities{At: at}
	for _, member := range family {
		data, err := member.data()
		if err != nil {
			return nil, err
		}
		add.Entities = append(add.Entities, data)
	}
	s.entities = without(s.entities, family)
	return add, nil
}

func (m MoveEntity) apply(s *Scene) (undo Edit, err error) {
	e, err := s.find(m.Entity)
	if err != nil {
		return nil, err
	}
	var parent *Entity
	if m.Parent != "" {
		if parent, err = s.find(m.Parent); err != nil {
			return nil, err
		}
	}
	family, at := s.family(e)
	entities, err := insert(without(s.entities, family), family, m.At)
	if err != nil {
		return nil, err
	}
	before := MoveEntity{Entity: m.Entity, At: at, Transform: new(Transform)}
	*before.Transform = e.Transform
	if e.parent != nil {
		before.Parent = e.parent.id
	}
	world := e.World()
	if err := e.SetParent(parent); err != nil {
		return nil, err
	}
	switch {
	case m.Transform != nil:
		e.Transform = *m.Transform
	case m.Parent != before.Parent:
		e.Transform = e.Transform.placed(world, parent)
	}
	s.entities = entities
	return before, nil
}

func (a AddComponent) apply(s *Scene) (undo Edit, err error) {
	e, err := s.find(a.Entity)
	if err != nil {
		return nil, err
	}
	if a.Index < 0 || a.Index > len(e.Components) {
		return nil, fmt.Errorf("entity %s: there is no place %d for a component", e, a.Index)
	}
	c, _ := componentFrom(a.Component)
	e.Components = slices.Insert(slices.Clone(e.Components), a.Index, c)
	return RemoveComponent{Entity: a.Entity, Index: a.Index}, nil
}

func (r RemoveComponent) apply(s *Scene) (undo Edit, err error) {
	e, err := s.find(r.Entity)
	if err != nil {
		return nil, err
	}
	if r.Index < 0 || r.Index >= len(e.Components) {
		return nil, fmt.Errorf("entity %s: there is no component %d", e, r.Index)
	}
	data, err := e.Components[r.Index].data()
	if err != nil {
		return nil, fmt.Errorf("entity %s: %w", e, err)
	}
	e.Components = slices.Delete(slices.Clone(e.Components), r.Index, r.Index+1)
	return AddComponent{Entity: r.Entity, Index: r.Index, Component: data}, nil
}

// NewEntity returns the edit that adds an empty entity at the end, and the ID
// it will have. The parent is an ID, or empty.
func (s *Scene) NewEntity(name, parent string) (add AddEntities, id string) {
	id = s.unusedID()
	data := EntityData{ID: id, Name: name, Parent: parent, Transform: NewTransform()}
	return AddEntities{Entities: []EntityData{data}, At: []int{len(s.entities)}}, id
}

// Duplicate returns the edit that adds a copy of an entity and everything that
// moves with it, right after them, and the ID the copy will have.
func (s *Scene) Duplicate(entity string) (add AddEntities, id string, err error) {
	e, err := s.find(entity)
	if err != nil {
		return add, "", err
	}
	family, at := s.family(e)
	ids := map[string]string{} // from the originals to the copies
	for _, member := range family {
		ids[member.id] = s.unusedID()
	}
	for i, member := range family {
		data, err := member.data()
		if err != nil {
			return add, "", err
		}
		data.ID = ids[data.ID]
		if member == e {
			data.Name += " copy"
		} else {
			data.Parent = ids[data.Parent]
		}
		add.Entities = append(add.Entities, data)
		add.At = append(add.At, slices.Max(at)+1+i)
	}
	return add, ids[e.id], nil
}

// Move returns the edit that puts an entity under a parent, right before one
// that has the same parent, or last if before is empty.
func (s *Scene) Move(entity, parent, before string) (MoveEntity, error) {
	move := MoveEntity{Entity: entity, Parent: parent}
	e, err := s.find(entity)
	if err != nil {
		return move, err
	}
	family, _ := s.family(e)
	rest := &Scene{entities: without(s.entities, family)}
	at := len(rest.entities)
	switch {
	case before != "":
		next, err := rest.find(before)
		if err != nil {
			return move, err
		}
		at = slices.Index(rest.entities, next)
	case parent != "":
		p, err := rest.find(parent)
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

// insert returns entities with more of them added, each at its own index.
func insert(entities, add []*Entity, at []int) ([]*Entity, error) {
	if len(at) != len(add) {
		return nil, fmt.Errorf("there are %d places for %d entities", len(at), len(add))
	}
	entities = slices.Clone(entities)
	for i, e := range add {
		if at[i] < 0 || at[i] > len(entities) || i > 0 && at[i] <= at[i-1] {
			return nil, fmt.Errorf("there is no place %d for entity %s", at[i], e)
		}
		entities = slices.Insert(entities, at[i], e)
	}
	return entities, nil
}
