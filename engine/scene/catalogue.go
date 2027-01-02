package scene

import (
	"fmt"
	"iter"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/icon"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Catalogue has the types of components that a scene can have: those of the engine, and
// those that the packages of a game bring. It never changes, so that scenes can share it.
type Catalogue struct {
	types map[api.ComponentName]componentType
}

type componentType struct {
	// make returns a pointer to a new struct. It is nil for a type that is only described:
	// the editor does not have the packages of the game.
	make   func() any
	fields []api.FieldShape
	fresh  []api.Field // what a new one has, for all fields in their order
	strict []strictField
	in     string // see api.ComponentType
	group  string // of the engine; empty for a type of a package
	icon   string // see api.ComponentType
}

// strictField is a field that cannot have every value of its Go type.
type strictField struct {
	api.FieldShape
	index int // in the struct
}

// strictIn returns those of the fields of a struct.
func strictIn(t reflect.Type, fields []api.FieldShape) (strict []strictField) {
	for _, known := range fields {
		if known.Limits != nil || known.Shape.Choices != nil || known.Shape.Color || known.Shape.Refers != (api.RefKind{}) {
			f, _ := t.FieldByName(string(known.Name))
			strict = append(strict, strictField{known, f.Index[0]})
		}
	}
	return strict
}

// The groups that the components of the engine are in, for who chooses one: see Groups.
const (
	in2D        = "2D"
	in3D        = "3D"
	ofInterface = "Interface"
	general     = "General"
	ofScripts   = "Scripts"
)

// The colors that new components begin with. Those of a Surroundings are for a clear day.
const (
	shapeColor   api.HexColor = "#c8c8c8"
	skyColor     api.HexColor = "#8fb8de"
	ambientColor api.HexColor = "#9aa2b4"
)

// engineTypes is what EngineTypes returns.
var engineTypes = func() *Catalogue {
	c := &Catalogue{types: map[api.ComponentName]componentType{}}
	add(c, in2D, icon.Image, Sprite{})
	add(c, ofScripts, icon.Icon{}, Script{})
	add(c, in2D, icon.Type, Text{Text: "Text", Align: api.TextCenter})
	add(c, in2D, icon.Video, Camera{Zoom: 1})
	add(c, in2D, icon.Pin, Fixed{})
	add(c, general, icon.MousePointerClick, Area{})
	add(c, general, icon.Timer, Realtime{})
	add(c, in2D, icon.Layers, DepthSort{})
	add(c, in2D, icon.Diamond, Projection{Right: api.Vec2{X: 1, Y: 0.5}, Down: api.Vec2{X: -1, Y: 0.5}}) // isometric
	add(c, in3D, icon.Move3d, Transform3D{Scale: api.Vec3{X: 1, Y: 1, Z: 1}})
	add(c, in3D, icon.Rotate3d, Facing{Turn: api.TurnUpright})
	add(c, in3D, icon.Shapes, Shape{Form: api.FormBox, Size: api.Vec3{X: 1, Y: 1, Z: 1}, Color: shapeColor})
	add(c, in3D, icon.Box, Model{Rate: 1})
	add(c, in3D, icon.Mountain, MeshShape{})
	add(c, in3D, icon.Sun, Light{Color: api.HexWhite, Strength: 0.8, Shadows: true, Reach: 40})
	add(c, in3D, icon.Contrast, Shading{Lit: true, Shadow: true})
	add(c, in3D, icon.CloudSun, Surroundings{Sky: skyColor, Light: ambientColor, Fog: skyColor, FogStart: 20})
	add(c, in3D, icon.Camera, Camera3D{Angle: 45, Height: 10, Far: 200, Screen: true})
	add(c, in3D, icon.PictureInPicture, View3D{Size: api.Vec2{X: 160, Y: 90}})
	add(c, in2D, icon.Grid3x3, newTilemap())
	add(c, ofInterface, icon.Square, Panel{Size: api.Vec2{X: 100, Y: 60}})
	add(c, ofInterface, icon.SquareMousePointer, Button{Size: api.Vec2{X: 80, Y: 20}})
	add(c, ofInterface, icon.AppWindow, Window{})
	add(c, ofInterface, icon.Menu, Menu{})
	add(c, ofInterface, icon.Palette, Theme{})
	add(c, ofInterface, icon.Rows3, Stack{Direction: api.DirectionColumn, Gap: 4, Padding: 8, Align: api.StackCenter})
	add(c, ofInterface, icon.Anchor, Anchor{Side: api.SideCenter})
	return c
}()

// nameIn returns the name that files have for a component of the engine: that of its struct.
func nameIn(t reflect.Type) api.ComponentName {
	const shape api.ComponentName = "Shape"
	if t == reflect.TypeFor[Shape]() {
		return shape // the struct is a Shape3D, because Shape is something else in that package
	}
	return api.MustComponentName(t.Name())
}

// EngineTypes returns a catalogue with the components of the engine only.
func EngineTypes() *Catalogue { return engineTypes }

// add makes a struct of the engine available, in a group and with an icon. New components begin
// as a copy of start, and so do fields that a file does not have.
func add[T any](c *Catalogue, group string, i icon.Icon, start T) {
	name := nameIn(reflect.TypeFor[T]())
	fields, err := value.EngineFields(reflect.TypeFor[T]())
	if err != nil {
		panic(fmt.Sprintf("scene: component %s: %v", name, err))
	}
	fresh, err := value.Fields(&start)
	if err != nil {
		panic(fmt.Sprintf("scene: component %s: %v", name, err))
	}
	for i, f := range fields {
		switch {
		case f.Name == api.SizeField && f.Shape.Vec2:
			fields[i].Gizmo = api.GizmoPixels
		case f.Name == api.SizeField && f.Shape.Vec3:
			fields[i].Gizmo = api.GizmoSize
		}
	}
	if name == api.ScriptComponent {
		fields = nil // they are those of the script
	}
	c.types[name] = componentType{group: group, icon: i.Name(), in: value.NameOf(reflect.TypeFor[T]()), fields: fields, fresh: fresh, strict: strictIn(reflect.TypeFor[T](), fields), make: func() any {
		data := start
		return &data
	}}
}

// With returns a catalogue that also has components of packages.
func (c *Catalogue) With(packages []api.Component) *Catalogue {
	all := maps.Clone(c.types)
	for _, p := range packages {
		all[p.Name] = componentType{in: p.In, icon: p.Icon, make: p.Make, fields: p.Fields, fresh: p.Fresh, strict: strictIn(p.Type, p.Fields)}
	}
	return &Catalogue{types: all}
}

// Described returns a catalogue that also has types of which only the description is known.
// Scenes keep the fields of those as plain values.
func (c *Catalogue) Described(types []api.ComponentType) *Catalogue {
	all := maps.Clone(c.types)
	for _, t := range types {
		all[t.Name] = componentType{in: t.In, icon: t.Icon, fields: t.Fields, fresh: t.Fresh}
	}
	return &Catalogue{types: all}
}

// Names returns the names of all types, sorted.
func (c *Catalogue) Names() []api.ComponentName { return slices.Sorted(maps.Keys(c.types)) }

// Group is types of components that belong together, for who chooses one.
type Group struct {
	Name  string
	Types []api.ComponentName // sorted
}

// Groups returns all types in their groups: those of the engine, one for each package with the
// name of that, and at last the one with Script.
func (c *Catalogue) Groups() []Group {
	types := map[string][]api.ComponentName{}
	for _, name := range c.Names() {
		group := c.types[name].group
		if c.FromPackage(name) {
			group, _, _ = strings.Cut(string(name), ".")
		}
		types[group] = append(types[group], name)
	}
	first := []string{in2D, in3D, ofInterface, general}
	packages := slices.DeleteFunc(slices.Sorted(maps.Keys(types)), func(group string) bool {
		return group == ofScripts || slices.Contains(first, group)
	})
	var groups []Group
	for _, name := range slices.Concat(first, packages, []string{ofScripts}) {
		groups = append(groups, Group{name, types[name]})
	}
	return groups
}

// Has says if there is a type with that name.
func (c *Catalogue) Has(name api.ComponentName) bool { _, ok := c.types[name]; return ok }

// NameOf returns the name of the type that has a struct for its data. It is false if none has.
func (c *Catalogue) NameOf(data reflect.Type) (api.ComponentName, bool) {
	for name, t := range c.types {
		if t.make != nil && reflect.TypeOf(t.make()).Elem() == data {
			return name, true
		}
	}
	return api.NoComponent, false
}

// Fields describes the fields of a type. There are none for a Script, whose fields depend
// on the script, and for a type that is not there.
func (c *Catalogue) Fields(name api.ComponentName) []api.FieldShape {
	return slices.Clone(c.types[name].fields)
}

// In returns the Go struct of a type, as in an api.ComponentType.
func (c *Catalogue) In(name api.ComponentName) string { return c.types[name].in }

// Title returns the name of a type with where it belongs in front, for people: 2D.Sprite for
// Sprite. The name of a type of a package is like that already.
func (c *Catalogue) Title(name api.ComponentName) string {
	if c.FromPackage(name) || name == api.ScriptComponent {
		return string(name)
	}
	return c.types[name].group + "." + string(name)
}

// Icon returns the name of the icon of a type, as in an api.ComponentType.
func (c *Catalogue) Icon(name api.ComponentName) string { return c.types[name].icon }

// FromPackage says if a type is not one of the engine.
func (c *Catalogue) FromPackage(name api.ComponentName) bool { return c.types[name].group == "" }

// New returns a new component.
func (c *Catalogue) New(name api.ComponentName) (*Component, error) {
	t, ok := c.types[name]
	if !ok {
		return nil, fmt.Errorf("no component is named %q", name)
	}
	if t.make == nil {
		return &Component{Type: name, unknown: slices.Clone(t.fresh)}, nil
	}
	return &Component{Type: name, Data: t.make()}, nil
}

// Check says which field of a component is not within its limits, not one of its choices, or
// no color.
func (c *Catalogue) Check(of *Component) error {
	if of.Data == nil {
		return nil
	}
	const height api.FieldName = "Height"
	data := reflect.ValueOf(of.Data).Elem()
	for _, f := range c.types[of.Type].strict {
		if camera, ok := of.Data.(*Camera3D); ok && f.Name == height && camera.Angle != 0 {
			continue // it only counts without perspective
		}
		v := data.Field(f.index)
		if f.Limits != nil {
			for _, number := range numbersIn(v) {
				if !f.Limits.Allows(number) {
					return fmt.Errorf("the %s of a %s must be %v, not %v", f.Name, of.Type, f.Limits, number)
				}
			}
		}
		if f.Shape.Choices != nil && !slices.Contains(f.Shape.Choices, v.String()) {
			return fmt.Errorf("the %s of a %s must be one of %s, not %q", f.Name, of.Type, strings.Join(f.Shape.Choices, ", "), v.String())
		}
		if f.Shape.Color {
			if _, err := api.NewHexColor(v.String()); err != nil {
				return fmt.Errorf("the %s of a %s: %w", f.Name, of.Type, err)
			}
		}
	}
	return nil
}

// numbersIn returns the number in a field, or those of a vector.
func numbersIn(v reflect.Value) []float64 {
	switch {
	case v.CanInt():
		return []float64{float64(v.Int())}
	case v.CanUint():
		return []float64{float64(v.Uint())}
	case v.CanFloat():
		return []float64{v.Float()}
	}
	switch v := v.Interface().(type) {
	case api.Vec2:
		return []float64{v.X, v.Y}
	case api.Vec3:
		return []float64{v.X, v.Y, v.Z}
	}
	return nil
}

// References goes through what the fields of a component refer to, without the empty ones.
func (c *Catalogue) References(of *Component) iter.Seq[api.Reference] {
	return func(yield func(api.Reference) bool) {
		if of.Data == nil {
			return
		}
		data := reflect.ValueOf(of.Data).Elem()
		for _, f := range c.types[of.Type].strict {
			if r, ok := data.Field(f.index).Interface().(api.Reference); ok && r.String() != "" && !yield(r) {
				return
			}
		}
	}
}

// complete returns the fields of a component of a type that is only described, with those
// that are missing as in a new one, and in the order of the type.
func (c *Catalogue) complete(name api.ComponentName, stored []api.Field) []api.Field {
	t := c.types[name]
	all := slices.Clone(t.fresh)
	for _, f := range stored {
		at := slices.IndexFunc(t.fields, func(known api.FieldShape) bool { return known.Name == f.Name })
		if at >= 0 {
			f.Value = asFloats(t.fields[at].Shape, f.Value)
		}
		all = setField(all, f.Name, f.Value)
	}
	return all
}

// asFloats turns whole numbers into the others where a field has those. A file can have
// either, and the game does the same.
func asFloats(shape api.Shape, v api.Value) api.Value {
	switch {
	case shape.Kind == api.KindFloat && v.Kind == api.KindInt:
		return api.Value{Kind: api.KindFloat, Float: float64(v.Int)}
	case shape.Numbers() > 0 && v.Kind == api.KindList:
		v.List = slices.Clone(v.List)
		for i, item := range v.List {
			v.List[i] = asFloats(api.Shape{Kind: api.KindFloat}, item)
		}
	}
	return v
}

// SetTypes gives the scene another catalogue. What is new in it can only be described:
// components of those types get the fields that they lack.
func (s *Scene) SetTypes(types *Catalogue) {
	s.types = types
	for _, e := range s.entities {
		for _, c := range e.Components {
			if c.Data == nil {
				c.unknown = types.complete(c.Type, c.unknown)
			}
		}
	}
}

// Types returns the catalogue of the scene.
func (s *Scene) Types() *Catalogue { return s.types }

// TransformFields describes the fields of a Transform.
func TransformFields() []api.FieldShape {
	fields, err := value.EngineFields(reflect.TypeFor[Transform]())
	if err != nil {
		panic(err) // it has no tags
	}
	return fields
}
