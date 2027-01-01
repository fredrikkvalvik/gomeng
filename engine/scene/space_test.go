package scene

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// at is a component that puts an entity in the 3D world.
func at(t Transform3D) *Component { return &Component{Type: "Transform3D", Data: &t} }

func unmoved3D() Transform3D { return Transform3D{Scale: api.Vec3{X: 1, Y: 1, Z: 1}} }

// spaces is a scene with a hero in a room, which are 3D, a flat hat and something 2D.
func spaces(t *testing.T) (s *Scene, room, hero, hat, label *Entity) {
	s = New()
	room, hero, hat, label = s.Add("Room"), s.Add("Hero"), s.Add("Hat"), s.Add("Label")
	in := unmoved3D()
	in.Position, in.Rotation, in.Scale = api.Vec3{X: 10}, api.Vec3{Y: 90}, api.Vec3{X: 2, Y: 2, Z: 2}
	room.Components = append(room.Components, at(in))
	of := unmoved3D()
	of.Position = api.Vec3{Y: 1, Z: 3}
	hero.Components = append(hero.Components, at(of))
	require.NoError(t, hero.SetParent(room))
	require.NoError(t, hat.SetParent(hero))
	hat.Transform.Position = api.Vec2{X: 3, Y: 4}
	return s, room, hero, hat, label
}

func close3D(t *testing.T, want, got api.Vec3) {
	t.Helper()
	assert.InDelta(t, want.X, got.X, 1e-9)
	assert.InDelta(t, want.Y, got.Y, 1e-9)
	assert.InDelta(t, want.Z, got.Z, 1e-9)
}

func TestPlacesIn3D(t *testing.T) {
	_, room, hero, hat, label := spaces(t)
	close3D(t, api.Vec3{X: 16, Y: 2}, hero.World3D().Origin())
	assert.Same(t, hero, hat.Space())
	assert.Nil(t, label.Space())
	hero.Transform.Position = api.Vec2{X: 100}
	assert.Equal(t, api.Vec2{X: 4, Y: 4}, hat.World().Apply(api.Vec2{X: 1}), "it is on the plane of the hero")
	assert.Equal(t, "its Transform3D", room.PlacedBy())
}

func TestMatrix3D(t *testing.T) {
	m := MoveTo(api.Vec3{X: 1, Y: 2, Z: 3}).Mul(Turn(api.Vec3{X: 20, Y: 130, Z: -40})).Mul(Stretch(api.Vec3{X: 1, Y: 2, Z: -3}))
	back, ok := m.Inverse()
	require.True(t, ok)
	p := api.Vec3{X: 4, Y: -5, Z: 6}
	close3D(t, p, back.Apply(m.Apply(p)))
	assert.InDelta(t, -6, m.Volume(), 1e-9)
	_, ok = Stretch(api.Vec3{X: 1, Y: 1}).Inverse()
	assert.False(t, ok, "it is flat")

	close3D(t, api.Vec3{X: -1}, Turn(api.Vec3{Y: 90}).Direct(api.Vec3{Z: -1}))
	close3D(t, api.Vec3{Y: 1}, Turn(api.Vec3{X: 90}).Direct(api.Vec3{Z: -1}))
	box := Turn(api.Vec3{Z: 90}).Around(Box{api.Vec3{}, api.Vec3{X: 2, Y: 1, Z: 1}})
	close3D(t, api.Vec3{X: -1}, box.Min)
	close3D(t, api.Vec3{Y: 2, Z: 1}, box.Max)
}

func TestAnotherParentIn3D(t *testing.T) {
	s, room, hero, hat, label := spaces(t)
	for _, turned := range []api.Vec3{{X: 30, Y: 60, Z: 10}, {X: 90, Y: 20}, {X: -90, Y: 20}, {Y: 200}} {
		ComponentsOf[Transform3D](room)[0].Rotation = turned
		before := hero.World3D()
		move, err := s.Move(hero.id, Destination{})
		require.NoError(t, err)
		undo, err := s.Apply(move)
		require.NoError(t, err)
		for axis := range 3 {
			close3D(t, before.Axis(axis), hero.World3D().Axis(axis))
		}
		close3D(t, before.Origin(), hero.World3D().Origin())
		_, err = s.Apply(undo)
		require.NoError(t, err)
		assert.Equal(t, api.Vec3{Y: 1, Z: 3}, ComponentsOf[Transform3D](hero)[0].Position)
	}
	move, err := s.Move(hat.id, Destination{})
	require.NoError(t, err)
	undo, err := s.Apply(move)
	require.NoError(t, err)
	assert.Zero(t, hat.Transform.Position, "there is no such place on the screen")
	_, err = s.Apply(undo)
	require.NoError(t, err)
	assert.Equal(t, api.Vec2{X: 3, Y: 4}, hat.Transform.Position)

	move, err = s.Move(hero.id, Destination{Parent: label.id})
	require.NoError(t, err)
	_, err = s.Apply(move)
	assert.ErrorContains(t, err, "is 2D")
	assert.Same(t, room, hero.Parent())
}

