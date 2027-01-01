package scene

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// family is a scene where tower, listed after its child, has a grandchild too.
//
//	child, tower, other, grandchild
func family(t *testing.T) (s *Scene, child, tower, other, grandchild *Entity) {
	t.Helper()
	s = New()
	child, tower, other, grandchild = s.Add("child"), s.Add("tower"), s.Add("other"), s.Add("grandchild")
	require.NoError(t, child.SetParent(tower))
	require.NoError(t, grandchild.SetParent(child))
	tower.Transform.Position = api.Vec2{X: 100, Y: 50}
	tower.Transform.Rotation = 90
	tower.Transform.Scale = api.Vec2{X: 2, Y: 2}
	child.Transform.Position = api.Vec2{X: 10}
	child.Components = []*Component{{Type: "Sprite", Data: &Sprite{Image: api.RefTo[api.ImageRef]("a.png")}}, {Type: "Script", Data: &Script{Name: "Mover"}}}
	return s, child, tower, other, grandchild
}

func document(t *testing.T, s *Scene) Document {
	t.Helper()
	doc, err := s.Document()
	require.NoError(t, err)
	return doc
}

func names(s *Scene) (names []string) {
	for _, e := range s.Entities() {
		names = append(names, e.Name)
	}
	return names
}

func TestStructureEditsAndTheirUndo(t *testing.T) {
	s, child, tower, other, _ := family(t)
	add, _ := s.NewEntity("new", tower.id)
	duplicate, _, err := s.Duplicate(tower.id)
	require.NoError(t, err)
	move, err := s.Move(tower.id, Destination{})
	require.NoError(t, err)
	reparent, err := s.Move(child.id, Destination{Parent: other.id})
	require.NoError(t, err)
	sprite := ComponentData{Type: "Sprite", Fields: []api.Field{{Name: "Image", Value: valueOf(t, "b.png")}}}

	before := document(t, s)
	for name, test := range map[string]struct {
		edit Edit
		want []string
	}{
		"rename":           {Rename{Entity: other.id, Name: "rock"}, []string{"child", "tower", "rock", "grandchild"}},
		"add":              {add, []string{"child", "tower", "other", "grandchild", "new"}},
		"duplicate":        {duplicate, []string{"child", "tower", "other", "grandchild", "child", "tower copy", "grandchild"}},
		"remove":           {RemoveEntity{Entity: tower.id}, []string{"other"}},
		"move":             {move, []string{"other", "child", "tower", "grandchild"}},
		"new parent":       {reparent, []string{"tower", "other", "child", "grandchild"}},
		"add component":    {AddComponent{Entity: child.id, Index: 1, Component: sprite}, names(s)},
		"unknown type":     {AddComponent{Entity: other.id, Component: ComponentData{Type: "Glow"}}, names(s)},
		"remove component": {RemoveComponent{Entity: child.id, Index: 0}, names(s)},
	} {
		t.Run(name, func(t *testing.T) {
			undo, err := s.Apply(test.edit)
			require.NoError(t, err)
			assert.Equal(t, test.want, names(s))
			after := document(t, s)
			assert.NotEqual(t, before, after)

			redo, err := s.Apply(undo)
			require.NoError(t, err)
			assert.Equal(t, before, document(t, s))
			_, err = s.Apply(redo)
			require.NoError(t, err)
			assert.Equal(t, after, document(t, s))
			_, err = s.Apply(undo)
			require.NoError(t, err)
			assert.Equal(t, before, document(t, s))
		})
	}
}

