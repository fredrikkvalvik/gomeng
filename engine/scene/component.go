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

// Sprite draws an image, centred on the entity.
type Sprite struct {
	Image string // path of a PNG file in the game's directory
}

// Script runs a script on the entity.
type Script struct {
	Name   string    // the script's ScriptName
	Fields api.Value // a struct with the exported fields to set
}

// Text shows words, centred on the entity from top to bottom.
type Text struct {
	Text  string
	Size  float64 // the height of a line, in pixels
	Color string  // as #rrggbb, or #rrggbbaa to see through it
	Align string  // AlignLeft, AlignCenter or AlignRight
	Font  string  // path of a TTF or OTF file in the game's directory; empty for the engine's own font
}

// The ways to align a Text: which part of it is at the entity's position.
const (
	AlignLeft   = "left"
	AlignCenter = "center"
	AlignRight  = "right"
)

// Camera makes the screen centre on the entity.
type Camera struct {
	Zoom float64 // 2 shows everything twice as large
}

// Fixed keeps the entity, and everything that moves with it, in its place on
// the screen, wherever the camera is.
type Fixed struct{}

// Area makes the entity react to the mouse. It takes what happens on it, so
// that nothing behind it does.
type Area struct {
	Size api.Vec2 // centred on the entity; zero for what its components cover
}

func init() {
	Register("Sprite", Sprite{})
	Register("Script", Script{})
	Register("Text", Text{Text: "Text", Size: 24, Color: "#ffffff", Align: AlignCenter})
	Register("Camera", Camera{Zoom: 1})
	Register("Fixed", Fixed{})
	Register("Area", Area{})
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
