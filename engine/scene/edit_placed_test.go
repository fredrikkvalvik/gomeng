package scene

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

const plainRock = "format = 2\n\n[[entity]]\nid = \"a\"\ntemplate = \"rock\"\nposition = [1.0, 2.0]\n"

func templateNamed(name string) api.TemplateRef { return api.RefTo[api.TemplateRef](name) }

func rockTemplate(t *testing.T) *Template {
	t.Helper()
	made, err := EngineTypes().LoadToPlace(filesOf(""), templateNamed("rock"), "scenes/main.toml")
	require.NoError(t, err)
	return made
}

// Every edit must be taken back completely, also what is said about own values, and be
// possible again.
func TestEditsOfPlacedTemplatesAndTheirUndo(t *testing.T) {
	scale := SetField{Entity: "a", Component: TransformIndex, Field: "Scale", Value: valueOf(t, api.Vec2{X: 2, Y: 2})}
	speed := SetField{Entity: "a.f", Component: 2, Field: "Speed", Value: valueOf(t, 4.0)}
	fresh := SetField{Entity: "a.f", Component: 2, Field: "New", Value: valueOf(t, 1.0)}
	layer := SetField{Entity: "a", Component: TransformIndex, Field: "Layer", Value: valueOf(t, 0)}
	for name, test := range map[string]struct {
		edit func(*Scene) (Edit, error)
		want string // what is in the file then, after plainRock
	}{
		"place": {func(*Scene) (Edit, error) {
			return SetField{Entity: "a", Component: TransformIndex, Field: "Rotation", Value: valueOf(t, 5.0)}, nil
		}, "rotation = 5.0\n"},
		"the same value":  {func(*Scene) (Edit, error) { return scale, nil }, "scale = [2.0, 2.0]\n"},
		"a default":       {func(*Scene) (Edit, error) { return layer, nil }, "layer = 0\n"},
		"name":            {func(*Scene) (Edit, error) { return Rename{Entity: "a", Name: "Mine"}, nil }, "name = \"Mine\"\n"},
		"script":          {func(*Scene) (Edit, error) { return speed, nil }, "\n[[entity.own]]\npart = \"f\"\nscript = \"Wave\"\nfield = \"Speed\"\nvalue = 4.0\n"},
		"new in a script": {func(*Scene) (Edit, error) { return fresh, nil }, "\n[[entity.own]]\npart = \"f\"\nscript = \"Wave\"\nfield = \"New\"\nvalue = 1.0\n"},
		"several":         {func(*Scene) (Edit, error) { return Together{[]Edit{scale, layer}}, nil }, "layer = 0\nscale = [2.0, 2.0]\n"},
		"unlink":          {func(s *Scene) (Edit, error) { return s.Unlink("a.f") }, ""},
		"remove":          {func(*Scene) (Edit, error) { return RemoveEntity{"a"}, nil }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			s, _ := loadPlaced(t, filesOf(plainRock))
			before := document(t, s)
			edit, err := test.edit(s)
			require.NoError(t, err)
			undo, err := s.Apply(edit)
			require.NoError(t, err)
			after := document(t, s)
			if test.want != "" {
				assert.Equal(t, plainRock+test.want, encoded(t, s))
			}
			redo, err := s.Apply(undo)
			require.NoError(t, err)
			assert.Equal(t, before.Entities, document(t, s).Entities)
			assert.Equal(t, plainRock, encoded(t, s))
			_, err = s.Apply(redo)
			require.NoError(t, err)
			assert.Equal(t, after.Entities, document(t, s).Entities)
		})
	}
}

func TestFollowTheTemplateAgain(t *testing.T) {
	made := rockTemplate(t)
	s, _ := loadPlaced(t, filesOf(placedRock))
	follow, err := s.Follow(made, "a.f", 2, "Speed")
	require.NoError(t, err)
	_, err = s.Apply(follow)
	require.NoError(t, err)
	assert.Equal(t, 2.0, find(ComponentsOf[Script](s.Entity("a.f"))[0].Fields.Fields, "Speed").Float)
	assert.False(t, s.Entity("a.f").IsOwn(2, "Speed"))

	_, err = s.Apply(Rename{Entity: "a", Name: "Mine"})
	require.NoError(t, err)
	before := document(t, s)
	edits, err := s.FollowAll(made, "a.f")
	require.NoError(t, err)
	var undo []Edit
	for _, edit := range edits {
		back, err := s.Apply(edit)
		require.NoError(t, err)
		undo = append([]Edit{back}, undo...)
	}
	rock := s.Entity("a")
	assert.Equal(t, "Rock", rock.Name)
	assert.Equal(t, 5, rock.Transform.Layer)
	assert.Equal(t, api.Vec2{X: 1, Y: 2}, rock.Transform.Position, "its place stays")
	assert.NotContains(t, encoded(t, s), "own")
	_, err = s.FollowAll(made, "a")
	assert.ErrorContains(t, err, "no values of its own")
	for _, edit := range undo {
		_, err := s.Apply(edit)
		require.NoError(t, err)
	}
	assert.Equal(t, before, document(t, s))
}