func TestStructureEditsThatFailChangeNothing(t *testing.T) {
	s, child, tower, other, _ := family(t)
	before := document(t, s)
	data := func(id, parent api.EntityID) EntityData { return EntityData{ID: id, Parent: parent} }
	for name, edit := range map[string]Edit{
		"none":             nil,
		"rename":           Rename{Entity: "missing"},
		"add nothing":      AddEntities{},
		"add without ID":   AddEntities{Entities: []EntityData{{}}, At: []int{0}},
		"taken ID":         AddEntities{Entities: []EntityData{data(other.id, "")}, At: []int{0}},
		"no parent":        AddEntities{Entities: []EntityData{data("x", "missing")}, At: []int{0}},
		"no place":         AddEntities{Entities: []EntityData{data("x", "")}, At: []int{-1}},
		"places missing":   AddEntities{Entities: []EntityData{data("x", "")}},
		"two families":     AddEntities{Entities: []EntityData{data("x", ""), data("y", "")}, At: []int{0, 1}},
		"remove":           RemoveEntity{Entity: "missing"},
		"move":             MoveEntity{Entity: "missing"},
		"move to missing":  MoveEntity{Entity: other.id, Parent: "missing", At: []int{0}},
		"move into child":  MoveEntity{Entity: tower.id, Parent: child.id, At: []int{0, 1, 2}},
		"move to no place": MoveEntity{Entity: tower.id, At: []int{0, 1, 1}},
		"component":        AddComponent{Entity: child.id, Index: 3},
		"no component":     RemoveComponent{Entity: child.id, Index: 2},
	} {
		_, err := s.Apply(edit)
		assert.Error(t, err, name)
		assert.Equal(t, before, document(t, s), name)
	}
}

func TestAPlaceBeyondTheEndIsTheEnd(t *testing.T) {
	s, _, tower, other, _ := family(t)
	back, err := s.Apply(RemoveEntity{Entity: tower.id})
	require.NoError(t, err)
	add := back.(AddEntities)
	for i := range add.At {
		add.At[i] += 7
	}
	_, err = s.Apply(add)
	require.NoError(t, err)
	assert.Equal(t, []string{"other", "child", "tower", "grandchild"}, names(s))
	_, err = s.Apply(MoveEntity{Entity: other.id, At: []int{9}})
	require.NoError(t, err)
	assert.Equal(t, []string{"child", "tower", "grandchild", "other"}, names(s))
}

func TestMoveKeepsThePlaceOnScreen(t *testing.T) {
	s, child, tower, other, _ := family(t)
	other.Transform = Transform{Position: api.Vec2{X: -7, Y: 3}, Rotation: 30, Scale: api.Vec2{X: 0.5, Y: 0.5}}
	child.Transform.Scale = api.Vec2{X: -1, Y: 3}
	at := child.World()
	for _, parent := range []api.EntityID{other.id, "", tower.id} {
		move, err := s.Move(child.id, Destination{Parent: parent})
		require.NoError(t, err)
		_, err = s.Apply(move)
		require.NoError(t, err)
		now := child.World()
		assert.InDeltaSlice(t, []float64{at.A, at.B, at.C, at.D, at.X, at.Y}, []float64{now.A, now.B, now.C, now.D, now.X, now.Y}, 1e-6)
	}
	assert.Equal(t, Transform{Position: api.Vec2{X: 10}, Scale: api.Vec2{X: -1, Y: 3}}, child.Transform, "rounding errors would end up in the file")
}

func TestEntitiesAreFoundByID(t *testing.T) {
	s, child, tower, other, grandchild := family(t)
	back, err := s.Apply(RemoveEntity{Entity: tower.id})
	require.NoError(t, err)
	for _, gone := range []*Entity{child, tower, grandchild} {
		assert.Nil(t, s.Entity(gone.ID()))
	}
	assert.Same(t, other, s.Entity(other.ID()))

	_, err = s.Apply(back)
	require.NoError(t, err)
	for _, e := range s.Entities() {
		assert.Same(t, e, s.Entity(e.ID()))
	}
	assert.Len(t, s.Entities(), 4)
}

func TestMoveBefore(t *testing.T) {
	s, child, tower, other, _ := family(t)
	transform := tower.Transform
	move, err := s.Move(other.id, Destination{Before: tower.id})
	require.NoError(t, err)
	_, err = s.Apply(move)
	require.NoError(t, err)
	assert.Equal(t, []string{"child", "other", "tower", "grandchild"}, names(s))
	assert.Equal(t, transform, tower.Transform)

	_, err = s.Move(tower.id, Destination{Before: child.id})
	assert.Error(t, err, "an entity cannot go before one that moves with it")
}
