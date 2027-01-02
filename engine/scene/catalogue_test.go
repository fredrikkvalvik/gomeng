package scene

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

func shapeOf(t *testing.T, fields []api.FieldShape, name api.FieldName) api.FieldShape {
	t.Helper()
	at := slices.IndexFunc(fields, func(f api.FieldShape) bool { return f.Name == name })
	require.GreaterOrEqual(t, at, 0, name)
	return fields[at]
}

func TestFieldsOfComponents(t *testing.T) {
	types := EngineTypes()
	assert.Equal(t, api.Shape{Kind: api.KindString, Refers: api.SheetRef{}.RefersTo()}, shapeOf(t, types.Fields("Sprite"), "Sheet").Shape)
	assert.Equal(t, &api.Limits{Least: 0, Most: 170}, shapeOf(t, types.Fields("Camera3D"), "Angle").Limits)
	assert.Nil(t, shapeOf(t, types.Fields("Sprite"), "Image").Limits)
	assert.Nil(t, types.Fields("Script"))
	assert.Nil(t, types.Fields("Glow"))
}

func TestComponentsHaveNoStructsInside(t *testing.T) {
	// Fields does not return what such a shape would refer to.
	for name, c := range EngineTypes().types {
		shapes := value.NewShapes()
		shapes.FieldsOf(reflect.TypeOf(c.make()).Elem())
		if name != "Script" {
			assert.Empty(t, shapes.Structs, name)
		}
	}
}

func TestSizesHaveAGizmo(t *testing.T) {
	gizmos := map[string]api.Gizmo{}
	for _, name := range EngineTypes().Names() {
		for _, f := range EngineTypes().Fields(name) {
			if f.Gizmo != "" {
				gizmos[fmt.Sprintf("%s.%s", name, f.Name)] = f.Gizmo
			}
		}
	}
	assert.Equal(t, map[string]api.Gizmo{"Panel.Size": "pixels", "Shape.Size": "size", "Button.Size": "pixels", "Area.Size": "pixels", "View3D.Size": "pixels"}, gizmos)
}

// A script gets a copy of a component. What a slice or a map points to would be
// shared, so a change to it would count at once and without a check. What a
// MeshShape points to never changes, so it can be shared.
func TestComponentsForScriptsCanBeCopied(t *testing.T) {
	for name, c := range EngineTypes().types {
		if name == "Script" || name == "Tilemap" || name == "MeshShape" {
			continue // Get does not know the first two
		}
		typ := reflect.TypeOf(c.make()).Elem()
		assert.Equal(t, reflect.TypeFor[Sprite]().PkgPath(), typ.PkgPath(), "%s must be in package api", name)
		for f := range typ.Fields() {
			assert.NotContains(t, []reflect.Kind{reflect.Slice, reflect.Map, reflect.Pointer, reflect.Interface}, f.Type.Kind(), "%s.%s", name, f.Name)
		}
	}
}

func TestCheckOfComponents(t *testing.T) {
	check := func(typ api.ComponentName, data any) string {
		if err := EngineTypes().Check(&Component{Type: typ, Data: data}); err != nil {
			return err.Error()
		}
		return ""
	}
	assert.Equal(t, "the Angle of a Camera3D must be a number from 0 to 170, not 171", check("Camera3D", &Camera3D{Angle: 171, Far: 1}))
	assert.Equal(t, "the Zoom of a Camera must be a number more than 0, not 0", check("Camera", &Camera{}))
	assert.Equal(t, "the Zoom of a Camera must be a number more than 0, not NaN", check("Camera", &Camera{Zoom: math.NaN()}))
	assert.Equal(t, "the Size of a Panel must be a number from 0 up, not -1", check("Panel", &Panel{Size: api.Vec2{X: 5, Y: -1}}))
	assert.Equal(t, "the CellSize of a Tilemap must be a whole number from 1 up, not 1.5", check("Tilemap", &Tilemap{CellSize: api.Vec2{X: 1.5, Y: 2}}))
	assert.Equal(t, `the Turn of a Facing must be one of entity, upright, camera, ground, not "up"`, check("Facing", &Facing{Turn: "up"}))
	assert.Equal(t, `the Border of a Panel: a color must look like #ffcc00, not "red"`, check("Panel", &Panel{Color: "#ffcc0080", Border: "red"}))
	assert.Empty(t, check("Panel", &Panel{}), "a color does not have to be set")
	assert.Empty(t, check("Camera3D", &Camera3D{Angle: 45, Far: 1}), "the Height does not count")
	assert.NotEmpty(t, check("Camera3D", &Camera3D{Far: 1}))
}

// Sail is a component of a package.
type Sail struct {
	Way    api.Vec2
	Weight float64 `above:"0"`
	Name   string
}

func sailType(t *testing.T) api.Component {
	t.Helper()
	typ, fresh := reflect.TypeFor[Sail](), Sail{Way: api.Vec2{X: 1}, Weight: 2}
	fields, err := value.ComponentFields(typ)
	require.NoError(t, err)
	starts, err := value.Fields(&fresh)
	require.NoError(t, err)
	return api.Component{Name: "wind.Sail", Fields: fields, Fresh: starts, Type: typ, Make: func() any { c := fresh; return &c }}
}

