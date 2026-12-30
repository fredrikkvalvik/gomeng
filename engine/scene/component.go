package scene

import (
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Component is one component on an entity.
type Component struct {
	Type string // its name in the Catalogue
	Data any    // a pointer to the struct; nil for a type that is not there or only described

	// unknown has what is in the file but cannot be used, for saving. Without Data, those
	// are all fields.
	unknown []api.Field
}

// These are in api because scripts read and change them too. None may have a slice
// or a map: a script gets a copy, and would share it.
type (
	Sprite       = api.Sprite
	Text         = api.Text
	Camera       = api.Camera
	Fixed        = api.Fixed
	Area         = api.Area
	Realtime     = api.Realtime
	DepthSort    = api.DepthSort
	Projection   = api.Projection
	Transform3D  = api.Transform3D
	Facing       = api.Facing
	Shape        = api.Shape3D
	Model        = api.Model
	View3D       = api.View3D
	Light        = api.Light
	Shading      = api.Shading
	Surroundings = api.Surroundings
	Camera3D     = api.Camera3D
	Button       = api.Button
	Panel        = api.Panel
	Window       = api.Window
	Menu         = api.Menu
	Theme        = api.Theme
	Stack        = api.Stack
	Anchor       = api.Anchor
	Music        = api.Music
)

// Script runs a script on the entity.
type Script struct {
	Name   string    // the script's ScriptName
	Fields api.Value // a struct with the exported fields to set
}

// The ways to align a Text: which part of it is at the entity's position.
const (
	AlignLeft   = "left"
	AlignCenter = "center"
	AlignRight  = "right"
)

// The directions of a Stack.
const (
	DirectionColumn = "column"
	DirectionRow    = "row"
)

// The ways to align the children of a Stack, besides AlignCenter.
const (
	AlignStart = "start"
	AlignEnd   = "end"
)

// Sides are where an Anchor can be.
var Sides = []string{"top left", "top", "top right", "left", "center", "right", "bottom left", "bottom", "bottom right"}

// Fields returns everything there is to store about the component.
func (c *Component) Fields() ([]api.Field, error) {
	if c.Data == nil {
		return c.unknown, nil
	}
	fields, err := value.Fields(c.Data)
	if err != nil {
		return nil, fmt.Errorf("component %s: %w", c.Type, err)
	}
	for _, u := range c.unknown {
		// A known field whose stored value did not fit stays as it was stored.
		if i := slices.IndexFunc(fields, func(f api.Field) bool { return f.Name == u.Name }); i >= 0 {
			fields[i] = u
		} else {
			fields = append(fields, u)
		}
	}
	return fields, nil
}

// Has says if the entity has a component of struct type T.
func Has[T any](e *Entity) bool {
	for _, c := range e.Components {
		if _, ok := c.Data.(*T); ok {
			return true
		}
	}
	return false
}

// ComponentsOf returns the entity's components of struct type T.
func ComponentsOf[T any](e *Entity) []*T {
	var found []*T
	for _, c := range e.Components {
		if data, ok := c.Data.(*T); ok {
			found = append(found, data)
		}
	}
	return found
}
