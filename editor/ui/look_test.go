package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// box is an entity in the 3D world, as the picture shows it.
func box() *protocol.Placement {
	return &protocol.Placement{Entity: "a", Outline: &scene.Outline{Seen: true, Middle: api.Vec3{X: 7, Y: 1}, Size: 2, At: api.Vec2{X: 50, Y: 50}}}
}

// newWorld is newStage for a scene that has something in the 3D world.
func newWorld(t *testing.T) (*screen, session.View) {
	t.Helper()
	s := newStage(t, box())
	v := session.View{
		Phase: session.Running, SceneFile: "main.toml", Entities: []session.Entity{{ID: "a", Name: "Box", Is3D: true}},
		Selected: &protocol.EntityState{ID: "a", Transform: scene.NewTransform(), Components: []protocol.ComponentState{
			{Type: "Transform3D", Fields: []api.Field{
				{Name: "Position", Value: api.Value{Kind: api.KindList, List: []api.Value{float(7), float(1), float(0)}}},
			}},
		}},
	}
	s.show(v)
	return s, v
}

// eyeAsked returns the eye that the panel asks pictures from.
func (s *screen) eyeAsked() *scene.Eye {
	s.t.Helper()
	s.m.panel.ask(fluidui.Rect{W: 200, H: 100}, 1)
	return s.r.eye
}

func TestLookingAround(t *testing.T) {
	s, v := newWorld(t)
	require.Equal(t, &home, s.eyeAsked())

	s.mouse("down", 100, 50)
	assert.Nil(t, s.r.picked, "it may become a drag")
	s.mouse("move", 120, 40)
	s.mouse("up", 120, 40)
	assert.Nil(t, s.r.picked)
	eye := s.eyeAsked()
	assert.InDelta(t, home.Turn-10*turnSpeed, eye.Turn, 1e-9)
	assert.InDelta(t, home.Tilt-5*turnSpeed, eye.Tilt, 1e-9)
	s.mouse("down", 100, 50)
	s.mouse("move", 100, 5000)
	s.mouse("up", 100, 5000)
	assert.InDelta(t, highest, s.eyeAsked().Tilt, 0)

	x, y := s.middleOf(sceneID)
	scroll := func(dx, dy float64, precise, command bool) { s.scroll(x, y, dx, dy, precise, command) }
	scroll(0, -100, false, false)
	assert.Less(t, s.eyeAsked().Distance, home.Distance, "a wheel zooms")
	before := s.eyeAsked()
	require.True(t, s.ui.Pinch(x, y, 2))
	assert.InDelta(t, before.Distance/2, s.eyeAsked().Distance, 1e-9)
	require.True(t, s.ui.Pinch(x, y, 0.5))
	assert.Equal(t, before.Middle, s.eyeAsked().Middle)
	assert.InDelta(t, before.Distance, s.eyeAsked().Distance, 1e-9)
	scroll(0, -100, true, true)
	assert.Less(t, s.eyeAsked().Distance, before.Distance, "so do two fingers with Command")
	before = s.eyeAsked()
	scroll(10, 0, true, false)
	assert.InDelta(t, 0.1*before.Distance, s.eyeAsked().Middle.Sub(before.Middle).Length(), 1e-9)
	assert.InDelta(t, before.Distance, s.eyeAsked().Distance, 0)

	require.NoError(t, s.ui.Focus(sceneID))
	before = s.eyeAsked()
	s.ui.TextInput("+")
	assert.InDelta(t, before.Distance*(1-zoomStep), s.eyeAsked().Distance, 1e-9)
	s.ui.TextInput("-")
	assert.InDelta(t, before.Distance, s.eyeAsked().Distance, 1e-9)
	for _, key := range []fluidui.Key{fluidui.KeyE, fluidui.KeyQ, fluidui.KeyLeft, fluidui.KeyUp} {
		before = s.eyeAsked()
		s.ui.KeyDown(key, true)
		assert.NotEqual(t, before, s.eyeAsked(), key)
	}

	s.m.selected.Set("a")
	s.ui.KeyDown(fluidui.KeyF, false)
	assert.Equal(t, api.Vec3{X: 7, Y: 1}, s.eyeAsked().Middle)
	assert.InDelta(t, 5.6, s.eyeAsked().Distance, 1e-9)
	assert.Empty(t, s.r.edits, "looking changes nothing")

	v.Playing = true
	s.show(v)
	assert.Nil(t, s.eyeAsked(), "the player sees it through the game's camera")
	v.Playing = false
	s.show(v)
	assert.NotNil(t, s.eyeAsked())
	s.press("view-2d")
	assert.Nil(t, s.eyeAsked())
	s.press("view-3d")
	assert.NotNil(t, s.eyeAsked())
	near := s.eyeAsked()
	v.SceneFile = "other.toml"
	s.show(v)
	assert.Equal(t, &home, s.eyeAsked())
	v.SceneFile = "main.toml"
	s.show(v)
	assert.Equal(t, near, s.eyeAsked())
	s.press(sceneID + "/home")
	assert.Equal(t, &home, s.eyeAsked())
}

