package protocol

import (
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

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