func TestFollowAllForgetsWhatDoesNotFit(t *testing.T) {
	s, _ := loadPlaced(t, filesOf(plainRock+"\n[[entity.own]]\npart = \"gone\"\nfield = \"layer\"\nvalue = 1\n"))
	edits, err := s.FollowAll(rockTemplate(t), "a")
	require.NoError(t, err)
	require.Len(t, edits, 1)
	undo, err := s.Apply(edits[0])
	require.NoError(t, err)
	assert.Equal(t, plainRock, encoded(t, s))
	_, err = s.Apply(undo)
	require.NoError(t, err)
	assert.Contains(t, encoded(t, s), "gone")
}

func TestPlaceDuplicateAndMove(t *testing.T) {
	s, _ := loadPlaced(t, filesOf(placedRock))
	add, id := s.Place(rockTemplate(t), templateNamed("rock"), "")
	_, err := s.Apply(add)
	require.NoError(t, err)
	require.NotNil(t, s.byID[id+".f"])
	assert.Equal(t, 30.0, s.byID[id].Transform.Rotation, "it starts as in the template")

	add, copied, err := s.Duplicate("a")
	require.NoError(t, err)
	undo, err := s.Apply(add)
	require.NoError(t, err)
	assert.Equal(t, "Rock", s.byID[copied].Name, "it follows")
	assert.True(t, s.byID[copied+".f"].IsOwn(2, "Speed"))
	assert.False(t, s.byID[copied+".f"].IsOwn(2, "Far"))
	text := encoded(t, s)
	again, _, err := EngineTypes().Decode(filesOf(""), "scenes/main.toml", []byte(text))
	require.NoError(t, err)
	assert.Equal(t, s, again, "%s", text)
	_, err = s.Apply(undo)
	require.NoError(t, err)

	// Under something else it looks as before, which can take a size of its own.
	c := s.Entity("c")
	c.parent, c.Transform.Scale = nil, api.Vec2{X: 4, Y: 4}
	before := document(t, s)
	move, err := s.Move(id, Destination{Parent: "c"})
	require.NoError(t, err)
	undo, err = s.Apply(move)
	require.NoError(t, err)
	assert.Equal(t, api.Vec2{X: 0.5, Y: 0.5}, s.byID[id].Transform.Scale)
	assert.True(t, s.byID[id].IsOwn(TransformIndex, "Scale"))
	_, err = s.Apply(undo)
	require.NoError(t, err)
	assert.Equal(t, before, document(t, s))
}

// What the file could not have must be refused, and change nothing.
func TestTheTemplateDecidesWhichPartsThereAre(t *testing.T) {
	s, _ := loadPlaced(t, filesOf(placedRock))
	under, _ := s.NewEntity("new", "a.f")
	between, _ := s.NewEntity("new", "a")
	between.At = []int{1}
	move := func(entity api.EntityID, to Destination) Edit {
		edit, err := s.Move(entity, to)
		require.NoError(t, err)
		return edit
	}
	before := document(t, s)
	for name, edit := range map[string]Edit{
		"remove part":      RemoveEntity{"a.f"},
		"move part":        move("a.f", Destination{}),
		"add under a part": under,
		"add between":      between,
		"move under part":  move("c", Destination{Parent: "a.f"}),
		"move between":     move("c", Destination{Parent: "a", Before: "a.f"}),
		"add component":    AddComponent{Entity: "a", Component: ComponentData{Type: "Fixed"}},
		"remove component": RemoveComponent{Entity: "a"},
		"paint":            PaintTiles{Entity: "a"},
		"no value":         SetField{Entity: "a.f", Component: 2, Field: "Speed"},
	} {
		_, err := s.Apply(edit)
		assert.Error(t, err, name)
		assert.Equal(t, before, document(t, s), name)
	}
	_, err := s.Apply(RemoveEntity{"a.f"})
	assert.ErrorContains(t, err, "\"Flag\" comes from the template rock: change that there, or unlink it here first")
	_, _, err = s.Duplicate("a.f")
	assert.Error(t, err)
	_, err = s.Apply(move("c", Destination{}))
	assert.NoError(t, err, "that one belongs to the scene")
}

func TestATemplateCannotHoldItself(t *testing.T) {
	for _, name := range []string{"rock", "bush"} {
		_, err := EngineTypes().LoadToPlace(filesOf(""), templateNamed(name), "templates/rock.toml")
		assert.ErrorContains(t, err, "hold each other", name)
	}
	_, err := EngineTypes().LoadToPlace(filesOf(""), templateNamed("bush"), "templates/other.toml")
	assert.NoError(t, err)
}