const sailing = `format = 1

[[entity]]
id = "a"
name = "Boat"
position = [0.0, 0.0]

[[entity.component]]
type = "wind.Sail"
way = [3, 0.0]
flag = "red"
`

func TestGroups(t *testing.T) {
	types := EngineTypes().Described([]api.ComponentType{{Name: "wind.Sail"}, {Name: "tides.Moon"}, {Name: "wind.Kite"}})
	assert.Equal(t, []Group{
		{"2D", []api.ComponentName{"Camera", "DepthSort", "Fixed", "Projection", "Sprite", "Text", "Tilemap"}},
		{"3D", []api.ComponentName{"Camera3D", "Facing", "Light", "MeshShape", "Model", "Shading", "Shape", "Surroundings", "Transform3D", "View3D"}},
		{"Interface", []api.ComponentName{"Anchor", "Button", "Menu", "Panel", "Stack", "Theme", "Window"}},
		{"General", []api.ComponentName{"Area", "Realtime"}},
		{"tides", []api.ComponentName{"tides.Moon"}},
		{"wind", []api.ComponentName{"wind.Kite", "wind.Sail"}},
		{"Scripts", []api.ComponentName{"Script"}},
	}, types.Groups())
	for name, title := range map[api.ComponentName]string{"DepthSort": "2D.DepthSort", "wind.Sail": "wind.Sail", "Script": "Script", "gone.Moon": "gone.Moon"} {
		assert.Equal(t, title, types.Title(name))
	}
}

// The game has the struct, and the editor only its description. Both must do the same.
func TestComponentsOfPackages(t *testing.T) {
	sail := sailType(t)
	typed := EngineTypes().With([]api.Component{sail})
	described := EngineTypes().Described([]api.ComponentType{sail.ComponentType})
	assert.False(t, EngineTypes().Has("wind.Sail"), "catalogues do not change")

	var texts []string
	for _, types := range []*Catalogue{typed, described} {
		assert.True(t, types.Has("wind.Sail"))
		s, _, err := types.Decode(nil, "", []byte(sailing))
		require.NoError(t, err)
		undo, err := s.Apply(SetField{Entity: "a", Field: "Weight", Value: valueOf(t, 5.0)})
		require.NoError(t, err)
		redo, err := s.Apply(undo)
		require.NoError(t, err)
		assert.Equal(t, 5.0, redo.(SetField).Value.Float)
		_, err = s.Apply(AddComponent{Entity: "a", Index: 1, Component: ComponentData{Type: "wind.Sail"}})
		require.NoError(t, err)
		texts = append(texts, encoded(t, s))
	}
	assert.Equal(t, texts[0], texts[1])
	assert.Contains(t, texts[0], "way = [3.0, 0.0]\nweight = 2.0\nname = \"\"\nflag = \"red\"\n")
	assert.Contains(t, texts[0], "way = [1.0, 0.0]\nweight = 2.0\nname = \"\"\n")
}

// The editor opens scenes before a game has told which types there are.
func TestTypesThatComeLater(t *testing.T) {
	s, warnings, err := EngineTypes().Decode(nil, "", []byte(sailing))
	require.NoError(t, err)
	assert.Equal(t, []string{`entity "Boat" (a): no component is named "wind.Sail"`}, warnings)
	undo, err := s.Apply(SetField{Entity: "a", Field: "Weight", Value: valueOf(t, 5.0)})
	require.NoError(t, err)

	sail := sailType(t)
	s.SetTypes(EngineTypes().Described([]api.ComponentType{sail.ComponentType}))
	fields, err := s.Entity("a").Components[0].Fields()
	require.NoError(t, err)
	assert.Equal(t, 5.0, find(fields, "Weight").Float, "what was changed stays")
	assert.Equal(t, valueOf(t, ""), find(fields, "Name"))

	game, _, err := EngineTypes().With([]api.Component{sail}).Decode(nil, "", []byte(sailing))
	require.NoError(t, err)
	for _, s := range []*Scene{s, game} {
		_, err := s.Apply(undo)
		require.NoError(t, err)
		fields, err := s.Entity("a").Components[0].Fields()
		require.NoError(t, err)
		assert.Equal(t, 2.0, find(fields, "Weight").Float, "it had none, so it is as in a new one")
	}
}

// A template that is placed can have components of packages too.
func TestPlacedComponentsOfPackages(t *testing.T) {
	const link = "format = 2\n\n[[entity]]\nid = \"b\"\ntemplate = \"boat\"\nposition = [0.0, 0.0]\n\n[[entity.own]]\ncomponent = \"wind.Sail\"\nfield = \"weight\"\nvalue = 7.0\n"
	files := fstest.MapFS{"templates/boat.toml": {Data: []byte(sailing)}, "scenes/main.toml": {Data: []byte(link)}}
	sail := sailType(t)
	for _, types := range []*Catalogue{EngineTypes(), EngineTypes().With([]api.Component{sail}), EngineTypes().Described([]api.ComponentType{sail.ComponentType})} {
		s, _, err := types.Load(files, "scenes/main.toml")
		require.NoError(t, err)
		assert.Empty(t, s.LinkProblems())
		fields, err := s.Entity("b").Components[0].Fields()
		require.NoError(t, err)
		assert.Equal(t, 7.0, find(fields, "Weight").Float)
		s.SetTypes(types)
		assert.Equal(t, link, encoded(t, s), "only the link is stored")
	}
}
