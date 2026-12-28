package scene

import (
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Component is one component on an entity.
type Component struct {
	Type string // the name it is registered under
	Data any    // a pointer to the component struct; nil if Type is not registered

	unknown []api.Field // from the file, but not usable; kept when saving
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

// PixelFont is the font of a Text or a Theme that comes with the engine, for pixel art.
// Its letters are 8 or 10 pixels high.
const PixelFont = "pixel"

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

func init() {
	Register("Sprite", Sprite{})
	Register("Script", Script{})
	Register("Text", Text{Text: "Text", Align: AlignCenter})
	Register("Camera", Camera{Zoom: 1})
	Register("Fixed", Fixed{})
	Register("Area", Area{})
	Register("Realtime", Realtime{})
	Register("DepthSort", DepthSort{})
	Register("Projection", Projection{Right: api.Vec2{X: 1, Y: 0.5}, Down: api.Vec2{X: -1, Y: 0.5}}) // isometric
	Register("Transform3D", Transform3D{Scale: api.Vec3{X: 1, Y: 1, Z: 1}})
	Register("Facing", Facing{Turn: api.TurnUpright})
	Register("Shape", Shape{Form: api.FormBox, Size: api.Vec3{X: 1, Y: 1, Z: 1}, Color: "#c8c8c8"})
	Register("Model", Model{Rate: 1})
	Register("Light", Light{Color: "#ffffff", Strength: 0.8, Shadows: true, Reach: 40})
	Register("Shading", Shading{Lit: true, Shadow: true})
	Register("Surroundings", Surroundings{Sky: "#8fb8de", Light: "#9aa2b4", Fog: "#8fb8de", FogStart: 20})
	Register("Camera3D", Camera3D{Angle: 45, Height: 10, Far: 200, Screen: true})
	Register("View3D", View3D{Size: api.Vec2{X: 160, Y: 90}})
	Register("Music", Music{Volume: 1})
	Register("Tilemap", newTilemap())
	Register("Panel", Panel{Size: api.Vec2{X: 100, Y: 60}})
	Register("Button", Button{Size: api.Vec2{X: 80, Y: 20}})
	Register("Window", Window{})
	Register("Menu", Menu{})
	Register("Theme", Theme{})
	Register("Stack", Stack{Direction: DirectionColumn, Gap: 4, Padding: 8, Align: AlignCenter})
	Register("Anchor", Anchor{Side: "center"})
}

// componentTypes holds what a new component of each type looks like.
var componentTypes = map[string]reflect.Value{}

// Register makes the struct T available as a component. The name is what scene
// files use; changing it breaks them. New components begin as a copy of start,
// and so do fields that a file does not have.
func Register[T any](name string, start T) {
	if _, taken := componentTypes[name]; taken {
		panic("scene: two components are named " + name)
	}
	t := reflect.TypeFor[T]()
	if _, reserved := t.FieldByName("Type"); reserved {
		panic("scene: component " + name + " has a field named Type, which scene files use for the component's name")
	}
	componentTypes[name] = reflect.ValueOf(start)
}

// ComponentNames returns the names of all registered types, sorted.
func ComponentNames() []string { return slices.Sorted(maps.Keys(componentTypes)) }

// NewComponent returns a new component of a registered type.
func NewComponent(name string) (*Component, error) {
	start, ok := componentTypes[name]
	if !ok {
		return nil, fmt.Errorf("no component is named %q", name)
	}
	data := reflect.New(start.Type())
	data.Elem().Set(start)
	return &Component{Type: name, Data: data.Interface()}, nil
}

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
