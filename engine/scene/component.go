package scene

import (
	"fmt"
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

func init() {
	Register[Sprite]("Sprite")
	Register[Script]("Script")
}

var componentTypes = map[string]reflect.Type{}

// Register makes the struct T available as a component. The name is what scene
// files use; changing it breaks them.
func Register[T any](name string) {
	if _, taken := componentTypes[name]; taken {
		panic("scene: two components are named " + name)
	}
	t := reflect.TypeFor[T]()
	if _, reserved := t.FieldByName("Type"); reserved {
		panic("scene: component " + name + " has a field named Type, which scene files use for the component's name")
	}
	componentTypes[name] = t
}

// NewComponent returns an empty component of a registered type.
func NewComponent(name string) (*Component, error) {
	t, ok := componentTypes[name]
	if !ok {
		return nil, fmt.Errorf("no component is named %q", name)
	}
	return &Component{Type: name, Data: reflect.New(t).Interface()}, nil
}

// fields returns everything there is to store about the component.
func (c *Component) fields() ([]api.Field, error) {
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