func TestWhatFitsIn3D(t *testing.T) {
	s, room, hero, hat, label := spaces(t)
	refused := func(problem string, edit Edit) {
		t.Helper()
		before, err := s.Document()
		require.NoError(t, err)
		_, err = s.Apply(edit)
		assert.ErrorContains(t, err, problem)
		after, err := s.Document()
		require.NoError(t, err)
		assert.Equal(t, before, after)
	}
	refused("only have one Transform3D", AddComponent{Entity: hero.id, Component: ComponentData{Type: "Transform3D"}})
	refused("is in the 3D world", RemoveComponent{Entity: room.id})
	for _, name := range []api.ComponentName{"Fixed", "Window", "Menu", "Camera"} {
		refused("not in the 3D world", AddComponent{Entity: hat.id, Component: ComponentData{Type: name}})
	}
	refused("not for a 3D entity", AddComponent{Entity: room.id, Component: ComponentData{Type: "Anchor"}})
	refused("its Transform3D places it", SetField{Entity: hero.id, Component: TransformIndex, Field: "Position"})
	refused("does not count", SetField{Entity: hero.id, Component: TransformIndex, Field: "Scale"})

	label.Components = append(label.Components, &Component{Type: "Fixed", Data: &Fixed{}})
	refused("not in the 3D world", AddComponent{Entity: label.id, Component: ComponentData{Type: "Transform3D"}})
	refused("is 2D", AddEntities{Entities: []EntityData{{ID: "new", Parent: label.id, Transform: NewTransform(), Components: []ComponentData{{Type: "Transform3D"}}}}, At: []int{0}})

	_, err := s.Apply(AddComponent{Entity: hat.id, Component: ComponentData{Type: "Anchor"}})
	assert.NoError(t, err, "it can be at the side of something flat")

	doc, err := s.Document()
	require.NoError(t, err)
	doc.Entities[0].Components = nil // the room
	_, _, err = EngineTypes().FromDocument(doc)
	assert.ErrorContains(t, err, "is 2D")
}

func TestTransform3DInAFile(t *testing.T) {
	s, _, hero, _, _ := spaces(t)
	data, err := s.Encode()
	require.NoError(t, err)
	assert.Contains(t, string(data), "position = [0.0, 1.0, 3.0]")
	loaded, warnings, err := EngineTypes().Decode(nil, "", data)
	require.NoError(t, err)
	assert.Empty(t, warnings)
	assert.Equal(t, ComponentsOf[Transform3D](hero), ComponentsOf[Transform3D](loaded.Entity(hero.ID())))
}

func TestNew3DCanBeSavedAndLoaded(t *testing.T) {
	s := New3D()
	doc, err := s.Document()
	require.NoError(t, err)
	again, warnings, err := EngineTypes().FromDocument(doc)
	require.NoError(t, err)
	assert.Empty(t, warnings)
	assert.Len(t, again.Entities(), 5)
	assert.True(t, NeedsSpace("Shape"))
	assert.True(t, NeedsSpace("Camera3D"))
	assert.False(t, NeedsSpace("Sprite"))
	assert.False(t, NeedsSpace("Surroundings"))
}

func TestEyeLooksAtTheMiddle(t *testing.T) {
	eye := Eye{Middle: api.Vec3{X: 1, Y: 2, Z: 3}, Turn: 90, Tilt: 30, Distance: 10}
	place := eye.Place()
	at := place.Origin()
	assert.InDelta(t, 1+10*0.8660254, at.X, 1e-6)
	assert.InDelta(t, 7, at.Y, 1e-6)
	assert.InDelta(t, 3, at.Z, 1e-6)
	assert.InDelta(t, 0, place.Apply(api.Vec3{Z: -10}).Sub(eye.Middle).Length(), 1e-9)
}

func TestProjective(t *testing.T) {
	// A plane that is farther away the higher it is.
	p := Projective{{100, 0, 0}, {0, 100, 0}, {0, 0.5, 1}}.Before(Matrix{A: 1, D: -1, X: 50, Y: 50}).After(Matrix{A: 2, D: 2})
	for _, at := range []api.Vec2{{}, {X: 1, Y: 1}, {X: -0.3, Y: 0.2}} {
		on, ok := p.Apply(at)
		assert.True(t, ok)
		back, ok := p.Undo(on)
		assert.True(t, ok)
		assert.InDelta(t, at.X, back.X, 1e-9)
		assert.InDelta(t, at.Y, back.Y, 1e-9)
	}
	_, ok := p.Apply(api.Vec2{Y: -5})
	assert.False(t, ok, "that is behind the camera")
}