func TestZoomingIn3DNeverStops(t *testing.T) {
	s, _ := newWorld(t)
	s.eyeAsked()
	eye := func() api.Vec3 { return s.eyeAsked().Place().Origin() }
	way := home.Place().Axis(2).Unit().Mul(-1)
	for range 60 {
		before := eye()
		s.press(sceneID + "/in")
		assert.Greater(t, eye().Sub(before).Dot(way), 0.1)
	}
}

func TestShowEverythingIn3D(t *testing.T) {
	s, _ := newWorld(t)
	s.eyeAsked()
	s.press(sceneID + "/all")
	require.NotNil(t, s.r.measured)
	s.r.measured(scene.Extent{World: &scene.Box{Min: api.Vec3{X: -3}, Max: api.Vec3{X: 5, Y: 6}}})
	s.frame()
	assert.Equal(t, api.Vec3{X: 1, Y: 3}, s.eyeAsked().Middle)
	assert.InDelta(t, 2.8*5, s.eyeAsked().Distance, 1e-9)
}

func TestClickIn3DSelects(t *testing.T) {
	s, v := newWorld(t)
	s.mouse("down", 100, 50)
	s.mouse("up", 102, 50)
	assert.Equal(t, api.Vec2{X: 102, Y: 50}, s.r.pickedAt)
	s.answer(box())
	assert.Equal(t, "a", s.r.selected)

	s.m.ownEye.Set(false)
	s.show(v)
	s.mouse("down", 100, 50)
	s.answer(box())
	s.mouse("move", 200, 50)
	s.mouse("up", 200, 50)
	assert.Empty(t, s.r.previews, "what is in the 3D world cannot be dragged")
	s.m.panel.key(fluidui.KeyLeft, fluidui.Modifiers{})
	assert.Empty(t, s.r.edits)
}

func TestTypingAPlaceIn3D(t *testing.T) {
	s, _ := newWorld(t)
	var field string
	for _, r := range s.m.rows.Get() {
		if r.kind == vector3Row {
			field = r.key
		}
	}
	require.NotEmpty(t, field)
	s.typeOver(field+"/2", "-3")
	s.ui.KeyDown(fluidui.KeyEnter, false)
	s.frame()
	require.Len(t, s.r.edits, 1)
	assert.Equal(t, scene.SetField{Entity: "a", Component: 0, Field: "Position", Value: list(float(7), float(1), float(-3)), Item: 3}, s.r.edits[0])
}

func TestComponentsThatNeedAPlaceIn3D(t *testing.T) {
	s := newSceneScreen(t)
	s.m.addComponent("Shape")
	require.Len(t, s.r.edits, 2)
	assert.Equal(t, "Transform3D", s.r.edits[0].(scene.AddComponent).Component.Type)
	assert.Equal(t, s.r.edits[0].(scene.AddComponent).Index+1, s.r.edits[1].(scene.AddComponent).Index)
	s.m.addComponent("Sprite")
	assert.Len(t, s.r.edits, 3)
}

func TestNewSceneIn3D(t *testing.T) {
	s := newSceneScreen(t)
	s.m.pickScene(newSceneChoice)
	s.frame()
	s.press("new-scene-3d")
	s.typeOver("new-scene-name", "island")
	s.press("new-scene-create")
	assert.True(t, s.r.in3D)
	s.m.pickScene(newSceneChoice)
	s.frame()
	s.typeOver("new-scene-name", "menu")
	s.press("new-scene-create")
	assert.False(t, s.r.in3D, "it is asked each time")
}

func TestPaintingAMapIn3D(t *testing.T) {
	// From above, one pixel of the map is two of the screen, 10 to the right.
	at := &protocol.Placement{Grid: scene.Matrix{A: 1, D: 1}, Outline: &scene.Outline{Plane: scene.Projective{{2, 0, 10}, {0, 2, 0}, {0, 0, 1}}}}
	on, ok := at.FromMap(api.Vec2{X: 3, Y: 4})
	assert.True(t, ok)
	assert.Equal(t, api.Vec2{X: 16, Y: 8}, on)
	back, ok := at.ToMap(on)
	assert.True(t, ok)
	assert.Equal(t, api.Vec2{X: 3, Y: 4}, back)
}
