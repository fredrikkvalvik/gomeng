package protocol

import (
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Placement is where an entity is, for showing and dragging it.
type Placement struct {
	Entity    string // an ID
	Transform scene.Transform
	Look      scene.Matrix // from pixels relative to the entity to the game's screen
	Grid      scene.Matrix // from the cells of its map to what Look begins with
	Parent    scene.Matrix // from the positions of the parent's children to the game's screen
	Areas     []scene.Rect // what its components cover, in pixels relative to the entity
	Placed    bool         // a Stack or an Anchor decides its position, so it cannot be dragged
	Fixed     bool         // it is fixed to the screen, so its position counts in pixels
	// Outline is where it is seen, if it is in the 3D world. Then Look and Parent do not say
	// that. Use the methods of Placement, which know both.
	Outline *scene.Outline
}

// PlacementOf describes where an entity is, given how the scene and the
// entity's components are seen, and what those cover.
func PlacementOf(e *scene.Entity, view, look scene.Matrix, areas []scene.Rect) *Placement {
	parent := view
	if e.Parent() != nil {
		parent = view.Mul(e.Parent().Inside())
	}
	return &Placement{Entity: e.ID(), Transform: e.Transform, Look: look, Grid: e.Grid(), Parent: parent, Areas: areas, Placed: !e.Is3D() && e.PlacedBy() != "", Fixed: e.IsFixed()}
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
