package protocol

import (
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Placement is where an entity is, for showing and dragging it.
type Placement struct {
	Entity   string       // an ID
	Position api.Vec2     // relative to the parent
	World    scene.Matrix // from the entity to the scene
	Parent   scene.Matrix // from the parent to the scene
	Areas    []scene.Rect // what its components cover, relative to the entity
}

// PlacementOf describes where an entity is, given what its components cover.
func PlacementOf(e *scene.Entity, areas []scene.Rect) *Placement {
	parent := scene.NewTransform().Matrix()
	if e.Parent() != nil {
		parent = e.Parent().World()
	}
	return &Placement{Entity: e.ID(), Position: e.Transform.Position, World: e.World(), Parent: parent, Areas: areas}
}

// StateOf describes an entity. running returns the fields of a running script;
// where it is nil or fails, the fields stored in the scene are used.
func StateOf(e *scene.Entity, running func(*scene.Component) ([]api.Field, error)) EntityState {
	state := EntityState{ID: e.ID(), Transform: e.Transform}
	for _, c := range e.Components {
		cs := ComponentState{Type: c.Type}
		if script, ok := c.Data.(*scene.Script); ok {
			cs.Script = script.Name
			cs.Fields = script.Fields.Fields
			if running != nil {
				if fields, err := running(c); err == nil {
					cs.Fields = fields
				}
			}
		} else {
			// This only fails for a type that could not have been loaded.
			cs.Fields, _ = c.Fields()
		}
		state.Components = append(state.Components, cs)
	}
	return state
}
