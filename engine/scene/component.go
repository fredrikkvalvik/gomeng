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

// Sprite draws an image. It is in api because scripts use it too.
type Sprite = api.Sprite

// Script runs a script on the entity.
type Script struct {
	Name   string    // the script's ScriptName
	Fields api.Value // a struct with the exported fields to set
}

// Text shows words, centred on the entity from top to bottom.
type Text struct {
	Text  string
	Size  float64 // the height of a line, in pixels; zero for the Theme's
	Color string  // as #rrggbb, or #rrggbbaa to see through it; empty for the Theme's
	Align string  // AlignLeft, AlignCenter or AlignRight
	Font  string  // path of a TTF or OTF file in the game's directory; empty for the Theme's
	Width float64 // where lines wrap, in pixels; zero for never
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

// Realtime makes the entity, and everything that moves with it, ignore the speed
// of the game, so that it goes on in a pause.
type Realtime struct{}

// Music plays a file over and over while its scene runs. If the next scene has
// the same music, it goes on; otherwise one fades into the other.
type Music struct {
	File   string  // path of a WAV or OGG file in the game's directory
	Volume float64 // from 0 to 1
}

// Panel draws a frame that other things can be in, centred on the entity. An
// image is stretched to its size, except for the edges, which stay as they are.
// Without an image or a color it looks like the Theme says.
type Panel struct {
	Size   api.Vec2 // zero for that of the entity's Stack, or else of the image
	Image  string   // path of a PNG file in the game's directory
	Edge   int      // how much of the image is edge, in pixels; zero for a third
	Color  string   // without an image; written like that of a Text
	Border string   // the color of a thin border, for a panel with a Color
}

// Button is a Panel that can be pressed. That sends script.Pressed. It changes
// its look by itself.
type Button struct {
	Size     api.Vec2 // zero for that of the image
	Image    string
	Pointed  string // the image while the pointer is on it; empty for Image
	Held     string // the image while it is held down; empty for Pointed
	Off      string // the image while it is disabled; empty for a faint Image
	Edge     int
	Color    string
	Border   string
	Disabled bool // it cannot be pressed
}

// Window takes what the user does while it is shown: only the entity and what
// moves with it get keys and the mouse. If several are shown, the topmost does.
type Window struct{}

// Menu lets the user move between the buttons on and below the entity with the
// arrow keys and Tab, and press them with Enter or Space. If several are shown,
// the keys work in the topmost, and only in the open Window if there is one.
type Menu struct {
	Letters bool // W, A, S and D move too
}

// Theme says how what is on and below the entity looks, where that does not say
// so itself. One in the global scene counts for the whole game. What a Theme
// leaves empty comes from the next one up.
type Theme struct {
	PanelImage    string
	PanelEdge     int
	ButtonImage   string
	ButtonPointed string
	ButtonHeld    string
	ButtonOff     string
	ButtonEdge    int
	ButtonSound   string // path of a WAV or OGG file, for when a button is pressed
	Font          string
	TextSize      float64
	TextColor     string
}

// Stack places the children of the entity one after the other, centred on it.
// It skips the ones that are hidden, have nothing to see, or have an Anchor.
type Stack struct {
	Direction string  // DirectionColumn or DirectionRow
	Gap       float64 // pixels between two children
	Padding   float64 // pixels around all of them
	Align     string  // AlignStart, AlignCenter or AlignEnd: where children go that are smaller than the largest
}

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

// Anchor keeps the entity at a side of its parent, just inside of it. Without a
// parent, that is a side of the screen, wherever the camera is.
type Anchor struct {
	Side   string   // one of Sides
	Offset api.Vec2 // how far from there, in pixels
}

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
